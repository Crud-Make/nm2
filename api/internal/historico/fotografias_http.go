package historico

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const corpoDecisao = 4096 // x-limites do contrato

// RotasFotografias devolve as rotas de /v1/historico/fotografias com os limites do contrato; todas só admin.
func (m *Modulo) RotasFotografias(v sessao.Validador) []rota.Rota {
	p := func(n int, janela time.Duration, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(n, janela), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/historico/fotografias", Handler: p(60, time.Minute, m.listarFotografiasHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/historico/fotografias", Handler: cortarCorpo(maxArquivo, p(6, time.Hour, m.carregarHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/historico/fotografias/{id}", Handler: p(60, time.Minute, m.verFotografiaHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/historico/fotografias/{id}/decisao", Handler: cortarCorpo(corpoDecisao, p(30, time.Minute, m.decidirHTTP))},
	}
}

func (m *Modulo) listarFotografiasHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	lista, err := m.ListarFotografias(r.Context(), quem.TenantID)
	if err != nil {
		m.falhar(w, r, "listar fotografias", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": lista})
}

func (m *Modulo) verFotografiaHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	rel, err := m.VerFotografia(r.Context(), quem.TenantID, id)
	if err != nil {
		m.falhar(w, r, "ver fotografia", err)
		return
	}
	responder(w, http.StatusOK, rel)
}

func (m *Modulo) decidirHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	// fotografia de outro escritório dá 404 antes de ler o corpo (Security Gate entre tenants).
	if _, err := m.lerFotografia(r.Context(), db.New(m.pool), quem.TenantID, id); err != nil {
		m.registrar(r, quem, "decidir_fotografia", id, 1, err)
		m.falhar(w, r, "decidir fotografia", err)
		return
	}
	var corpo struct {
		Decisao string `json:"decisao"`
		Motivo  string `json:"motivo"`
	}
	if !lerJSON(w, r, &corpo) {
		return
	}
	if (corpo.Decisao != "validar" && corpo.Decisao != "rejeitar" && corpo.Decisao != "tornar_referencia") || len([]rune(corpo.Motivo)) > 500 {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	f, err := m.DecidirFotografia(r.Context(), quem, id, corpo.Decisao, corpo.Motivo)
	m.registrar(r, quem, "decidir_fotografia_"+corpo.Decisao, id, 1, err)
	if err != nil {
		m.falhar(w, r, "decidir fotografia", err)
		return
	}
	responder(w, http.StatusOK, f)
}

// registrar audita a ação do admin (origem http); o motivo é só a classe do erro, nunca conteúdo.
func (m *Modulo) registrar(r *http.Request, quem sessao.Identidade, ferramenta string, foto pgtype.UUID, itens int, err error) {
	if m.auditar == nil {
		return
	}
	a := Auditoria{Ferramenta: ferramenta, Resultado: "ok", Itens: itens, Origem: "http", FotografiaID: foto}
	switch {
	case errors.As(err, new(*ErrCargaRejeitada)):
		a.Resultado, a.Motivo, a.Itens = "recusada", "arquivo fora do esperado", 0
	case errors.Is(err, ErrNaoEncontrado), errors.Is(err, errJaDecidida), errors.Is(err, errChaveReusada):
		a.Resultado, a.Motivo, a.Itens = "recusada", err.Error(), 0
	case err != nil:
		a.Resultado, a.Motivo, a.Itens = "erro", "erro interno", 0
	}
	m.auditar(r.Context(), quem, a)
}

// falhar traduz o erro no status do contrato; o resto é 500 sem detalhe.
func (m *Modulo) falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if rej, ok := errors.AsType[*ErrCargaRejeitada](err); ok {
		responder(w, http.StatusUnprocessableEntity, rej.Relatorio.rejeitado())
		return
	}
	switch {
	case errors.Is(err, ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
	case errors.Is(err, errJaDecidida):
		sessao.Problema(w, http.StatusConflict, "Esta versao ja foi decidida ou ainda nao foi validada")
	case errors.Is(err, errChaveReusada):
		sessao.Problema(w, http.StatusConflict, "Idempotency-Key ja usada com outro arquivo")
	default:
		slog.ErrorContext(r.Context(), "historico: "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

// lerJSON decodifica sem campo desconhecido; corpo grande dá 413, inválido 400.
func lerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return false
	}
	return true
}

// idDoCaminho: id que não é uuid não existe, então 404 como o de outro tenant.
func idDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return id, false
	}
	return id, true
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo) // cliente que caiu não tem a quem avisar
}

// cortarCorpo recusa com 413 pelo Content-Length antes da sessão; o MaxBytesReader cobre o corpo sem tamanho.
func cortarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}
