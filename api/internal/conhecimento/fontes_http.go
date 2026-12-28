package conhecimento

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func (s *Servico) listarHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	fontes, err := s.Listar(r.Context(), quem.TenantID, r.URL.Query().Get("arquivadas") == "true", quem.Papel == sessao.Admin, quem.Areas)
	if err != nil {
		falhar(w, r, "listar", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": fontes})
}

func (s *Servico) criarHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Nome  string `json:"nome"`
		Tipo  string `json:"tipo"`
		Texto string `json:"texto"`
		// Só a direção marca: a rota já é admin (x-papel), então quem chega aqui pode.
		RestritaDirecao bool     `json:"restritaDirecao"`
		Areas           []string `json:"areas"`
	}
	if !lerJSON(w, r, &corpo) {
		return
	}
	if corpo.Tipo != tipoFAQ && corpo.Tipo != tipoDocumento || strings.TrimSpace(corpo.Texto) == "" || !sessao.AreasValidas(corpo.Areas) {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	nome, ok := nomeValido(w, corpo.Nome)
	if !ok {
		return
	}
	id, _ := sessao.Ler(r.Context())
	f, err := s.criar(r.Context(), id, nome, corpo.Tipo, corpo.Texto, false, corpo.RestritaDirecao) // tela de ensinar: externo
	if err == nil {
		f, err = s.comAreas(r.Context(), id.TenantID, f, corpo.Areas)
	}
	if err != nil {
		falhar(w, r, "criar", err)
		return
	}
	responder(w, http.StatusCreated, f)
}

func (s *Servico) enviarHTTP(w http.ResponseWriter, r *http.Request) {
	nome, dados, nomeArquivo, restrita, areas, err := lerUpload(r)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande || errors.Is(err, errArquivoGrande) {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "O arquivo passa de 200 MB")
		return
	}
	if err != nil || !sessao.AreasValidas(areas) {
		sessao.Problema(w, http.StatusBadRequest, "envie os campos arquivo e nome em multipart/form-data")
		return
	}
	if nome, ok := nomeValido(w, nome); ok {
		id, _ := sessao.Ler(r.Context())
		f, err := s.enviar(r.Context(), id, nome, nomeArquivo, dados, pgtype.UUID{}, pgtype.UUID{}, false, restrita, nil) // tela de ensinar: externo
		if err == nil {
			f, err = s.comAreas(r.Context(), id.TenantID, f, areas)
		}
		if err != nil {
			falhar(w, r, "enviar", err)
			return
		}
		responder(w, http.StatusCreated, f)
	}
}

// editarHTTP confere a fonte antes de ler o corpo: a de outro tenant dá 404 sem olhar o que veio (Security Gate).
func (s *Servico) editarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	if _, err := lerFonte(r.Context(), s.pool, tenant, id); err != nil {
		falhar(w, r, "editar", err)
		return
	}
	var corpo edicao
	if !lerJSON(w, r, &corpo) {
		return
	}
	if !corpo.valida() {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	if corpo.Nome != nil {
		nome, ok := nomeValido(w, *corpo.Nome)
		if !ok {
			return
		}
		corpo.Nome = &nome
	}
	var f Fonte
	var err error
	if corpo.RestritaDirecao != nil {
		f, err = s.MarcarRestrita(r.Context(), tenant, id, *corpo.RestritaDirecao)
	}
	if err == nil && corpo.Areas != nil {
		f, err = s.MarcarAreas(r.Context(), tenant, id, *corpo.Areas)
	}
	if err == nil && (corpo.Nome != nil || corpo.Texto != nil) {
		f, err = s.Editar(r.Context(), tenant, id, corpo.Nome, corpo.Texto)
	}
	if err != nil {
		falhar(w, r, "editar", err)
		return
	}
	responder(w, http.StatusOK, f)
}

// edicao é o corpo do PATCH; a rota é admin (direção): restrita e áreas não reindexam.
type edicao struct {
	Nome            *string   `json:"nome"`
	Texto           *string   `json:"texto"`
	RestritaDirecao *bool     `json:"restritaDirecao"`
	Areas           *[]string `json:"areas"`
}

func (c edicao) valida() bool {
	vazio := c.Nome == nil && c.Texto == nil && c.RestritaDirecao == nil && c.Areas == nil
	return !vazio && (c.Areas == nil || sessao.AreasValidas(*c.Areas)) && (c.Texto == nil || strings.TrimSpace(*c.Texto) != "")
}

func (s *Servico) arquivarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	if err := s.arquivarPelaTela(r.Context(), tenant, id); err != nil {
		falhar(w, r, "arquivar", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Servico) reindexarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	f, err := s.Reindexar(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, "reindexar", err)
		return
	}
	responder(w, http.StatusAccepted, f)
}

// nomeValido apara as pontas; vazio ou acima de 120 caracteres é 422.
func nomeValido(w http.ResponseWriter, nome string) (string, bool) {
	nome = strings.TrimSpace(nome)
	if nome == "" || utf8.RuneCountInString(nome) > 120 {
		recusar(w, "Dê um nome de 1 a 120 caracteres ao material.")
		return "", false
	}
	return nome, true
}

var errArquivoGrande = errors.New("arquivo acima de 200 MB")

// lerUpload lê o arquivo (até 200 MB, na memória), o nome, o restritaDirecao ("true") e as áreas (uma parte "areas" por área) do multipart.
func lerUpload(r *http.Request) (nome string, dados []byte, nomeArquivo string, restrita bool, areas []string, err error) {
	partes, err := r.MultipartReader()
	if err != nil {
		return "", nil, "", false, nil, err
	}
	for {
		p, err := partes.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", nil, "", false, nil, err
		}
		switch p.FormName() {
		case "arquivo":
			if dados != nil {
				return "", nil, "", false, nil, errors.New("mais de um arquivo")
			}
			nomeArquivo = nomeArquivoSeguro(p.FileName())
			dados, err = lerParte(p, arquivoMaximo)
		case "nome":
			var v []byte
			v, err = io.ReadAll(io.LimitReader(p, 1024)) // nome passa de 120 caracteres vira 422 adiante
			nome = string(v)
		case "restritaDirecao":
			var v []byte
			v, err = io.ReadAll(io.LimitReader(p, 8))
			restrita = string(v) == "true"
		case "areas":
			var v []byte
			v, err = io.ReadAll(io.LimitReader(p, 32))
			areas = append(areas, string(v))
		}
		if err != nil {
			return "", nil, "", false, nil, err
		}
	}
	if dados == nil {
		return "", nil, "", false, nil, errors.New("campo arquivo ausente")
	}
	return nome, dados, nomeArquivo, restrita, areas, nil
}

func lerParte(p *multipart.Part, maximo int64) ([]byte, error) {
	defer p.Close() //nolint:errcheck // só leitura
	v, err := io.ReadAll(io.LimitReader(p, maximo+1))
	if err == nil && int64(len(v)) > maximo {
		return nil, errArquivoGrande
	}
	return v, err
}

// nomeArquivoSeguro tira caminho e limita o tamanho; o nome só aparece na tela, o disco usa o id da fonte.
func nomeArquivoSeguro(nome string) string {
	nome = path.Base(strings.ReplaceAll(nome, "\\", "/"))
	if nome == "." || nome == "/" || nome == "" {
		return "arquivo"
	}
	r := []rune(nome)
	return string(r[:min(len(r), 200)])
}
