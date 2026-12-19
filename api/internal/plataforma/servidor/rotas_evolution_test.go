package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/evolution"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// WhatsApp por QR code pela Evolution (spec 068, decisão 020).
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		pool := b.pool
		if pool == nil { // o webhook público consulta o segredo no banco: sem banco, um pool que nunca conecta (500, sem panic)
			var err error
			if pool, err = pgxpool.New(t.Context(), "postgres://gate.invalid/nm"); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(pool.Close)
		}
		return evolution.New(pool, nil, "", "", "").Rotas(b.usuarios.Validador(), nil)
	})
}
