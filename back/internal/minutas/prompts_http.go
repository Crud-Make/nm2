package minutas

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxPrompt é o x-limites do POST e do PUT de /v1/prompts-minuta.
const corpoMaxPrompt = 16 << 10

type corpoPrompt struct {
	EntradaPrompt
	ChaveIdempotencia string `json:"chaveIdempotencia"`
}

// quemPromptDe lê a sessão; gestor e admin cuidam dos prompts do escritório.
func quemPromptDe(r *http.Request) QuemPrompt {
	return QuemPrompt{Quem: quemDe(r), Gestor: identidade(r).Papel.Alcanca(sessao.Gestor)}
}

// idPrompt lê o {id}; malformado responde 404, como o que não existe.
func idPrompt(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "prompt nao encontrado")
		return id, false
	}
	return id, true
}

func (m *Modulo) listarPromptsHTTP(w http.ResponseWriter, r *http.Request) {
	itens, err := m.ListarPrompts(r.Context(), quemPromptDe(r))
	if err != nil {
		responderErro(w, r, "listar prompts", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) criarPromptHTTP(w http.ResponseWriter, r *http.Request) {
	var c corpoPrompt
	if !lerJSON(w, r, &c) {
		return
	}
	var chave pgtype.UUID
	if chave.Scan(c.ChaveIdempotencia) != nil {
		sessao.Problema(w, http.StatusBadRequest, "chaveIdempotencia invalida")
		return
	}
	p, err := m.CriarPrompt(r.Context(), quemPromptDe(r), c.EntradaPrompt, chave)
	responderPrompt(w, r, http.StatusCreated, p, err)
}

func (m *Modulo) editarPromptHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idPrompt(w, r)
	if !ok {
		return
	}
	// O 404 do prompt alheio vem antes de ler o corpo (Security Gate).
	if _, err := promptParaMexer(r.Context(), db.New(m.pool), quemPromptDe(r), id); err != nil {
		responderPrompt(w, r, 0, PromptMinuta{}, err)
		return
	}
	var e EntradaPrompt
	if !lerJSON(w, r, &e) {
		return
	}
	p, err := m.EditarPrompt(r.Context(), quemPromptDe(r), id, e)
	responderPrompt(w, r, http.StatusOK, p, err)
}

func (m *Modulo) apagarPromptHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idPrompt(w, r)
	if !ok {
		return
	}
	if err := m.ApagarPrompt(r.Context(), quemPromptDe(r), id); err != nil {
		responderPrompt(w, r, 0, PromptMinuta{}, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// responderPrompt traduz os erros dos casos de uso do prompt; sem erro, responde o prompt com o status.
func responderPrompt(w http.ResponseWriter, r *http.Request, status int, p PromptMinuta, err error) {
	switch {
	case err == nil:
		responder(w, status, p)
	case errors.Is(err, ErrPromptNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "prompt nao encontrado")
	case errors.Is(err, ErrPromptSemPermissao):
		sessao.Problema(w, http.StatusForbidden, "so o dono, ou o gestor no prompt do escritorio")
	case errors.Is(err, ErrPromptNomeRepetido):
		problemaComDetalhe(w, http.StatusConflict, "nome repetido", "Já existe um prompt com esse nome.")
	case errors.Is(err, ErrPromptInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "nome, texto, modo ou escopo fora do limite")
	default:
		responderErro(w, r, "prompt", err)
	}
}
