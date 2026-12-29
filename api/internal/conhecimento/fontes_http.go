package conhecimento

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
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
	s.devolver(w, r, http.StatusCreated, f.ID)
}

func (s *Servico) enviarHTTP(w http.ResponseWriter, r *http.Request) {
	id, _ := sessao.Ler(r.Context())
	u, err := s.lerUpload(r, id.TenantID)
	defer u.arquivo.Fechar() // o que virou fonte já tem nome definitivo; o resto some
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande || errors.Is(err, midia.ErrArquivoGrande) {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "O arquivo passa de 200 MB")
		return
	}
	if _, disco := errors.AsType[*fs.PathError](err); disco {
		falhar(w, r, "gravar arquivo", err)
		return
	}
	if err != nil || !sessao.AreasValidas(u.areas) {
		sessao.Problema(w, http.StatusBadRequest, "envie os campos arquivo e nome em multipart/form-data")
		return
	}
	if nome, ok := nomeValido(w, u.nome); ok {
		f, err := s.enviar(r.Context(), id, nome, u.nomeArquivo, u.arquivo, pgtype.UUID{}, pgtype.UUID{}, false, u.restrita, nil) // tela de ensinar: externo
		if err == nil {
			f, err = s.comAreas(r.Context(), id.TenantID, f, u.areas)
		}
		if err != nil {
			falhar(w, r, "enviar", err)
			return
		}
		s.devolver(w, r, http.StatusCreated, f.ID)
	}
}

// editarHTTP confere a fonte antes de ler o corpo: a de outro tenant dá 404 sem olhar o que veio (Security Gate).
func (s *Servico) editarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if _, err := lerFonte(r.Context(), s.pool, quem.TenantID, id); err != nil {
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
	var valeAte pgtype.Date
	if corpo.Situacao != nil {
		var motivo string
		if valeAte, motivo = lerSituacao(*corpo.Situacao, corpo.ValeAte, time.Now()); motivo != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, motivo) // a tela mostra o title
			return
		}
	}
	if err := s.aplicar(r.Context(), quem, id, corpo, valeAte); err != nil {
		falhar(w, r, "editar", err)
		return
	}
	s.devolver(w, r, http.StatusOK, id.String())
}

// aplicar faz as mudanças pedidas, cada uma no próprio caso de uso.
func (s *Servico) aplicar(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, e edicao, valeAte pgtype.Date) error {
	if e.RestritaDirecao != nil {
		if _, err := s.MarcarRestrita(ctx, quem.TenantID, id, *e.RestritaDirecao); err != nil {
			return err
		}
	}
	if e.Areas != nil {
		if _, err := s.MarcarAreas(ctx, quem.TenantID, id, *e.Areas); err != nil {
			return err
		}
	}
	if e.Situacao != nil {
		if err := s.MarcarSituacao(ctx, quem, id, *e.Situacao, valeAte); err != nil {
			return err
		}
	}
	if e.Nome == nil && e.Texto == nil {
		return nil
	}
	_, err := s.Editar(ctx, quem.TenantID, id, e.Nome, e.Texto)
	return err
}

// devolver responde com a fonte relida: a situação automática só o banco sabe.
func (s *Servico) devolver(w http.ResponseWriter, r *http.Request, status int, fonteID string) {
	tenant, _ := sessao.TenantID(r.Context())
	var id pgtype.UUID
	err := id.Scan(fonteID)
	var f db.LerFonteRow
	if err == nil {
		f, err = lerFonte(r.Context(), s.pool, tenant, id)
	}
	if err != nil {
		falhar(w, r, "reler", err)
		return
	}
	responder(w, status, deLida(f))
}

// edicao é o corpo do PATCH; a rota é admin (direção): restrita e áreas não reindexam.
type edicao struct {
	Nome            *string   `json:"nome"`
	Texto           *string   `json:"texto"`
	RestritaDirecao *bool     `json:"restritaDirecao"`
	Areas           *[]string `json:"areas"`
	Situacao        *string   `json:"situacao"`
	ValeAte         *string   `json:"valeAte"` // só junto da situação, que troca a data inteira
}

func (c edicao) valida() bool {
	vazio := c.Nome == nil && c.Texto == nil && c.RestritaDirecao == nil && c.Areas == nil && c.Situacao == nil
	return !vazio && c.situacaoValida() && (c.Areas == nil || sessao.AreasValidas(*c.Areas)) && (c.Texto == nil || strings.TrimSpace(*c.Texto) != "")
}

func (c edicao) situacaoValida() bool {
	if c.Situacao == nil {
		return c.ValeAte == nil
	}
	return *c.Situacao == situacaoAutomatica || frasesDaSituacao[*c.Situacao] != ""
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

// upload é o multipart da tela de ensinar; o arquivo já está no disco e quem chama o lerUpload fecha.
type upload struct {
	nome, nomeArquivo string
	arquivo           *midia.Parcial
	restrita          bool
	areas             []string
}

// lerUpload lê as partes na ordem em que chegam: o arquivo (até 200 MB) vai direto para o disco; o nome, o restritaDirecao
// ("true") e as áreas (uma parte "areas" por área) são curtos. Com erro, o upload volta com o que já foi gravado.
func (s *Servico) lerUpload(r *http.Request, tenant pgtype.UUID) (upload, error) {
	var u upload
	partes, err := r.MultipartReader()
	if err != nil {
		return u, err
	}
	for {
		p, err := partes.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return u, err
		}
		var v []byte
		switch p.FormName() {
		case "arquivo":
			if u.arquivo != nil {
				return u, errors.New("mais de um arquivo")
			}
			u.nomeArquivo = nomeArquivoSeguro(p.FileName())
			u.arquivo, err = s.arquivos.receber(tenant.String(), p)
		case "nome":
			v, err = io.ReadAll(io.LimitReader(p, 1024)) // nome passa de 120 caracteres vira 422 adiante
			u.nome = string(v)
		case "restritaDirecao":
			v, err = io.ReadAll(io.LimitReader(p, 8))
			u.restrita = string(v) == "true"
		case "areas":
			v, err = io.ReadAll(io.LimitReader(p, 32))
			u.areas = append(u.areas, string(v))
		}
		if err != nil {
			return u, err
		}
	}
	if u.arquivo == nil {
		return u, errors.New("campo arquivo ausente")
	}
	return u, nil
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
