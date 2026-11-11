package processos

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

type escritorio struct{ tenant, usuario, processo, movimentacao pgtype.UUID }

func scan(t *testing.T, pool *pgxpool.Pool, sql string, args []any, destinos ...any) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), sql, args...).Scan(destinos...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// novoEscritorio tem um processo cadastrado há 60 dias, sem movimentação além da de 01/03/2027.
func novoEscritorio(t *testing.T, pool *pgxpool.Pool, comMovimentacao bool) escritorio {
	t.Helper()
	var e escritorio
	scan(t, pool, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`, nil, &e.tenant)
	scan(t, pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Dra. Ana', 'atendente', 'x') RETURNING id`, []any{e.tenant}, &e.usuario)
	scan(t, pool, `INSERT INTO processos (tenant_id, numero_cnj, criado_em)
		VALUES ($1, '0000001' || lpad((random() * 1e13)::bigint::text, 13, '0'), now() - interval '60 days') RETURNING id`,
		[]any{e.tenant}, &e.processo)
	if comMovimentacao {
		scan(t, pool, `INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por)
			VALUES ($1, $2, 'manual', now(), '2027-03-01', 'Intimação', $3) RETURNING id`, []any{e.tenant, e.processo, e.usuario}, &e.movimentacao)
	}
	return e
}

func recebido(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome eventos.Nome) eventos.Recebido {
	t.Helper()
	r := eventos.Recebido{TenantID: tenant, Nome: nome}
	scan(t, pool, `SELECT id, chave, dados FROM eventos WHERE tenant_id = $1 AND nome = $2 ORDER BY criado_em DESC, id DESC LIMIT 1`,
		[]any{tenant, string(nome)}, &r.ID, &r.Chave, &r.Dados)
	return r
}

func contar(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) int {
	t.Helper()
	var n int
	scan(t, pool, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`, []any{tenant}, &n)
	return n
}

// Teste que prova (spec 045): processo.parado.v1 → 1 tarefa; o retry e um novo aviso com a tarefa aberta não
// duplicam; outro escritório com o mesmo processo não cria nada.
func TestProcessoParado(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, false), novoEscritorio(t, pool, false)
	if err := processo.Avisar(t.Context(), pool, time.Now()); err != nil {
		t.Fatal(err)
	}
	r := recebido(t, pool, a.tenant, processo.EventoProcessoParado)
	novo := r
	scan(t, pool, `SELECT uuidv7()`, nil, &novo.ID)
	ag := New(pool)
	for _, ev := range []eventos.Recebido{r, r, novo} {
		if err := ag.ProcessoParado(t.Context(), ev); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	var desc, origem string
	scan(t, pool, `SELECT count(*), max(descricao), max(origem) FROM tarefas WHERE tenant_id = $1 AND processo_id = $2`,
		[]any{a.tenant, a.processo}, &n, &desc, &origem)
	if n != 1 || origem != "agente_processos" || len(desc) < 30 || desc[:31] != "Verificar andamento do processo" {
		t.Fatalf("tarefas = %d %q %s, quero 1 Verificar andamento do agente de Processos", n, desc, origem)
	}
	outro := r
	outro.TenantID = b.tenant
	if err := ag.ProcessoParado(t.Context(), outro); err != nil || contar(t, pool, b.tenant) != 0 {
		t.Fatalf("parado de outro escritório criou tarefa: %v", err)
	}
}

// Item 14: com a tarefa do prazo já criada por outro agente, o prazo vencendo não duplica e sobe a prioridade;
// em andamento fica como está.
func TestPrazoVencendo(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, true), novoEscritorio(t, pool, true)
	pz, err := processo.DefinirPrazo(t.Context(), pool, a.tenant, a.movimentacao, 5, false, a.usuario) // vence 08/03/2027
	if err != nil {
		t.Fatal(err)
	}
	dados, err := processo.PrazoParaTarefa(t.Context(), pool, a.tenant, pz.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		_, _, err := tarefa.CriarPeloAgente(t.Context(), tx, a.tenant, tarefa.PedidoDoPrazo(dados, tarefa.OrigemAgenteTarefas, "Prazo lançado", "media"))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sp, _ := time.LoadLocation("America/Sao_Paulo")
	if err := processo.Avisar(t.Context(), pool, time.Date(2027, 3, 3, 12, 0, 0, 0, sp)); err != nil {
		t.Fatal(err)
	}
	r := recebido(t, pool, a.tenant, processo.EventoPrazoVencendo)
	ag := New(pool)
	if err := ag.PrazoVencendo(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	prioridade := func() string {
		var n int
		var p string
		scan(t, pool, `SELECT count(*), max(prioridade) FROM tarefas WHERE tenant_id = $1`, []any{a.tenant}, &n, &p)
		if n != 1 {
			t.Fatalf("tarefas = %d, quero 1 (a chave é do prazo, de qualquer agente)", n)
		}
		return p
	}
	if p := prioridade(); p != "alta" || r.Dados["tipo"] != "antes" {
		t.Fatalf("prioridade = %s (%s), quero alta 3 dias úteis antes", p, r.Dados["tipo"])
	}
	if _, err := pool.Exec(t.Context(), `UPDATE tarefas SET status = 'em_andamento' WHERE tenant_id = $1`, a.tenant); err != nil {
		t.Fatal(err)
	}
	noDia := r
	noDia.Dados = eventos.Dados{"prazoId": r.Dados["prazoId"], "processoId": r.Dados["processoId"], "tipo": "no_dia"}
	if err := ag.PrazoVencendo(t.Context(), noDia); err != nil || prioridade() != "alta" {
		t.Fatalf("em andamento mudou de prioridade: %v", err)
	}
	outro := r
	outro.TenantID = b.tenant
	if err := ag.PrazoVencendo(t.Context(), outro); err != nil || contar(t, pool, b.tenant) != 0 {
		t.Fatalf("prazo de outro escritório criou tarefa: %v", err)
	}
}

// Item 14, sem tarefa: o prazo vencendo cria a do prazo (urgente no dia).
func TestPrazoVencendoSemTarefaCria(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool, true)
	pz, err := processo.DefinirPrazo(t.Context(), pool, a.tenant, a.movimentacao, 5, false, a.usuario)
	if err != nil {
		t.Fatal(err)
	}
	r := eventos.Recebido{TenantID: a.tenant, Nome: processo.EventoPrazoVencendo,
		Dados: eventos.Dados{"prazoId": pz.ID.String(), "tipo": "no_dia"}}
	scan(t, pool, `SELECT uuidv7()`, nil, &r.ID)
	if err := New(pool).PrazoVencendo(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	var n int
	var p, origem string
	scan(t, pool, `SELECT count(*), max(prioridade), max(origem) FROM tarefas WHERE tenant_id = $1`, []any{a.tenant}, &n, &p, &origem)
	if n != 1 || p != "urgente" || origem != "agente_processos" {
		t.Fatalf("tarefas = %d %s %s, quero 1 urgente do agente de Processos", n, p, origem)
	}
}
