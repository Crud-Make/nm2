package historico

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"regexp"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var (
	reMD5    = regexp.MustCompile(`^[0-9a-f]{32}$`)
	reSHA256 = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

const maxCampo = 512 // campos de texto do multipart

// carregarHTTP lê o multipart em memória (nunca em arquivo temporário: o original só vai cifrado ao disco).
func (m *Modulo) carregarHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var chave pgtype.UUID
	if k := r.Header.Get("Idempotency-Key"); k != "" && chave.Scan(k) != nil {
		sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key invalida")
		return
	}
	e, status := lerEnvio(r)
	if status == http.StatusRequestEntityTooLarge {
		sessao.Problema(w, status, "O arquivo passa de 32 MB")
		return
	}
	if status != 0 {
		sessao.Problema(w, status, "dados invalidos")
		return
	}
	e.ChaveIdempotencia = chave
	rel, nova, err := m.Carregar(r.Context(), quem, e)
	var foto pgtype.UUID
	_ = foto.Scan(rel.Fotografia.ID) // vazio quando rejeitada
	m.registrar(r, quem, "carregar_fotografia", foto, rel.Fotografia.IDsDistintos, err)
	if err != nil {
		m.falhar(w, r, "carregar fotografia", err)
		return
	}
	m.nomearFotografias(r.Context(), quem.TenantID, &rel.Fotografia)
	status = http.StatusOK
	if nova {
		status = http.StatusCreated
	}
	responder(w, status, rel.Fotografia)
}

// lerEnvio valida os campos do contrato; devolve 400 ou 413 quando não serve.
func lerEnvio(r *http.Request) (Envio, int) {
	mr, err := r.MultipartReader()
	if err != nil {
		return Envio{}, http.StatusBadRequest
	}
	var e Envio
	campos := map[string]string{}
	for {
		p, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Envio{}, statusDaLeitura(err)
		}
		if p.FormName() == "arquivo" {
			e.Arquivo, err = io.ReadAll(p)
			e.NomeArquivo = p.FileName()
		} else {
			campos[p.FormName()], err = lerCampo(p)
		}
		if err != nil {
			return Envio{}, statusDaLeitura(err)
		}
	}
	return completarEnvio(e, campos)
}

// completarEnvio confere os campos do multipart contra o contrato e monta o esperado.
func completarEnvio(e Envio, campos map[string]string) (Envio, int) {
	tam, err := strconv.ParseInt(campos["tamanhoEsperado"], 10, 64)
	if len(e.Arquivo) == 0 || err != nil || tam < 1 || campos["fonte"] != fonteClickUp ||
		campos["entidade"] != entidadeTarefa || !reMD5.MatchString(campos["md5Esperado"]) ||
		!reSHA256.MatchString(campos["sha256Esperado"]) || len(campos["driveArquivoId"]) > 200 {
		return Envio{}, http.StatusBadRequest
	}
	if e.NomeArquivo == "" {
		e.NomeArquivo = "historico.jsonl"
	}
	e.DriveID = campos["driveArquivoId"]
	e.Esperado = Esperado{Tamanho: tam, MD5: campos["md5Esperado"], SHA256: campos["sha256Esperado"]}
	return e, 0
}

func lerCampo(p *multipart.Part) (string, error) {
	b, err := io.ReadAll(io.LimitReader(p, maxCampo+1))
	if err == nil && len(b) > maxCampo {
		return "", errors.New("campo grande demais")
	}
	return string(b), err
}

func statusDaLeitura(err error) int {
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		return http.StatusRequestEntityTooLarge
	}
	return http.StatusBadRequest
}
