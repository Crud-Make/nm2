package captacao

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxFonte é o corpo-max do contrato nas rotas de criar e alterar.
const corpoMaxFonte = 4096

// Rotas devolve as rotas de admin das fontes (só admin) e a entrada pública de leads.
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	p := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), h)
	}
	rotas := []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/fontes-de-lead", Handler: p(m.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/fontes-de-lead", Handler: limitarCorpo(p(m.criarHTTP))},
		{Metodo: http.MethodPatch, Caminho: "/v1/fontes-de-lead/{id}", Handler: limitarCorpo(p(m.alterarHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/fontes-de-lead/{id}/segredo", Handler: p(m.gerarSegredoHTTP)},
		{Metodo: http.MethodDelete, Caminho: "/v1/fontes-de-lead/{id}/segredo", Handler: p(m.removerSegredoHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/fontes-de-lead/{id}/chegadas", Handler: p(m.chegadasHTTP)},
		{Metodo: http.MethodPost, Caminho: "/entrada/{token}", Handler: m.receberHTTP},
	}
	return append(rotas, m.rotasUtm(v)...)
}

type fonteJSON struct {
	ID               string     `json:"id"`
	Nome             string     `json:"nome"`
	URL              string     `json:"url"`
	Ativa            bool       `json:"ativa"`
	TemSegredo       bool       `json:"temSegredo"`
	TemplateID       string     `json:"templateId,omitempty"`
	IAChama          bool       `json:"iaChama"`
	RedirecionarPara string     `json:"redirecionarPara,omitempty"`
	UltimaChegadaEm  *time.Time `json:"ultimaChegadaEm,omitempty"`
}

func (m *Modulo) paraJSON(f Fonte) fonteJSON {
	j := fonteJSON{
		ID: f.ID.String(), Nome: f.Nome, URL: m.urlPublica + "/entrada/" + f.Token, Ativa: f.Ativa,
		TemSegredo: f.TemSegredo, IAChama: f.IAChama, RedirecionarPara: f.RedirecionarPara,
	}
	if f.TemplateID.Valid {
		j.TemplateID = f.TemplateID.String()
	}
	if !f.UltimaChegadaEm.IsZero() {
		j.UltimaChegadaEm = &f.UltimaChegadaEm
	}
	return j
}

type corpoFonte struct {
	Nome             *string      `json:"nome"`
	Ativa            *bool        `json:"ativa"`
	TemplateID       *pgtype.UUID `json:"templateId"`
	IAChama          *bool        `json:"iaChama"`
	RedirecionarPara *string      `json:"redirecionarPara"`
}

func (c corpoFonte) dados() Dados {
	return Dados(c)
}

// valido confere nome (1 a 80) e página de obrigado (http/https, até 500); obrigatório diz se o nome precisa vir.
func (c corpoFonte) valido(obrigatorio bool) bool {
	if c.Nome == nil {
		return !obrigatorio
	}
	if n := utf8.RuneCountInString(*c.Nome); n < 1 || n > 80 {
		return false
	}
	return c.redirecionamentoValido()
}

func (c corpoFonte) redirecionamentoValido() bool {
	if c.RedirecionarPara == nil || *c.RedirecionarPara == "" {
		return true
	}
	u, err := url.Parse(*c.RedirecionarPara)
	return err == nil && len(*c.RedirecionarPara) <= 500 && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func lerFonte(w http.ResponseWriter, r *http.Request, obrigatorio bool) (corpoFonte, bool) {
	var c corpoFonte
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxFonte)).Decode(&c)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return c, false
	}
	if err != nil || !c.valido(obrigatorio) {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return c, false
	}
	return c, true
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("captacao: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	slog.ErrorContext(r.Context(), "captacao: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}

// limitarCorpo dá 413 antes da sessão, como nos outros módulos.
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxFonte {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}

// idDaRota lê e confere o {id}; devolve também o tenant da sessão.
func idDaRota(w http.ResponseWriter, r *http.Request) (tenant, id pgtype.UUID, ok bool) {
	tenant, _ = sessao.TenantID(r.Context())
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return tenant, id, false
	}
	return tenant, id, true
}
