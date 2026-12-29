package main

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// O Caco recebe até 20 pastas e a marca de que há mais; a arquivada só vem quando não há ativa, e sem o id.
func TestPortaControladoria_BuscarPasta(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := escritorioDoClickUp(t, pool)
	if _, err := pool.Exec(t.Context(), `INSERT INTO clientes (tenant_id, nome, arquivado_em)
		SELECT $1::uuid, 'Maria ' || n, CASE WHEN n = 1 THEN now() END FROM generate_series(1, 22) n
		UNION ALL SELECT $1::uuid, 'Rosália Prado', now()`, tenant); err != nil {
		t.Fatal(err)
	}
	p := portaControladoria{pool: pool}
	if a, err := p.BuscarPasta(t.Context(), tenant, "maria"); err != nil || len(a.Pastas) != 20 || !a.TemMais || len(a.Arquivadas) != 0 {
		t.Errorf("21 ativas = %d, temMais = %v, arquivadas = %v (%v)", len(a.Pastas), a.TemMais, a.Arquivadas, err)
	}
	a, err := p.BuscarPasta(t.Context(), tenant, "rosalia")
	if err != nil || len(a.Pastas) != 0 || a.TemMais || len(a.Arquivadas) != 1 || a.Arquivadas[0].Nome != "Rosália Prado" || a.Arquivadas[0].ID.Valid {
		t.Errorf("só arquivada = %+v (%v)", a, err)
	}
}
