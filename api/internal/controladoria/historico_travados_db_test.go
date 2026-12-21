package controladoria

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Só o cliente travado do próprio escritório volta; o travado do B não aparece para o A.
func TestClientesTravadosSoDoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	travado, doB := criar(t, q, a, "Ana", ""), criar(t, q, b, "Caio", "")
	criar(t, q, a, "Bia", "")
	if _, err := pool.Exec(t.Context(), `UPDATE clientes SET processamento_autorizado = false WHERE id = ANY($1)`,
		[]any{travado.ID, doB.ID}); err != nil {
		t.Fatal(err)
	}
	ids, err := ClientesTravados(t.Context(), pool, a)
	if err != nil || len(ids) != 1 || ids[0] != travado.ID {
		t.Fatalf("travados do A = %v (%v)", ids, err)
	}
}
