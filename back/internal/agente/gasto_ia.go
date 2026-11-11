package agente

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TetoEstourado diz se o gasto de IA do escritório no mês chegou ao teto (spec 023), para outro módulo que chama a IA
// conferir antes; falha ao ler segue sem bloquear, como o turno (cenário 11).
func TetoEstourado(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, tetoPadraoDolares float64) bool {
	return novoConsumo(pool, tetoPadraoDolares).bloqueado(ctx, tenant)
}

// SomarGastoIA põe no gasto do mês o custo de uma chamada feita por outro módulo, com os avisos de 80% e do teto
// (spec 023, cenário 1); falha ao somar só loga.
func SomarGastoIA(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, tetoPadraoDolares, centavos float64) {
	novoConsumo(pool, tetoPadraoDolares).somar(ctx, tenant, centavos)
}
