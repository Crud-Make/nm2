package main

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// abrirPastas cria a pasta dos clientes de que os pedidos de antes falam; fechar as apaga, porque pasta a mais mudaria a conta dos
// casos da carteira (spec 116, itens 6 a 8).
func abrirPastas(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, antes []pedidoDeAntes) (pastas map[string]pgtype.UUID, fechar func()) {
	t.Helper()
	pastas = map[string]pgtype.UUID{}
	for _, a := range antes {
		if a.Cliente != "" && !pastas[a.Cliente].Valid {
			pastas[a.Cliente] = novaPasta(t, pool, tenant, a.Cliente, pgtype.UUID{})
		}
	}
	return pastas, func() {
		for _, id := range pastas {
			gravarTeste(t, pool, `DELETE FROM clientes WHERE tenant_id = $1 AND id = $2`, tenant, id)
		}
	}
}
