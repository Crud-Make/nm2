package audiencia

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
)

// SemCiente é a audiência agendada com o item "Cliente ciente" em aberto.
type SemCiente struct {
	ID       pgtype.UUID
	DataHora time.Time
}

// SemCienteDoCliente lista as audiências futuras do cliente sem o "Cliente ciente" marcado (spec 044, R1).
func SemCienteDoCliente(ctx context.Context, b Banco, tenantID, clienteID pgtype.UUID) ([]SemCiente, error) {
	linhas, err := db.New(b).AgendadasSemItem(ctx, db.AgendadasSemItemParams{TenantID: tenantID, ClienteID: clienteID, Rotulo: ItemClienteCiente})
	if err != nil {
		return nil, fmt.Errorf("audiências sem ciente: %w", err)
	}
	lista := make([]SemCiente, len(linhas))
	for i, l := range linhas {
		lista[i] = SemCiente{ID: l.ID, DataHora: l.DataHora.Time}
	}
	return lista, nil
}
