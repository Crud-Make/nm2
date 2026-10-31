package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Cenários 6, 12 e 17: a tarefa do agente vem com origem e motivo, e a mesma (origem, chave) nunca duplica.
func TestCriarPeloAgente(t *testing.T) {
	m := novaMesa(t)
	ctx, tenant := t.Context(), m.tenant["a"]
	p := Pedido{Origem: OrigemAgenteTarefas, ChaveOrigem: "audiencia:123", Motivo: "Audiência de conciliação em 10/11",
		Descricao: "Falar com o cliente sobre proposta de acordo", Prioridade: "alta", Vinculos: Vinculos{ClienteID: m.pcli["a"]}}
	criarNa := func(p Pedido) (pgtype.UUID, bool, error) {
		var id pgtype.UUID
		var criada bool
		err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
			var err error
			id, criada, err = CriarPeloAgente(ctx, tx, tenant, p)
			return err
		})
		return id, criada, err
	}
	id, criada, err := criarNa(p)
	if err != nil || !criada {
		t.Fatalf("primeira = %v %v", criada, err)
	}
	de, criadaDeNovo, err := criarNa(p)
	if err != nil || criadaDeNovo || de != id {
		t.Fatalf("repetir = %v %v %v, quero a mesma sem criar", de, criadaDeNovo, err)
	}
	if n := m.eventos(t, "a", string(EventoCriada)); n != 1 {
		t.Errorf("tarefa.criada.v1 = %d, quero 1", n)
	}
	tf, err := Ver(ctx, m.pool, tenant, id)
	if err != nil || tf.Origem != OrigemAgenteTarefas || tf.Motivo != p.Motivo || tf.Prioridade != "alta" {
		t.Fatalf("tarefa = %+v %v", tf, err)
	}
	var origem string
	if err := m.pool.QueryRow(ctx, `SELECT dados->>'origem' FROM eventos WHERE tenant_id = $1 AND nome = $2`, tenant, string(EventoCriada)).Scan(&origem); err != nil || origem != OrigemAgenteTarefas {
		t.Errorf("origem no evento = %q %v", origem, err)
	}
	invalidos := []Pedido{{Origem: OrigemPessoa, ChaveOrigem: "x", Motivo: "m", Descricao: "d"},
		{Origem: OrigemAgenteProcessos, Motivo: "m", Descricao: "d"}, {Origem: OrigemAgenteProcessos, ChaveOrigem: "x", Descricao: "d"},
		{Origem: OrigemAgenteProcessos, ChaveOrigem: "x", Motivo: "m", Descricao: "d", Prioridade: "maxima"}}
	for _, inv := range invalidos {
		if _, _, err := criarNa(inv); !errors.Is(err, ErrPedidoInvalido) {
			t.Errorf("%+v = %v, quero ErrPedidoInvalido", inv, err)
		}
	}
}
