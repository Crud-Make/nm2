package calculo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/internal/db"
)

// seriesDoCalculo são as quatro séries que a planilha pode usar.
var seriesDoCalculo = []string{indiceINPC, indiceSELIC, indicePoupanca, indiceSalarioMinimo}

// carregarSeries lê do banco as séries do ano anterior à DIB até a data final; o salário mínimo vai até o último mês
// guardado, para o teto da RPV (item 12). Tabela vazia é ErrSemIndices (503).
func carregarSeries(ctx context.Context, q *db.Queries, e EntradaAtrasados) (Series, error) {
	ultimos, err := q.ListarUltimosMeses(ctx)
	if err != nil {
		return nil, fmt.Errorf("últimos meses dos índices: %w", err)
	}
	if len(ultimos) == 0 {
		return nil, ErrSemIndices
	}
	de := time.Date(e.DIB.Year()-1, time.January, 1, 0, 0, 0, 0, time.UTC)
	s := Series{}
	for _, serie := range seriesDoCalculo {
		ate := e.DataFinal
		for _, u := range ultimos {
			if u.Indice == serie && serie == indiceSalarioMinimo && u.UltimoMes.Time.After(ate) {
				ate = u.UltimoMes.Time
			}
		}
		if s[serie], err = lerSerie(ctx, q, serie, de, ate); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func lerSerie(ctx context.Context, q *db.Queries, serie string, de, ate time.Time) (map[competencia]float64, error) {
	linhas, err := q.ListarIndices(ctx, db.ListarIndicesParams{Indice: serie, De: pgtype.Date{Time: de, Valid: true},
		Ate: pgtype.Date{Time: ate, Valid: true}})
	if err != nil {
		return nil, fmt.Errorf("ler série %s: %w", serie, err)
	}
	valores := make(map[competencia]float64, len(linhas))
	for _, l := range linhas {
		v, err := l.Valor.Float64Value()
		if err != nil {
			return nil, fmt.Errorf("valor da série %s: %w", serie, err)
		}
		valores[competenciaDe(l.Mes.Time)] = v.Float64
	}
	return valores, nil
}
