package eventos

import (
	"context"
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
	n := a.contar(t, `SELECT count(*) FROM river_job WHERE kind = $1 AND args->>'eventoId' IN (SELECT id::text FROM eventos WHERE nome = $2 AND tenant_id IN ($3, $4))`,
		DistribuirArgs{}.Kind(), nome, a.tenantA, a.tenantB)
	if n != 150 {
		t.Errorf("jobs de distribuição = %d, quero 150 (repetir não enfileira)", n)
	}
	invalido := []Lancamento{{TenantID: a.tenantA, Evento: Evento{Nome: nome, Chave: "x", Dados: Dados{"nome": "Maria"}}}}
	if err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error { return PublicarLote(t.Context(), tx, invalido) }); err == nil {
		t.Error("lote com dado pessoal passou")
	}
}

// O assinante na transação recebe o Extra do evento do lote, como no Publicar (055-C: a opção removida avisa em lote).
func TestPublicarLote_AssinanteRecebeExtra(t *testing.T) {
	a := novoAmbiente(t)
	nome := Declarar("teste_lote_natx.publicado.v1")
	extras := map[string]any{}
	AssinarNaTransacao(nome, "espiao", func(_ context.Context, _ pgx.Tx, r Recebido) error {
		extras[r.Chave] = r.Extra
		return nil
	})
	ls := []Lancamento{
		{TenantID: a.tenantA, Evento: Evento{Nome: nome, Chave: "1", Dados: Dados{"canal": "instagram"}, Extra: []string{"campo:1"}}},
		{TenantID: a.tenantB, Evento: Evento{Nome: nome, Chave: "2", Dados: Dados{"canal": "instagram"}, Extra: []string{"campo:2"}}},
	}
	if err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error { return PublicarLote(t.Context(), tx, ls) }); err != nil {
		t.Fatal(err)
	}
	for chave, quero := range map[string]string{"1": "campo:1", "2": "campo:2"} {
		if e, ok := extras[chave].([]string); !ok || len(e) != 1 || e[0] != quero {
			t.Errorf("Extra do evento %s = %v, quero [%s]", chave, extras[chave], quero)
		}
	}
}
