package tarefa

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-B, item 22, contra o Postgres: cada item na sua transação, resultado por item, tenant e privado =
// nao_encontrada, valor fora da regra = invalido.

func TestLotePorItem(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c, b := novoClickNM(t, pool), novoClickNM(t, pool)
	d := equipeDoPool(pool)
	um, dois := naEntrada(t, pool, c, db.CriarTarefaParams{}), naEntrada(t, pool, c, db.CriarTarefaParams{})
	deB := naEntrada(t, pool, b, db.CriarTarefaParams{})
	_, lista, st := privado(t, pool, c)
	sigilo := naEntrada(t, pool, c, db.CriarTarefaParams{})
	paraLista(t, pool, c, sigilo, lista, uuidDe(t, st["A fazer"]))
	quem := atendenteNovo(t, pool, c.escritorio)
	itens, err := Lote(ctx, pool, d, quem, PedidoLote{IDs: []pgtype.UUID{um, deB, sigilo, dois}, Acao: "prioridade", Prioridade: "urgente"})
	if err != nil {
		t.Fatal(err)
	}
	quer := []ItemLote{{ID: um.String(), Ok: true}, {ID: deB.String(), Erro: loteNaoEncontrada},
		{ID: sigilo.String(), Erro: loteNaoEncontrada}, {ID: dois.String(), Ok: true}}
	for i, it := range itens {
		if it != quer[i] {
			t.Fatalf("item %d = %+v, quer %+v", i, it, quer[i])
		}
	}
	if t1, _ := Ver(ctx, pool, c.tenant, dois); t1.Prioridade != "urgente" {
		t.Fatalf("a segunda devia mudar mesmo depois das que falharam: %s", t1.Prioridade)
	}
	fora := pgtype.UUID{Bytes: [16]byte{7}, Valid: true}
	itens, err = Lote(ctx, pool, d, quem, PedidoLote{IDs: []pgtype.UUID{um}, Acao: "responsaveis", ResponsavelIDs: []pgtype.UUID{fora}})
	if err != nil || itens[0].Erro != loteInvalido {
		t.Fatalf("responsável fora da equipe = %+v %v, quer invalido", itens, err)
	}
	itens, err = Lote(ctx, pool, d, quem, PedidoLote{IDs: []pgtype.UUID{um}, Acao: "apagar"})
	if err != nil || !itens[0].Ok {
		t.Fatalf("apagar = %+v %v", itens, err)
	}
	if _, err := Ver(ctx, pool, c.tenant, um); err == nil {
		t.Fatal("a tarefa apagada no lote continua lá")
	}
}
