package processo

import (
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Situação 4 da spec 093: um processo conta uma vez, com o motivo mais grave, e o tenant B não entra no A.
func TestProcessosParaRevisao(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	agora := time.Date(2026, 6, 15, 15, 0, 0, 0, time.UTC)
	gravarMovimento(t, pool, a, "00000000000009300001", agora, "m1")
	gravarMovimento(t, pool, a, "00000000000009300001", agora, "m2")
	marcarPrazo(t, pool, a, "m1", "2026-06-17")
	gravarMovimento(t, pool, b, "00000000000009300002", agora, "m3")

	n, lista, err := ProcessosParaRevisao(t.Context(), pool, a, agora)
	if err != nil || n != 1 || len(lista) != 1 || lista[0].Motivo != motivosRevisao[1] {
		t.Fatalf("tenant A: %d %+v %v", n, lista, err)
	}
	n, lista, err = ProcessosParaRevisao(t.Context(), pool, b, agora)
	if err != nil || n != 1 || lista[0].Numero != "00000000000009300002" || lista[0].Motivo != motivosRevisao[2] {
		t.Fatalf("tenant B: %d %+v %v", n, lista, err)
	}
}
