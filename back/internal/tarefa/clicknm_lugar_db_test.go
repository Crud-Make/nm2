package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-A1, item 6, contra o Postgres: o lugar da tarefa, os eventos, a conclusão pela 045, o agente e o tenant.

func contarEventos(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome eventos.Nome) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2`, tenant, string(nome)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// esperarEventos confere quantos eventos de cada nome o tenant publicou.
func esperarEventos(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, esperado map[eventos.Nome]int) {
	t.Helper()
	for nome, n := range esperado {
		if got := contarEventos(t, pool, tenant, nome); got != n {
			t.Fatalf("%d %s, esperado %d", got, nome, n)
		}
	}
}

// listaPropria cria uma lista no espaço com os status dados como próprios e devolve nome → id.
func listaPropria(t *testing.T, pool *pgxpool.Pool, c clicknm, ordem string, status []EntradaStatus) (pgtype.UUID, map[string]string) {
	t.Helper()
	lista := novaLista(t, pool, c, pgtype.UUID{}, ordem)
	if _, err := AjustarStatus(t.Context(), pool, c.quem(), noLista, lista, proprios(status)); err != nil {
		t.Fatal(err)
	}
	return lista, statusPorNome(t, pool, c, noLista, lista)
}

func TestMudarLugarGravaPeloGrupoEPublicaUmaVez(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	st := statusPorNome(t, pool, c, noEspaco, c.espaco)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	_, outra := listaPropria(t, pool, c, "a1", []EntradaStatus{{Nome: "Aberta", Cor: "#aabbcc", Grupo: GrupoNaoIniciado},
		{Nome: "Ganha", Cor: "#112233", Grupo: GrupoFechado}})
	_, err := MudarLugar(ctx, pool, c.quem(), tarefa, uuidDe(t, outra["Ganha"]), pgtype.UUID{})
	regra(t, err, tituloStatusNaLista)
	for range 2 {
		n, err := MudarLugar(ctx, pool, c.quem(), tarefa, uuidDe(t, st["Concluído"]), pgtype.UUID{})
		if err != nil || n.StatusID != st["Concluído"] {
			t.Fatalf("mudar lugar: %+v %v", n, err)
		}
	}
	tf, err := Ver(ctx, pool, c.tenant, tarefa)
	if err != nil || tf.Status != "concluida" || tf.ConcluidaEm == nil || tf.ConcluidaPor == nil || tf.ConcluidaPor.ID != c.usuario.String() {
		t.Fatalf("o fechado devia concluir pela 045 com quem e quando: %+v %v", tf, err)
	}
	// o mesmo lugar de novo não publica: um status_mudou e uma conclusão só
	esperarEventos(t, pool, c.tenant, map[eventos.Nome]int{EventoStatusMudou: 1, EventoConcluida: 1, EventoMovida: 0})
	irma := novaLista(t, pool, c, pgtype.UUID{}, "a2")
	if _, err := MudarLugar(ctx, pool, c.quem(), tarefa, uuidDe(t, st["Concluído"]), irma); err != nil {
		t.Fatal(err)
	}
	if l := lugarDe(t, pool, c, tarefa); l.ListaID != irma {
		t.Fatalf("a tarefa devia ir para a lista irmã: %+v", l)
	}
	esperarEventos(t, pool, c.tenant, map[eventos.Nome]int{EventoStatusMudou: 1, EventoMovida: 1})
}

func TestConcluirPela045VaiParaOPrimeiroFechadoDaLista(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	lista, st := listaPropria(t, pool, c, "a1", []EntradaStatus{{Nome: "Aberta", Cor: "#aabbcc", Grupo: GrupoNaoIniciado},
		{Nome: "Ganha", Cor: "#112233", Grupo: GrupoFechado}, {Nome: "Perdida", Cor: "#445566", Grupo: GrupoFechado}})
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := MudarLugar(ctx, pool, c.quem(), tarefa, uuidDe(t, st["Aberta"]), lista); err != nil {
		t.Fatal(err)
	}
	if _, err := MudarStatus(ctx, pool, c.quem(), tarefa, "concluida"); err != nil {
		t.Fatal(err)
	}
	if l := lugarDe(t, pool, c, tarefa); l.ListaID != lista || l.StatusID.String() != st["Ganha"] {
		t.Fatalf("concluir pela 045 devia pôr no primeiro fechado (Ganha): %+v", l)
	}
	if _, err := MudarStatus(ctx, pool, c.quem(), tarefa, "pendente"); err != nil {
		t.Fatal(err)
	}
	if l := lugarDe(t, pool, c, tarefa); l.StatusID.String() != st["Aberta"] {
		t.Fatalf("reabrir pela 045 devia voltar ao primeiro não iniciado: %+v", l)
	}
}

func TestMudarLugarPeloAgenteSoNaTarefaDoAgente(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	st := statusPorNome(t, pool, c, noEspaco, c.espaco)
	andamento := uuidDe(t, st["Em andamento"])
	dePessoa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := MudarLugarPeloAgente(ctx, pool, c.tenant, dePessoa, andamento, pgtype.UUID{}); !errors.Is(err, ErrNaoDoAgente) {
		t.Fatalf("tarefa de pessoa devia ser ErrNaoDoAgente: %v", err)
	}
	if l := lugarDe(t, pool, c, dePessoa); l.StatusID == andamento {
		t.Fatal("a recusa não podia mexer na tarefa de pessoa")
	}
	doAgente := naEntrada(t, pool, c, db.CriarTarefaParams{Origem: OrigemAgenteTarefas,
		Motivo: pgtype.Text{String: "audiência marcada", Valid: true}, ChaveOrigem: pgtype.Text{String: "audiencia:55", Valid: true}})
	n, err := MudarLugarPeloAgente(ctx, pool, c.tenant, doAgente, andamento, pgtype.UUID{})
	if err != nil || n.StatusID != andamento.String() {
		t.Fatalf("o agente devia mudar a própria tarefa: %+v %v", n, err)
	}
	if tf, err := Ver(ctx, pool, c.tenant, doAgente); err != nil || tf.Status != "em_andamento" {
		t.Fatalf("o status da 045 devia seguir o grupo ativo: %+v %v", tf, err)
	}
}

func TestStatusELugarTenantANaoVeNemMexeEmB(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	stB := statusPorNome(t, pool, b, noEspaco, b.espaco)
	tarefaB := naEntrada(t, pool, b, db.CriarTarefaParams{})
	if _, err := VerStatus(ctx, pool, a.quem(), noLista, b.lista); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("A leu os status da lista de B: %v", err)
	}
	if _, err := VerStatus(ctx, pool, a.quem(), noEspaco, b.espaco); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("A leu os status do espaço de B: %v", err)
	}
	novos := []EntradaStatus{{Nome: "X", Cor: "#aabbcc", Grupo: GrupoNaoIniciado}, {Nome: "Y", Cor: "#112233", Grupo: GrupoFechado}}
	if _, err := AjustarStatus(ctx, pool, a.quem(), noEspaco, b.espaco, proprios(novos)); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("A ajustou os status de B: %v", err)
	}
	if _, err := MudarLugar(ctx, pool, a.quem(), tarefaB, uuidDe(t, stB["Concluído"]), pgtype.UUID{}); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("A mudou o lugar da tarefa de B: %v", err)
	}
	if _, err := MudarLugarPeloAgente(ctx, pool, a.tenant, tarefaB, uuidDe(t, stB["Concluído"]), pgtype.UUID{}); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("o agente de A mudou a tarefa de B: %v", err)
	}
	if _, err := SalvarModelo(ctx, pool, a.quem(), "Copiado", noEspaco, b.espaco, pgtype.UUID{}); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("A copiou os status de B para um template: %v", err)
	}
	stA := statusPorNome(t, pool, a, noEspaco, a.espaco)
	if _, err := MudarLugar(ctx, pool, b.quem(), tarefaB, uuidDe(t, stA["Concluído"]), pgtype.UUID{}); err == nil {
		t.Fatal("B pôs a própria tarefa num status de A")
	}
	if got := statusPorNome(t, pool, b, noEspaco, b.espaco); len(got) != 3 || got["Concluído"] != stB["Concluído"] {
		t.Fatalf("os status de B mudaram: %v", got)
	}
	if l := lugarDe(t, pool, b, tarefaB); l.ListaID != b.lista || l.StatusID.String() != stB["A fazer"] {
		t.Fatalf("a tarefa de B saiu do lugar: %+v", l)
	}
}
