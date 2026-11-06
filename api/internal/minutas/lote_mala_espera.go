package minutas

import (
	"context"
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// PlanilhaLote é o schema PlanilhaLote do contrato (o branch da mala direta o completa e apaga este arquivo).
type PlanilhaLote struct{}

func (m *Modulo) pedirLoteMalaDiretaHTTP(w http.ResponseWriter, _ *http.Request, _ corpoLote) {
	sessao.Problema(w, http.StatusUnprocessableEntity, "mala direta ainda nao disponivel")
}

func (m *Modulo) completarLoteMalaDireta(_ context.Context, _ db.LoteMinuta, _ *Lote) error {
	return nil
}
