package calculo

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/internal/db"
)

// leitorDoBanco cumpre motor.Leitor com indices_economicos: valor exato (big.Rat), mês ausente fora do mapa.
type leitorDoBanco struct {
	q *db.Queries
}

// Serie lê nome de de até ate (AAAA-MM, inclusive).
func (l leitorDoBanco) Serie(ctx context.Context, nome, de, ate string) (map[string]*big.Rat, error) {
	ini, err := time.Parse("2006-01", de)
	if err != nil {
		return nil, fmt.Errorf("mês inicial %q: %w", de, err)
	}
	fim, err := time.Parse("2006-01", ate)
	if err != nil {
		return nil, fmt.Errorf("mês final %q: %w", ate, err)
	}
	linhas, err := l.q.ListarIndices(ctx, db.ListarIndicesParams{Indice: nome, De: pgtype.Date{Time: ini, Valid: true},
		Ate: pgtype.Date{Time: fim, Valid: true}})
	if err != nil {
		return nil, fmt.Errorf("ler série %s: %w", nome, err)
	}
	valores := make(map[string]*big.Rat, len(linhas))
	for _, linha := range linhas {
		v, err := exato(linha.Valor)
		if err != nil {
			return nil, fmt.Errorf("valor da série %s: %w", nome, err)
		}
		valores[linha.Mes.Time.Format("2006-01")] = v
	}
	return valores, nil
}
