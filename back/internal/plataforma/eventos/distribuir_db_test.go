package eventos

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Cenário 9: sem assinante, o evento é marcado distribuído e nada falha.
func TestDistribuirSemAssinanteMarca(t *testing.T) {
	a := novoAmbiente(t)
	nome := Nome("teste_sem.assinante.v1")
	if err := a.publicar(t.Context(), t, a.tenantA, Evento{Nome: nome, Chave: "k"}); err != nil {
		t.Fatal(err)
	}
	ev := a.eventoID(t, a.tenantA, nome)
	if err := a.distribuir(t, a.tenantA, ev, false); err != nil {
		t.Fatal(err)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE id = $1 AND distribuido_em IS NOT NULL`, ev); n != 1 {
		t.Fatal("evento sem assinante não ficou distribuído")
	}
}

// Cenários 3 e 11: um job por assinante em job; distribuir de novo (retry) não duplica.
func TestDistribuirUmJobPorAssinante(t *testing.T) {
	a := novoAmbiente(t)
	nome := Declarar("teste_dois.assinantes.v1")
	nada := func(context.Context, Recebido) error { return nil }
	Assinar(nome, "um", nada)
	Assinar(nome, "outro", nada)
	if err := a.publicar(t.Context(), t, a.tenantA, Evento{Nome: nome, Chave: "k"}); err != nil {
		t.Fatal(err)
	}
	ev := a.eventoID(t, a.tenantA, nome)
	for range 2 {
		if err := a.distribuir(t, a.tenantA, ev, false); err != nil {
			t.Fatal(err)
		}
	}
	n := a.contar(t, `SELECT count(*) FROM river_job WHERE kind = 'eventos.entregar' AND args->>'eventoId' = $1`, ev.String())
	if n != 2 {
		t.Fatalf("entregas = %d; quero 2", n)
	}
}

// Cenários 4 e 10: falha de um assinante não afeta o outro; a marca de regra atravessa o job.
func TestEntregarIsolaFalhaELevaMarcaDeRegra(t *testing.T) {
	a := novoAmbiente(t)
	nome := Declarar("teste_falha.assinante.v1")
	quebrado := errors.New("fora do ar")
	var porRegra bool
	Assinar(nome, "quebrado", func(context.Context, Recebido) error { return quebrado })
	Assinar(nome, "sadio", func(ctx context.Context, _ Recebido) error { porRegra = CausadoPorRegra(ctx); return nil })
	if err := a.publicar(PorRegra(t.Context()), t, a.tenantA, Evento{Nome: nome, Chave: "k"}); err != nil {
		t.Fatal(err)
	}
	ev := a.eventoID(t, a.tenantA, nome)
	if err := a.entregar(t, a.tenantA, ev, "quebrado", true); !errors.Is(err, quebrado) {
		t.Fatalf("quebrado: %v", err)
	}
	if err := a.entregar(t, a.tenantA, ev, "sadio", true); err != nil || !porRegra {
		t.Fatalf("sadio: err %v, porRegra %v", err, porRegra)
	}
	marca := a.contar(t, `SELECT count(*) FROM river_job WHERE kind = 'eventos.distribuir' AND args->>'eventoId' = $1 AND (args->>'porRegra')::bool`, ev.String())
	if marca != 1 {
		t.Fatal("job de distribuição sem a marca de regra")
	}
}

// Isolamento: o job com o tenant B não lê nem marca o evento do A.
func TestDistribuirNaoCruzaTenant(t *testing.T) {
	a := novoAmbiente(t)
	nome := Nome("teste_tenant.isolado.v1")
	if err := a.publicar(t.Context(), t, a.tenantA, Evento{Nome: nome, Chave: "k"}); err != nil {
		t.Fatal(err)
	}
	ev := a.eventoID(t, a.tenantA, nome)
	if err := a.distribuir(t, a.tenantB, ev, false); err == nil {
		t.Fatal("B distribuiu evento do A")
	}
	if err := a.entregar(t, a.tenantB, ev, "qualquer", false); err == nil {
		t.Fatal("B entregou evento do A")
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE id = $1 AND distribuido_em IS NULL`, ev); n != 1 {
		t.Fatal("B marcou o evento do A")
	}
}

// Cenário 6: só o distribuído com mais de 30 dias sai.
func TestLimparApagaSoDistribuidoAntigo(t *testing.T) {
	a := novoAmbiente(t)
	for _, c := range []string{"velho", "velho_pendente", "novo"} {
		if err := a.publicar(t.Context(), t, a.tenantA, Evento{Nome: "teste_limpar.feito.v1", Chave: c}); err != nil {
			t.Fatal(err)
		}
	}
	velho := time.Now().Add(-Retencao - time.Hour)
	_, err := a.pool.Exec(t.Context(), `UPDATE eventos SET criado_em = CASE WHEN chave LIKE 'velho%' THEN $2 ELSE criado_em END,
		distribuido_em = CASE WHEN chave = 'velho_pendente' THEN NULL ELSE now() END WHERE tenant_id = $1`, a.tenantA, velho)
	if err != nil {
		t.Fatal(err)
	}
	if err := NewLimpador(a.pool).Work(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND chave <> 'velho'`, a.tenantA); n != 2 {
		t.Fatalf("restaram %d dos que ficam; quero 2", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND chave = 'velho'`, a.tenantA); n != 0 {
		t.Fatal("o distribuído antigo ficou")
	}
}
