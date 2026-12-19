package usuario

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// trocarAreas responde PATCH /v1/usuarios/{id}: a direção (rota admin) troca as áreas de alguém do próprio escritório.
func (m *Modulo) trocarAreas(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	// Confere o usuário antes de ler o corpo: o de outro escritório dá 404 sem olhar o que veio (Security Gate).
	if _, err := db.New(m.pool).BuscarUsuario(r.Context(), db.BuscarUsuarioParams{TenantID: quem.TenantID, ID: id}); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	var corpo struct {
		Areas []string `json:"areas"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&corpo); err != nil || corpo.Areas == nil || !conhecimento.AreasValidas(corpo.Areas) {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	l, err := db.New(m.pool).TrocarAreas(r.Context(), db.TrocarAreasParams{TenantID: quem.TenantID, ID: id, Areas: corpo.Areas})
	if errors.Is(err, pgx.ErrNoRows) {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "usuario: trocar areas", "erro", err, "tenant_id", quem.TenantID.String())
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(membroDaEquipe{ID: l.ID.String(), Nome: l.Nome, Papel: l.Papel, Email: l.Email, Areas: semNulo(l.Areas)}) // cliente que já foi embora não é erro
}

// semNulo devolve vazio no lugar de nulo: o contrato exige a lista.
func semNulo(areas []string) []string {
	if areas == nil {
		return []string{}
	}
	return areas
}
