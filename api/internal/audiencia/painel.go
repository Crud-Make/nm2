package audiencia

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia/internal/db"
)

// DoPainel é uma audiência agendada como o painel Jurídico mostra (spec 049-B, item 9).
type DoPainel struct {
	ID     pgtype.UUID
	Tipo   string
	Inicio time.Time
}

// ParaPainel devolve a próxima agendada depois de agora (nil sem nenhuma) e as agendadas de [de, ate).
func ParaPainel(ctx context.Context, b Banco, tenant pgtype.UUID, agora, de, ate time.Time) (*DoPainel, []DoPainel, error) {
	q := db.New(b)
	prox, err := q.ProximaAgendada(ctx, db.ProximaAgendadaParams{TenantID: tenant, Agora: emTS(agora)})
	if err != nil {
		return nil, nil, fmt.Errorf("próxima audiência: %w", err)
	}
	doDia, err := q.AgendadasNoIntervalo(ctx, db.AgendadasNoIntervaloParams{TenantID: tenant, De: emTS(de), Ate: emTS(ate)})
	if err != nil {
		return nil, nil, fmt.Errorf("audiências de hoje: %w", err)
	}
	var proxima *DoPainel
	if len(prox) == 1 {
		proxima = &DoPainel{ID: prox[0].ID, Tipo: prox[0].Tipo, Inicio: prox[0].DataHora.Time}
	}
	hoje := make([]DoPainel, len(doDia))
	for i, a := range doDia {
		hoje[i] = DoPainel{ID: a.ID, Tipo: a.Tipo, Inicio: a.DataHora.Time}
	}
	return proxima, hoje, nil
}

// ContarRealizadas conta as realizadas em [de, ate) (spec 049-B, item 12).
func ContarRealizadas(ctx context.Context, b Banco, tenant pgtype.UUID, de, ate time.Time) (int64, error) {
	n, err := db.New(b).ContarRealizadas(ctx, db.ContarRealizadasParams{TenantID: tenant, De: emTS(de), Ate: emTS(ate)})
	if err != nil {
		return 0, fmt.Errorf("audiências realizadas: %w", err)
	}
	return n, nil
}

func emTS(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
