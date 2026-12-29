package controladoria

import (
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Só a lista: o VincularImportadosDeTodas inteiro mexeria nas pastas dos testes de outros pacotes, no mesmo banco.
func TestListarPastasAtivas(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a := novoTenant(t, pool)
	ativa, arquivada := criar(t, q, a, "Pasta Ativa", ""), criar(t, q, a, "Pasta Arquivada", "")
	if _, err := pool.Exec(t.Context(), `UPDATE clientes SET arquivado_em = now() WHERE tenant_id = $1 AND id = $2`, a, arquivada.ID); err != nil {
		t.Fatal(err)
	}
	l, err := q.ListarPastasAtivas(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(l, db.ListarPastasAtivasRow{TenantID: a, ID: ativa.ID}) || slices.Contains(l, db.ListarPastasAtivasRow{TenantID: a, ID: arquivada.ID}) {
		t.Error("a lista deve ter a ativa e não a arquivada")
	}
}
