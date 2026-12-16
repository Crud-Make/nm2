package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// ErrTetoInvalido é o teto negativo ou que não é número.
var ErrTetoInvalido = errors.New("teto da IA inválido: dólares de 0 em diante")

// DefinirTeto grava o teto próprio do escritório em dólares (0 = sem limite); vale do próximo turno (spec 023, cenário 4).
func DefinirTeto(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, dolares float64) error {
	if !config.TetoIAValido(dolares) {
		return ErrTetoInvalido
	}
	if err := db.New(pool).DefinirTeto(ctx, db.DefinirTetoParams{TenantID: tenant, TetoCentavos: dolares * 100}); err != nil {
		return fmt.Errorf("definir teto da IA: %w", err)
	}
	return nil
}

// VoltarTetoAoPadrao apaga o teto próprio: o escritório volta ao padrão da plataforma (IA_TETO_MENSAL_DOLARES).
func VoltarTetoAoPadrao(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) error {
	if _, err := db.New(pool).ApagarTeto(ctx, tenant); err != nil {
		return fmt.Errorf("voltar teto da IA ao padrão: %w", err)
	}
	return nil
}

// TetoDoMes é o teto que vale para o escritório em centavos de dólar (o próprio ou o padrão; 0 = sem limite) e se é o próprio.
func TetoDoMes(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, tetoPadraoDolares float64) (float64, bool, error) {
	c := novoConsumo(pool, tetoPadraoDolares)
	r, err := db.New(pool).LerUsoDoMes(ctx, db.LerUsoDoMesParams{TenantID: tenant, Mes: c.mes()})
	if err != nil {
		return 0, false, fmt.Errorf("ler teto da IA: %w", err)
	}
	teto, err := c.tetoDe(r.TetoCentavos)
	return teto, r.TetoCentavos.Valid, err
}
