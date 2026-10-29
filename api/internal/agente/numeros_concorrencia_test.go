package agente

import (
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Cenário 7: dois pedidos de números ao mesmo tempo ficam com a lista de um deles, nunca com as duas juntas.
func TestNumerosConcorrentes(t *testing.T) {
	a := novoAmbiente(t)
	j := a.criar(t, "admin-a", "Trabalhista")
	listas := [][]pgtype.UUID{
		{numeroDe(t, a, a.tenantA), numeroDe(t, a, a.tenantA)},
		{numeroDe(t, a, a.tenantA)},
	}
	for range 10 {
		var wg sync.WaitGroup
		erros := make([]error, len(listas))
		for i, l := range listas {
			wg.Go(func() {
				_, erros[i] = a.m.DefinirNumeros(t.Context(), a.tenantA, j.ID.String(), Numeros{Numeros: l})
			})
		}
		wg.Wait()
		for _, err := range erros {
			if err != nil {
				t.Fatal(err)
			}
		}
		ag, err := a.m.Ler(t.Context(), a.tenantA, *j.ID)
		if err != nil {
			t.Fatal(err)
		}
		got := ag.Numeros.Numeros
		if !mesmaLista(got, listas[0]) && !mesmaLista(got, listas[1]) {
			t.Fatalf("números juntaram as duas listas: %v", got)
		}
	}
}

func mesmaLista(a, b []pgtype.UUID) bool {
	ord := func(x, y pgtype.UUID) int { return slices.Compare(x.Bytes[:], y.Bytes[:]) }
	a, b = slices.SortedFunc(slices.Values(a), ord), slices.SortedFunc(slices.Values(b), ord)
	return slices.Equal(a, b)
}
