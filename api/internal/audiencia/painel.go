package audiencia

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia/internal/db"
)

// rotulos são os nomes dos 8 tipos como a tela de audiências mostra (web/src/features/audiencias/rotulos.ts).
var rotulos = map[string]string{
	"conciliacao": "Conciliação", "mediacao": "Mediação", "instrucao_julgamento": "Instrução e Julgamento",
	"una": "Una", "inicial": "Inicial", "justificacao": "Justificação", "custodia": "Custódia", "outras": "Outras",
}

// RotuloDoTipo é o tipo como a tela mostra; o que o escritório criou na lista sai pela chave, com espaço no lugar do "_".
func RotuloDoTipo(tipo string) string {
	return cmp.Or(rotulos[tipo], strings.ReplaceAll(tipo, "_", " "))
}

// DoPainel é uma audiência agendada como o painel Jurídico mostra (spec 049-B, item 9).
type DoPainel struct {
	ID     pgtype.UUID
	Titulo string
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
		proxima = &DoPainel{ID: prox[0].ID, Titulo: rotulos[prox[0].Tipo], Inicio: prox[0].DataHora.Time}
	}
	hoje := make([]DoPainel, len(doDia))
	for i, a := range doDia {
		hoje[i] = DoPainel{ID: a.ID, Titulo: rotulos[a.Tipo], Inicio: a.DataHora.Time}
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
