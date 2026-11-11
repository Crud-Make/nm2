package minutas

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

func (m *Modulo) verPainelHTTP(w http.ResponseWriter, r *http.Request) {
	var advogado pgtype.UUID
	if a := r.URL.Query().Get("advogadoId"); a != "" && advogado.Scan(a) != nil {
		sessao.Problema(w, http.StatusBadRequest, "advogadoId invalido")
		return
	}
	id := identidade(r)
	pedido := PedidoPainel{
		TenantID: id.TenantID, UsuarioID: id.UsuarioID, VeTodos: id.Papel.Alcanca(sessao.Gestor),
		Mes: r.URL.Query().Get("mes"), AdvogadoID: advogado,
	}
	painel, err := m.Painel(r.Context(), pedido, time.Now())
	switch {
	case errors.Is(err, ErrMesInvalido):
		sessao.Problema(w, http.StatusBadRequest, "mes invalido: use AAAA-MM")
	case errors.Is(err, ErrSoOProprio):
		sessao.Problema(w, http.StatusForbidden, "o atendente so ve o proprio uso")
	case err != nil:
		responderErro(w, r, "painel", err)
	default:
		responder(w, http.StatusOK, painel)
	}
}
