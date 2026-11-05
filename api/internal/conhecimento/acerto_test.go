package conhecimento

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 052, cenários 2 e 4: conta as consultas do período e as boas pelo Limiar; sem consulta, total 0; B fora.
func TestAcertoDasConsultas(t *testing.T) {
	b := novaBase(t)
	for _, c := range []struct {
		nota  any
		haDia int
	}{{0.9, 0}, {Limiar, 1}, {0.39, 2}, {nil, 3}, {0.95, 40}} {
		if _, err := b.pool.Exec(t.Context(), `INSERT INTO consultas_conhecimento (tenant_id, acertos, melhor_nota, limiar, criada_em)
			VALUES ($1, 0, $2, $3, now() - make_interval(days => $4))`, b.a.TenantID, c.nota, Limiar, c.haDia); err != nil {
			t.Fatal(err)
		}
	}
	acerto := AcertoDasConsultas(b.pool)
	desde := time.Now().AddDate(0, 0, -30)
	total, boas, err := acerto(t.Context(), b.a.TenantID, pgtype.UUID{}, desde)
	if err != nil || total != 4 || boas != 2 {
		t.Errorf("A = %d de %d (%v); quero 2 de 4", boas, total, err)
	}
	if total, _, err := acerto(t.Context(), b.b.TenantID, pgtype.UUID{}, desde); err != nil || total != 0 {
		t.Errorf("B = %d consultas (%v); quero 0", total, err)
	}
}
