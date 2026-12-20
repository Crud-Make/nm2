package calculo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/calculo/internal/db"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// seriesImportadas são as da spec 035 mais as da spec 094; a meta SELIC é diária no SGS e vira um valor por mês.
var seriesImportadas = append(append([]string{}, seriesDoCalculo...), motor.SerieIPCA, motor.SerieIPCA15, motor.SerieIPCAE,
	motor.SerieTR, motor.SerieTaxaLegal, motor.SerieFatorSELICTL, motor.SerieMetaSELIC)

// ImportarIndices busca as séries no SGS e grava por upsert em (indice, mes): rodar de novo não duplica e a
// revisão do Bacen sobrescreve. Série por série: a que falhou não impede as outras e volta no erro, para o River
// tentar de novo (spec 035, cenários de falha).
func ImportarIndices(ctx context.Context, pool *pgxpool.Pool, b Bacen, hoje time.Time) error {
	var erros []error
	for _, serie := range seriesImportadas {
		if err := importarSerie(ctx, db.New(pool), b, serie, hoje); err != nil {
			erros = append(erros, fmt.Errorf("série %s: %w", serie, err))
		}
	}
	return errors.Join(erros...)
}

// pontoDoDia é um ponto do SGS já com a data lida.
type pontoDoDia struct {
	dia   time.Time
	valor pgtype.Numeric
}

func importarSerie(ctx context.Context, q *db.Queries, b Bacen, serie string, hoje time.Time) error {
	brutos, err := b.buscar(ctx, codigoSGS[serie], inicioDaImportacao, hoje)
	if err != nil {
		return err
	}
	pontos, err := lerPontos(brutos)
	if err != nil {
		return err
	}
	if serie == motor.SerieMetaSELIC {
		pontos = vigenteNoDia1(pontos)
	}
	p := db.SalvarIndicesParams{Indice: serie, Fonte: "sgs:" + codigoSGS[serie]}
	for _, ponto := range pontos {
		d := ponto.dia
		p.Meses = append(p.Meses, pgtype.Date{Time: time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC), Valid: true})
		p.Valores = append(p.Valores, ponto.valor)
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

func lerPontos(brutos []pontoSGS) ([]pontoDoDia, error) {
	pontos := make([]pontoDoDia, 0, len(brutos))
	for _, ponto := range brutos {
		d, err := time.Parse("02/01/2006", ponto.Data)
		if err != nil {
			return nil, fmt.Errorf("data %q do SGS: %w", ponto.Data, err)
		}
		var v pgtype.Numeric
		if err := v.Scan(ponto.Valor); err != nil {
			return nil, fmt.Errorf("valor %q do SGS: %w", ponto.Valor, err)
		}
		pontos = append(pontos, pontoDoDia{dia: d, valor: v})
	}
	return pontos, nil
}

// vigenteNoDia1 reduz a série diária a um valor por mês: o vigente no dia 1º (o último publicado até esse dia), que é
// o que a regra da poupança lê (spec 094, "Dados"). Mês antes do primeiro ponto fica de fora.
func vigenteNoDia1(pontos []pontoDoDia) []pontoDoDia {
	sort.Slice(pontos, func(i, j int) bool { return pontos[i].dia.Before(pontos[j].dia) })
	var meses []pontoDoDia
	i := 0
	for _, ponto := range pontos {
		mes := time.Date(ponto.dia.Year(), ponto.dia.Month(), 1, 0, 0, 0, 0, time.UTC)
		if len(meses) > 0 && !meses[len(meses)-1].dia.Before(mes) {
			continue
		}
		for i+1 < len(pontos) && !pontos[i+1].dia.After(mes) {
			i++
		}
		if !pontos[i].dia.After(mes) {
			meses = append(meses, pontoDoDia{dia: mes, valor: pontos[i].valor})
		}
	}
	return meses
}
