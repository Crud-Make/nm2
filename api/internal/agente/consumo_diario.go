package agente

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// somarNoDia põe o custo no detalhe por dia e por função; o total do mês continua em consumo_ia (teto).
func somarNoDia(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, agora time.Time, funcao string, centavos float64) error {
	dia := pgtype.Date{Time: time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
	_, err := pool.Exec(ctx, `INSERT INTO consumo_ia_diario (tenant_id, dia, funcao, centavos) VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, dia, funcao) DO UPDATE SET centavos = consumo_ia_diario.centavos + EXCLUDED.centavos`,
		tenant, dia, funcao, centavos)
	if err != nil {
		return fmt.Errorf("somar consumo do dia: %w", err)
	}
	return nil
}

// FuncaoConsumo é o gasto de uma função no mês.
type FuncaoConsumo struct {
	Funcao   string  `json:"funcao"`
	Centavos float64 `json:"centavos"`
}

// DiaConsumo é o gasto de uma função num dia.
type DiaConsumo struct {
	Dia      string  `json:"dia"`
	Funcao   string  `json:"funcao"`
	Centavos float64 `json:"centavos"`
}

// ConsumoDaIA é o schema ConsumoDaIA: total do mês, por função e por dia, em centavos de dólar.
type ConsumoDaIA struct {
	Mes           string          `json:"mes"`
	TotalCentavos float64         `json:"totalCentavos"`
	PorFuncao     []FuncaoConsumo `json:"porFuncao"`
	PorDia        []DiaConsumo    `json:"porDia"`
	TetoCentavos  float64         `json:"tetoCentavos"`
	TetoProprio   bool            `json:"tetoProprio"`
}

// LerConsumoDaIA devolve o gasto da IA do tenant no mês (primeiro dia, fuso de São Paulo); o que o total tem a mais
// que o detalhe (gasto de antes do detalhe por dia) entra como "outros".
func LerConsumoDaIA(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, mes time.Time) (ConsumoDaIA, error) {
	fim := mes.AddDate(0, 1, 0)
	out := ConsumoDaIA{Mes: mes.Format(time.DateOnly), PorFuncao: []FuncaoConsumo{}, PorDia: []DiaConsumo{}}
	err := pool.QueryRow(ctx, `SELECT COALESCE((SELECT centavos::float8 FROM consumo_ia WHERE tenant_id = $1 AND mes = $2), 0)`,
		tenant, mes).Scan(&out.TotalCentavos)
	if err != nil {
		return out, fmt.Errorf("ler total do consumo: %w", err)
	}
	rows, err := pool.Query(ctx, `SELECT dia, funcao, centavos FROM consumo_ia_diario
		WHERE tenant_id = $1 AND dia >= $2 AND dia < $3 ORDER BY dia, funcao`, tenant, mes, fim)
	if err != nil {
		return out, fmt.Errorf("ler consumo por dia: %w", err)
	}
	defer rows.Close()
	soma, porFuncao := 0.0, map[string]float64{}
	for rows.Next() {
		var d DiaConsumo
		var dia time.Time
		if err := rows.Scan(&dia, &d.Funcao, &d.Centavos); err != nil {
			return out, fmt.Errorf("ler dia do consumo: %w", err)
		}
		d.Dia = dia.Format(time.DateOnly)
		out.PorDia = append(out.PorDia, d)
		porFuncao[d.Funcao] += d.Centavos
		soma += d.Centavos
	}
	if err := rows.Err(); err != nil {
		return out, fmt.Errorf("ler consumo por dia: %w", err)
	}
	if resto := out.TotalCentavos - soma; resto > 0.01 {
		porFuncao["outros"] += resto
	}
	for f, c := range porFuncao {
		out.PorFuncao = append(out.PorFuncao, FuncaoConsumo{Funcao: f, Centavos: c})
	}
	slices.SortFunc(out.PorFuncao, func(a, b FuncaoConsumo) int { return cmp.Compare(b.Centavos, a.Centavos) })
	return out, nil
}
