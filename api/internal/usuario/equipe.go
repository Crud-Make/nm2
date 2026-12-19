package usuario

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// membroDaEquipe é o schema UsuarioDaEquipe do contrato; o e-mail é só do avatar do chat (spec 041).
type membroDaEquipe struct {
	ID    string   `json:"id"`
	Nome  string   `json:"nome"`
	Papel string   `json:"papel"`
	Email string   `json:"email"`
	Areas []string `json:"areas"`
}

// equipe responde GET /v1/usuarios: a equipe ativa do tenant da sessão, por nome (spec 031).
func (m *Modulo) equipe(w http.ResponseWriter, r *http.Request) {
	id, _ := sessao.Ler(r.Context())
	linhas, err := db.New(m.pool).ListarEquipe(r.Context(), id.TenantID)
	if err != nil {
		slog.ErrorContext(r.Context(), "equipe: listar", "erro", err, "tenant_id", id.TenantID.String())
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	itens := make([]membroDaEquipe, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, membroDaEquipe{ID: l.ID.String(), Nome: l.Nome, Papel: l.Papel, Email: l.Email, Areas: semNulo(l.Areas)})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"itens": itens}) // cliente que já foi embora não é erro
}
