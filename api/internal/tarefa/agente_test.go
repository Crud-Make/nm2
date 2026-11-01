package tarefa

import (
	"errors"
	"strings"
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

// Para a 045-B: a chave vale por tenant e é do fato, de qualquer agente (o prazo chega pelo prazo criado, pelo
// vencendo e pela R2); vínculo de outro tenant e descrição fora do limite não gravam;
// o rollback de quem chamou não deixa tarefa nem evento.
func TestCriarPeloAgente_Bordas(t *testing.T) {
	m := novaMesa(t)
	ctx := t.Context()
	base := Pedido{Origem: OrigemAgenteTarefas, ChaveOrigem: "prazo:1", Motivo: "Prazo da movimentação", Descricao: "Cumprir o prazo"}
	criarEm := func(tenant pgtype.UUID, p Pedido, commit bool) (pgtype.UUID, error) {
		var id pgtype.UUID
		err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
			var err error
			if id, _, err = CriarPeloAgente(ctx, tx, tenant, p); err == nil && !commit {
				return errRollback
			}
			return err
		})
		return id, err
	}
	idA, errA := criarEm(m.tenant["a"], base, true)
	idB, errB := criarEm(m.tenant["b"], base, true)
	outra := base
	outra.Origem = OrigemAgenteProcessos
	idOutra, errOutra := criarEm(m.tenant["a"], outra, true)
	if errA != nil || errB != nil || errOutra != nil || idA == idB || idA != idOutra {
		t.Fatalf("A %v %v, B %v %v, outra origem %v %v: quero uma por tenant, a mesma para o outro agente", idA, errA, idB, errB, idOutra, errOutra)
	}
	vinculoDoB := base
	vinculoDoB.ChaveOrigem, vinculoDoB.ClienteID = "prazo:2", m.pcli["b"]
	if _, err := criarEm(m.tenant["a"], vinculoDoB, true); !errors.As(err, new(*ErrVinculo)) {
		t.Errorf("cliente do B = %v, quero ErrVinculo", err)
	}
	for _, d := range []string{"  ", strings.Repeat("a", 501), "com\x00nul"} {
		p := base
		p.ChaveOrigem, p.Descricao = "prazo:3", d
		if _, err := criarEm(m.tenant["a"], p, true); !errors.Is(err, ErrPedidoInvalido) {
			t.Errorf("descrição %.10q = %v, quero ErrPedidoInvalido", d, err)
		}
	}
	desfeito := base
	desfeito.ChaveOrigem = "prazo:4"
	if _, err := criarEm(m.tenant["a"], desfeito, false); !errors.Is(err, errRollback) {
		t.Fatalf("rollback = %v", err)
	}
	var tarefas int
	if err := m.pool.QueryRow(ctx, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`, m.tenant["a"]).Scan(&tarefas); err != nil || tarefas != 1 {
		t.Errorf("tarefas do A = %d %v, quero 1 (sem a do outro agente, a do vínculo, das inválidas e a desfeita)", tarefas, err)
	}
	if n := m.eventos(t, "a", string(EventoCriada)); n != 1 {
		t.Errorf("tarefa.criada.v1 do A = %d, quero 1", n)
	}
}

var errRollback = errors.New("quem chamou desistiu")
