package eventos

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
)

// Spec 043-B: o lote grava um evento por fato, em cada tenant, um job de distribuição por evento novo, e repetir
// o lote não grava nem enfileira de novo.
func TestPublicarLote_MuitosEventosEmDoisTenants(t *testing.T) {
	a := novoAmbiente(t)
	nome := Declarar("teste.lote_publicado.v1")
	var ls []Lancamento
	for i := range 150 {
		tenant := a.tenantA
		if i%3 == 0 {
			tenant = a.tenantB
		}
		ls = append(ls, Lancamento{TenantID: tenant, Evento: Evento{Nome: nome, Chave: fmt.Sprint(i), Dados: Dados{"avisoId": id(t, a.pool)}}})
	}
	for range 2 {
		if err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error { return PublicarLote(t.Context(), tx, ls) }); err != nil {
			t.Fatal(err)
		}
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2`, a.tenantA, nome); n != 100 {
		t.Errorf("eventos do A = %d, quero 100", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2`, a.tenantB, nome); n != 50 {
		t.Errorf("eventos do B = %d, quero 50", n)
	}
	n := a.contar(t, `SELECT count(*) FROM river_job WHERE kind = $1 AND args->>'eventoId' IN (SELECT id::text FROM eventos WHERE nome = $2)`,
		DistribuirArgs{}.Kind(), nome)
	if n != 150 {
		t.Errorf("jobs de distribuição = %d, quero 150 (repetir não enfileira)", n)
	}
	invalido := []Lancamento{{TenantID: a.tenantA, Evento: Evento{Nome: nome, Chave: "x", Dados: Dados{"nome": "Maria"}}}}
	if err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error { return PublicarLote(t.Context(), tx, invalido) }); err == nil {
		t.Error("lote com dado pessoal passou")
	}
}
