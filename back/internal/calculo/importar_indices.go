package calculo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/calculo/internal/db"
)

// ImportarIndices busca as quatro séries no SGS e grava por upsert em (indice, mes): rodar de novo não duplica e a
// revisão do Bacen sobrescreve. Série por série: a que falhou não impede as outras e volta no erro, para o River
// tentar de novo (spec 035, cenários de falha).
func ImportarIndices(ctx context.Context, pool *pgxpool.Pool, b Bacen, hoje time.Time) error {
	var erros []error
	for _, serie := range seriesDoCalculo {
		if err := importarSerie(ctx, db.New(pool), b, serie, hoje); err != nil {
			erros = append(erros, fmt.Errorf("série %s: %w", serie, err))
		}
	}
	return errors.Join(erros...)
}

func importarSerie(ctx context.Context, q *db.Queries, b Bacen, serie string, hoje time.Time) error {
	pontos, err := b.buscar(ctx, codigoSGS[serie], inicioDaImportacao, hoje)
	if err != nil {
		return err
	}
	p := db.SalvarIndicesParams{Indice: serie, Fonte: "sgs:" + codigoSGS[serie]}
	for _, ponto := range pontos {
		d, err := time.Parse("02/01/2006", ponto.Data)
		if err != nil {
			return fmt.Errorf("data %q do SGS: %w", ponto.Data, err)
		}
		var v pgtype.Numeric
		if err := v.Scan(ponto.Valor); err != nil {
			return fmt.Errorf("valor %q do SGS: %w", ponto.Valor, err)
		}
		p.Meses = append(p.Meses, pgtype.Date{Time: time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC), Valid: true})
		p.Valores = append(p.Valores, v)
	}
	if len(p.Meses) == 0 {
		return nil
	}
	mudou, err := q.SalvarIndices(ctx, p)
	if err != nil {
		return fmt.Errorf("gravar: %w", err)
	}
	slog.InfoContext(ctx, "calculo: índices importados", "indice", serie, "meses", len(p.Meses), "mudaram", mudou)
	return nil
}
