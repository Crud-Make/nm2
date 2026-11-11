package usuario

import (
	"log/slog"
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/usuario/internal/db"
)

// sair revoga a sessão atual; repetir dá 401, porque a sessão já não passa no middleware.
func (m *Modulo) sair(w http.ResponseWriter, r *http.Request) {
	id, _ := sessao.Ler(r.Context()) // Proteger garante a identidade
	_, err := db.New(m.pool).RevogarSessao(r.Context(), db.RevogarSessaoParams{ID: id.SessaoID, TenantID: id.TenantID})
	if err != nil {
		slog.ErrorContext(r.Context(), "logout: revogar", "erro", err, "tenant_id", id.TenantID.String())
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	sessao.ApagarCookie(w)
	w.WriteHeader(http.StatusNoContent)
}
