package conexao

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxToken é o corpo-max do contrato nas rotas de token.
const corpoMaxToken = 4096

// Rotas devolve as 5 rotas de Conexões (spec 007), com papel mínimo e limite por sessão do x-limites.
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	p := func(papel sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(porMinuto, time.Minute), h)
	}
	const (
		atendente = sessao.Atendente
		admin     = sessao.Admin
	)
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/conexoes", Handler: p(atendente, 120, m.listar)},
		{Metodo: http.MethodPut, Caminho: "/v1/conexoes/whatsapp/token", Handler: limitarCorpo(p(admin, 10, m.trocar("whatsapp")))},
		{Metodo: http.MethodPut, Caminho: "/v1/conexoes/instagram/token", Handler: limitarCorpo(p(admin, 10, m.trocar("instagram")))},
		{Metodo: http.MethodPost, Caminho: "/v1/conexoes/outlook", Handler: p(admin, 10, m.conectarOutlook)},
		{Metodo: http.MethodGet, Caminho: "/v1/conexoes/outlook", Handler: p(admin, 60, m.situacaoOutlook)},
	}
}

type conexaoJSON struct {
	Tipo     string     `json:"tipo"`
	Situacao string     `json:"situacao"`
	Conta    string     `json:"conta,omitempty"`
	UltimaEm *time.Time `json:"ultimaEm,omitempty"`
	VenceEm  *time.Time `json:"venceEm,omitempty"`
}

func paraJSON(c Cartao) conexaoJSON {
	j := conexaoJSON{Tipo: c.Tipo, Situacao: c.Situacao, Conta: c.Conta}
	if !c.UltimaEm.IsZero() {
		j.UltimaEm = &c.UltimaEm
	}
	if !c.VenceEm.IsZero() {
		j.VenceEm = &c.VenceEm
	}
	return j
}

type loginJSON struct {
	Situacao string `json:"situacao"`
	Codigo   string `json:"codigo,omitempty"`
	Link     string `json:"link,omitempty"`
	Email    string `json:"email,omitempty"`
}

func responder(w http.ResponseWriter, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("conexao: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

func tenantDaSessao(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	t, ok := sessao.TenantID(r.Context())
	if !ok {
		sessao.Problema(w, http.StatusUnauthorized, "sessao invalida")
	}
	return t, ok
}

func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErroSemCanal):
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
	case errors.Is(err, meta.ErrTokenRecusado):
		sessao.Problema(w, http.StatusUnprocessableEntity, "a Meta recusou o token")
	case errors.Is(err, meta.ErrTokenOutraConta):
		sessao.Problema(w, http.StatusUnprocessableEntity, "o token e de outra conta")
	case errors.Is(err, meta.ErrMetaFora):
		sessao.Problema(w, http.StatusServiceUnavailable, "meta indisponivel")
	case errors.Is(err, ErroSemMicrosoft), errors.Is(err, ErroMicrosoftFora):
		sessao.Problema(w, http.StatusServiceUnavailable, "microsoft indisponivel")
	default:
		// O erro pode embrulhar a resposta de um terceiro, nunca o token: ele não entra em nenhum erro.
		slog.ErrorContext(r.Context(), "conexao: "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

func (m *Modulo) listar(w http.ResponseWriter, r *http.Request) {
	tenant, ok := tenantDaSessao(w, r)
	if !ok {
		return
	}
	cartoes, err := m.Listar(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "listar", err)
		return
	}
	itens := make([]conexaoJSON, 0, len(cartoes))
	for _, c := range cartoes {
		itens = append(itens, paraJSON(c))
	}
	responder(w, map[string]any{"itens": itens})
}

func (m *Modulo) trocar(tipo string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, ok := tenantDaSessao(w, r)
		if !ok {
			return
		}
		var corpo struct {
			Token string `json:"token"`
		}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxToken)).Decode(&corpo)
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		token := strings.TrimSpace(corpo.Token)
		if err != nil || len(token) < 20 || len(token) > 1024 || strings.ContainsAny(token, " \t\r\n") {
			sessao.Problema(w, http.StatusBadRequest, "token invalido")
			return
		}
		cartao, err := m.TrocarToken(r.Context(), tenant, tipo, token)
		if err != nil {
			falhar(w, r, "trocar token", err)
			return
		}
		responder(w, paraJSON(cartao))
	}
}

func (m *Modulo) conectarOutlook(w http.ResponseWriter, r *http.Request) {
	tenant, ok := tenantDaSessao(w, r)
	if !ok {
		return
	}
	l, err := m.IniciarOutlook(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "iniciar outlook", err)
		return
	}
	responder(w, loginJSON(l))
}

func (m *Modulo) situacaoOutlook(w http.ResponseWriter, r *http.Request) {
	tenant, ok := tenantDaSessao(w, r)
	if !ok {
		return
	}
	l, err := m.SituacaoOutlook(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "situacao outlook", err)
		return
	}
	responder(w, loginJSON(l))
}

// limitarCorpo dá 413 antes da sessão, como nos outros módulos.
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxToken {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}
