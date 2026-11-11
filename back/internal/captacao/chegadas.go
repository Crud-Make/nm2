package captacao

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// Chegada é um envio para a fonte, com o resultado e, se recusado, o motivo.
type Chegada struct {
	ID          pgtype.UUID
	RecebidaEm  time.Time
	Resultado   string
	Motivo      string
	ContatoID   pgtype.UUID
	ContatoNome string
}

const paginaChegadas = 50

// ListarChegadas devolve a página das mais recentes; proximo é o cursor da seguinte (vazio na última).
func (m *Modulo) ListarChegadas(ctx context.Context, tenantID, fonteID, depoisDe pgtype.UUID) (itens []Chegada, proximo pgtype.UUID, err error) {
	q := db.New(m.pool)
	existe, err := q.FonteExiste(ctx, db.FonteExisteParams{TenantID: tenantID, ID: fonteID})
	if err != nil {
		return nil, pgtype.UUID{}, fmt.Errorf("conferir fonte: %w", err)
	}
	if !existe {
		return nil, pgtype.UUID{}, ErrNaoEncontrada
	}
	linhas, err := q.ListarChegadas(ctx, db.ListarChegadasParams{TenantID: tenantID, FonteID: fonteID, DepoisDe: depoisDe})
	if err != nil {
		return nil, pgtype.UUID{}, fmt.Errorf("listar chegadas: %w", err)
	}
	if len(linhas) > paginaChegadas {
		linhas = linhas[:paginaChegadas]
		proximo = linhas[paginaChegadas-1].ID
	}
	for _, l := range linhas {
		itens = append(itens, Chegada{
			ID: l.ID, RecebidaEm: l.RecebidaEm.Time, Resultado: l.Resultado, Motivo: l.Motivo.String,
			ContatoID: l.ContatoID, ContatoNome: l.ContatoNome.String,
		})
	}
	return itens, proximo, nil
}
