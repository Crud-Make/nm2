package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-B, itens 13 e 14, contra o Postgres: ciclo = 422, histórico nas duas pontas, desligar nos dois sentidos,
// relação sem duplicar, tenant e o privado nas listas da ficha.

func campoDoDetalhe(err error) string {
	if e, ok := errors.AsType[*ErrRegraClickNM](err); ok && e.Status == 422 {
		return e.Detalhe
	}
	return ""
}

func linhasDeHistorico(t *testing.T, pool *pgxpool.Pool, tenant, tarefa pgtype.UUID, campo string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1 AND tarefa_id = $2 AND campo = $3`,
		tenant, tarefa, campo).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDependenciaCicloEHistorico(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a, b, x := naEntrada(t, pool, c, db.CriarTarefaParams{}), naEntrada(t, pool, c, db.CriarTarefaParams{}), naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := LigarDependencia(ctx, pool, c.quem(), a, Dependencia{Espera: a, EsperaPor: b, Campo: "esperaPorId"}); err != nil {
		t.Fatal(err)
	}
	// b bloqueia x é "x espera por b"; repetir não duplica
	for range 2 {
		if _, err := LigarDependencia(ctx, pool, c.quem(), b, Dependencia{Espera: x, EsperaPor: b, Campo: "bloqueiaId"}); err != nil {
			t.Fatal(err)
		}
	}
	_, err := LigarDependencia(ctx, pool, c.quem(), b, Dependencia{Espera: b, EsperaPor: a, Campo: "esperaPorId"})
	if campoDoDetalhe(err) != "esperaPorId" {
		t.Fatalf("b esperar por a fecha o ciclo: %v, quer 422 esperaPorId", err)
	}
	_, err = LigarDependencia(ctx, pool, c.quem(), x, Dependencia{Espera: b, EsperaPor: x, Campo: "esperaPorId"})
	if campoDoDetalhe(err) != "esperaPorId" {
		t.Fatalf("ciclo de dois também é 422: %v", err)
	}
	if linhasDeHistorico(t, pool, c.tenant, a, campoEsperaPor) != 1 || linhasDeHistorico(t, pool, c.tenant, b, campoBloqueia) != 2 {
		t.Fatal("cada ponta ganha a linha dela, uma por ligação nova")
	}
	espera, bloqueia, err := dependenciasDaTarefa(ctx, pool, c.quem(), b)
	if err != nil || len(espera) != 0 || len(bloqueia) != 2 {
		t.Fatalf("b bloqueia a e x: %+v %+v %v", espera, bloqueia, err)
	}
	if err := DesligarDependencia(ctx, pool, c.quem(), b, a); err != nil {
		t.Fatal(err)
	}
	if _, bloqueia, _ := dependenciasDaTarefa(ctx, pool, c.quem(), b); len(bloqueia) != 1 {
		t.Fatalf("desligar pela outra ponta devia apagar: %+v", bloqueia)
	}
	if linhasDeHistorico(t, pool, c.tenant, a, campoEsperaPor) != 2 {
		t.Fatal("desligar grava o histórico")
	}
	outro := novoClickNM(t, pool)
	deB := naEntrada(t, pool, outro, db.CriarTarefaParams{})
	_, err = LigarDependencia(ctx, pool, c.quem(), a, Dependencia{Espera: a, EsperaPor: deB, Campo: "esperaPorId"})
	if campoDoDetalhe(err) != "esperaPorId" {
		t.Fatalf("a tarefa de outro tenant é 422 no campo: %v", err)
	}
}

func TestRelacaoEPrivadoNaFicha(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a, b := naEntrada(t, pool, c, db.CriarTarefaParams{}), naEntrada(t, pool, c, db.CriarTarefaParams{})
	for range 2 {
		if _, err := Relacionar(ctx, pool, c.quem(), b, a); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Relacionar(ctx, pool, c.quem(), a, a); campoDoDetalhe(err) != "tarefaId" {
		t.Fatalf("relacionar consigo mesma é 422: %v", err)
	}
	if linhasDeHistorico(t, pool, c.tenant, a, campoRelacionadas) != 1 || linhasDeHistorico(t, pool, c.tenant, b, campoRelacionadas) != 1 {
		t.Fatal("a relação grava uma linha em cada ponta, sem repetir")
	}
	_, lista, st := privado(t, pool, c)
	paraLista(t, pool, c, b, lista, uuidDe(t, st["A fazer"]))
	fora := atendenteNovo(t, pool, c.escritorio)
	if rs, err := relacionadasDaTarefa(ctx, pool, fora, a); err != nil || len(rs) != 0 {
		t.Fatalf("a ligada no espaço privado não aparece para quem não é membro: %+v %v", rs, err)
	}
	if rs, err := relacionadasDaTarefa(ctx, pool, c.quem(), a); err != nil || len(rs) != 1 {
		t.Fatalf("o admin vê a relacionada: %+v %v", rs, err)
	}
	if err := Desrelacionar(ctx, pool, c.quem(), a, b); err != nil {
		t.Fatal(err)
	}
	if rs, _ := relacionadasDaTarefa(ctx, pool, c.quem(), a); len(rs) != 0 {
		t.Fatalf("desfazer devia tirar: %+v", rs)
	}
}
