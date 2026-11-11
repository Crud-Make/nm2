package minutas

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const (
	maxNomeHabilidade  = 120
	maxTextoHabilidade = 4000
)

// habilidadeJSON é o schema Habilidade do contrato.
type habilidadeJSON struct {
	ID       string    `json:"id"`
	Nome     string    `json:"nome"`
	Texto    string    `json:"texto"`
	Ativa    bool      `json:"ativa"`
	CriadoEm time.Time `json:"criadoEm"`
}

func deHabilidade(h db.HabilidadeMinuta) habilidadeJSON {
	return habilidadeJSON{ID: h.ID.String(), Nome: h.Nome, Texto: h.Texto, Ativa: h.Ativa, CriadoEm: h.CriadoEm.Time}
}

type corpoHabilidade struct {
	Nome  string `json:"nome"`
	Texto string `json:"texto"`
	Ativa *bool  `json:"ativa"`
}

// valida confere os limites do contrato; no PUT, ativa é obrigatório.
func (c corpoHabilidade) valida(exigeAtiva bool) bool {
	n, t := utf8.RuneCountInString(strings.TrimSpace(c.Nome)), utf8.RuneCountInString(strings.TrimSpace(c.Texto))
	return n >= 1 && utf8.RuneCountInString(c.Nome) <= maxNomeHabilidade && t >= 1 &&
		utf8.RuneCountInString(c.Texto) <= maxTextoHabilidade && (!exigeAtiva || c.Ativa != nil)
}

// listarHabilidadesHTTP é o GET /v1/habilidades: ativas e inativas.
func (m *Modulo) listarHabilidadesHTTP(w http.ResponseWriter, r *http.Request) {
	linhas, err := db.New(m.pool).ListarHabilidades(r.Context(), identidade(r).TenantID)
	if err != nil {
		responderErro(w, r, "listar habilidades", fmt.Errorf("listar habilidades: %w", err))
		return
	}
	itens := make([]habilidadeJSON, 0, len(linhas))
	for _, h := range linhas {
		itens = append(itens, deHabilidade(h))
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

// criarHabilidadeHTTP é o POST /v1/habilidades: nasce ativa.
func (m *Modulo) criarHabilidadeHTTP(w http.ResponseWriter, r *http.Request) {
	var c corpoHabilidade
	if !lerJSON(w, r, &c) {
		return
	}
	if !c.valida(false) {
		sessao.Problema(w, http.StatusUnprocessableEntity, "nome ou texto fora do limite")
		return
	}
	h, err := db.New(m.pool).CriarHabilidade(r.Context(), db.CriarHabilidadeParams{TenantID: identidade(r).TenantID, Nome: c.Nome, Texto: c.Texto})
	if err != nil {
		responderErro(w, r, "criar habilidade", fmt.Errorf("criar habilidade: %w", err))
		return
	}
	responder(w, http.StatusCreated, deHabilidade(h))
}

// editarHabilidadeHTTP é o PUT /v1/habilidades/{id}; de outro tenant dá 404.
func (m *Modulo) editarHabilidadeHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	var c corpoHabilidade
	if !lerJSON(w, r, &c) {
		return
	}
	if !c.valida(true) {
		sessao.Problema(w, http.StatusUnprocessableEntity, "nome, texto ou ativa fora do limite")
		return
	}
	h, err := db.New(m.pool).EditarHabilidade(r.Context(), db.EditarHabilidadeParams{
		TenantID: identidade(r).TenantID, ID: id, Nome: c.Nome, Texto: c.Texto, Ativa: *c.Ativa,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNaoEncontrada
	}
	if err != nil {
		responderErro(w, r, "editar habilidade", err)
		return
	}
	responder(w, http.StatusOK, deHabilidade(h))
}

// desativarHabilidadeHTTP é o DELETE /v1/habilidades/{id}; repetir dá 204, de outro tenant 404.
func (m *Modulo) desativarHabilidadeHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant := identidade(r).TenantID
	n, err := db.New(m.pool).DesativarHabilidade(r.Context(), db.DesativarHabilidadeParams{TenantID: tenant, ID: id})
	if err == nil && n == 0 {
		err = ErrNaoEncontrada
	}
	if err != nil {
		responderErro(w, r, "desativar habilidade", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
