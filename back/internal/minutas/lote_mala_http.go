package minutas

import (
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// mimeZip é o .zip com os .docx da mala direta.
const mimeZip = "application/zip"

// rotasMalaDireta são a planilha e os downloads da mala direta (spec 056, item 27); o pedido é o POST /v1/lotes.
func (m *Modulo) rotasMalaDireta(v sessao.Validador) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/lotes/planilhas", Handler: cortarCorpo(envioPlanilha.maximo, proteger(10, m.enviarPlanilhaHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/lotes/{id}/documentos", Handler: proteger(10, m.exportarDocumentosMalaHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/lotes/{id}/linhas/{numero}/docx", Handler: proteger(60, m.exportarLinhaMalaHTTP)},
	}
}

func (m *Modulo) exportarLinhaMalaHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	// Número que não é inteiro não existe: o lote é conferido antes, para o de outro tenant dar 404 do mesmo jeito.
	numero, err := strconv.Atoi(r.PathValue("numero"))
	if err != nil {
		numero = 0
	}
	arquivo, nome, err := m.ExportarLinhaMala(r.Context(), identidade(r).TenantID, id, numero)
	if err != nil {
		responderErroMala(w, r, err)
		return
	}
	anexo(w, mimeDOCX, nome)
	if _, err := w.Write(arquivo); err != nil {
		slog.WarnContext(r.Context(), "minutas: escrever docx da mala direta", "erro", err)
	}
}

func (m *Modulo) exportarDocumentosMalaHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	escrever, err := m.PrepararDocumentosMala(r.Context(), identidade(r).TenantID, id)
	if err != nil {
		responderErroMala(w, r, err)
		return
	}
	anexo(w, mimeZip, "mala-direta-"+id.String()+".zip")
	// Depois do primeiro byte o status já foi: a falha no meio só vai para o log e o .zip chega cortado.
	if err := escrever(w); err != nil {
		slog.ErrorContext(r.Context(), "minutas: escrever zip da mala direta", "lote_id", id.String(), "erro", err)
	}
}

// anexo põe o tipo e o nome do download; o FormatMediaType codifica o nome com acento (RFC 2231).
func anexo(w http.ResponseWriter, tipo, nome string) {
	w.Header().Set("Content-Type", tipo)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": nome}))
}

// responderErroMala traduz os erros do download da mala direta (404 e 409 do contrato).
func responderErroMala(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "lote ou linha nao encontrado")
	case errors.Is(err, errNaoMalaDireta):
		sessao.Problema(w, http.StatusConflict, "o lote nao e de mala direta")
	case errors.Is(err, errLinhaComErro):
		sessao.Problema(w, http.StatusConflict, "a linha esta com erro")
	case errors.Is(err, errNenhumaPronta):
		sessao.Problema(w, http.StatusConflict, "nenhuma linha ficou pronta")
	case errors.Is(err, ErrModeloSumiu):
		sessao.Problema(w, http.StatusConflict, "o modelo .docx nao existe mais")
	case errors.Is(err, errDocxNaoAbre):
		sessao.Problema(w, http.StatusConflict, "o modelo .docx nao abre")
	default:
		responderErro(w, r, "mala direta", err)
	}
}
