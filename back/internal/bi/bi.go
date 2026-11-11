// Package bi é o Business Intelligence do NM ONE (spec 039): os números da semana são queries com tenant, lidas dos
// módulos donos; a IA só escreve a leitura por cima deles, sob clique.
package bi

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Teto é o gasto de IA do mês do escritório (spec 023), que mora no módulo agente.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// Modulo junta o banco, o provedor da leitura (decisão 010) e o teto.
type Modulo struct {
	pool   *pgxpool.Pool
	modelo ia.Modelo
	teto   Teto
	agora  func() time.Time
}

// New monta o módulo; o modelo usa a chave da Central de chaves (spec 025).
func New(pool *pgxpool.Pool, modelo ia.Modelo, teto Teto) *Modulo {
	return &Modulo{pool: pool, modelo: modelo, teto: teto, agora: time.Now}
}
