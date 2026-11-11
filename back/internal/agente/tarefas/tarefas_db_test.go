package tarefas

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

type escritorio struct{ tenant, usuario, cliente, processo, movimentacao pgtype.UUID }

func scan(t *testing.T, pool *pgxpool.Pool, sql string, destino any, args ...any) {
	t.Helper()
	destinos := []any{destino}
	if varios, ok := destino.(*[]any); ok {
		destinos = *varios
	}
	if err := pool.QueryRow(t.Context(), sql, args...).Scan(destinos...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	var e escritorio
	scan(t, pool, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`, &e.tenant)
	scan(t, pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Dra. Ana', 'atendente', 'x') RETURNING id`, &e.usuario, e.tenant)
	scan(t, pool, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Maria Souza') RETURNING id`, &e.cliente, e.tenant)
	scan(t, pool, `INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, '0000001' || lpad((random() * 1e13)::bigint::text, 13, '0'))
		RETURNING id`, &e.processo, e.tenant)
	scan(t, pool, `INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por)
		VALUES ($1, $2, 'manual', now(), '2027-03-01', 'Intimação', $3) RETURNING id`, &e.movimentacao, e.tenant, e.processo, e.usuario)
	return e
}

// recebido lê do barramento o evento publicado, como o Entregador o daria ao assinante.
func recebido(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome eventos.Nome) eventos.Recebido {
	t.Helper()
	r := eventos.Recebido{TenantID: tenant, Nome: nome, Dados: eventos.Dados{}}
	scan(t, pool, `SELECT id, chave, dados FROM eventos WHERE tenant_id = $1 AND nome = $2 ORDER BY criado_em DESC LIMIT 1`,
		&[]any{&r.ID, &r.Chave, &r.Dados}, tenant, string(nome))
	return r
}

func contar(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) int {
	t.Helper()
	var n int
	scan(t, pool, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`, &n, tenant)
	return n
}

func cadastrar(t *testing.T, pool *pgxpool.Pool, e escritorio, tipo string, quando time.Time) {
	t.Helper()
	id := sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Atendente}
	_, err := audiencia.Criar(t.Context(), pool, id, audiencia.NovaAudiencia{ClienteID: e.cliente, ProcessoID: e.processo,
		AdvogadoID: e.usuario, Tipo: tipo, DataHora: quando})
	if err != nil {
		t.Fatal(err)
	}
}

// Teste que prova (spec 045): audiência de conciliação cadastrada → 1 tarefa com prazo certo; repetir → ainda 1.
// Outro escritório com o mesmo id não cria nada.
func TestAudienciaComAcordo(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ag := New(pool)
	cadastrar(t, pool, a, "conciliacao", time.Date(2027, 3, 11, 14, 0, 0, 0, tarefaFuso(t))) // quinta
	r := recebido(t, pool, a.tenant, audiencia.EventoCadastrada)
	for range 2 {
		if err := ag.AudienciaCadastrada(t.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
	if n := contar(t, pool, a.tenant); n != 1 {
		t.Fatalf("tarefas = %d, quero 1 mesmo com o evento repetido", n)
	}
	var prazo time.Time
	var desc, prioridade, origem string
	var resp pgtype.UUID
	scan(t, pool, `SELECT prazo, descricao, prioridade, origem, responsavel_id FROM tarefas WHERE tenant_id = $1`,
		&[]any{&prazo, &desc, &prioridade, &origem, &resp}, a.tenant)
	quero := time.Date(2027, 3, 4, 18, 0, 0, 0, tarefaFuso(t)) // 5 dias úteis antes: 10, 9, 8, 5, 4
	if !prazo.Equal(quero) || prioridade != "alta" || origem != "agente_tarefas" || resp != a.usuario ||
		desc != "Falar com o cliente sobre proposta de acordo — audiência de 11/03" {
		t.Fatalf("tarefa = %v %q %s %s %v, quero prazo %v, alta, do advogado", prazo, desc, prioridade, origem, resp, quero)
	}
	outro := r
	outro.TenantID = b.tenant
	if err := ag.AudienciaCadastrada(t.Context(), outro); err != nil || contar(t, pool, b.tenant) != 0 {
		t.Fatalf("audiência de outro escritório criou tarefa: %v", err)
	}
}

func TestAudienciaSemAcordoNaoCria(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool)
	cadastrar(t, pool, a, "instrucao_julgamento", time.Now().Add(30*24*time.Hour))
	if err := New(pool).AudienciaCadastrada(t.Context(), recebido(t, pool, a.tenant, audiencia.EventoCadastrada)); err != nil {
		t.Fatal(err)
	}
	if n := contar(t, pool, a.tenant); n != 0 {
		t.Fatalf("instrução criou %d tarefas, quero 0", n)
	}
}

// Item 9: o prazo lançado publica prazo.criado.v1 e vira 1 tarefa do prazo ligada à movimentação; repetir não duplica.
func TestPrazoDaMovimentacao(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	if _, err := processo.DefinirPrazo(t.Context(), pool, a.tenant, a.movimentacao, 5, false, a.usuario); err != nil {
		t.Fatal(err)
	}
	r := recebido(t, pool, a.tenant, processo.EventoPrazoCriado)
	ag := New(pool)
	for range 2 {
		if err := ag.PrazoCriado(t.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	var mov, resp pgtype.UUID
	scan(t, pool, `SELECT count(*), max(movimentacao_id::text)::uuid, max(responsavel_id::text)::uuid FROM tarefas
		WHERE tenant_id = $1 AND chave_origem = 'prazo:' || $2`, &[]any{&n, &mov, &resp}, a.tenant, r.Dados["prazoId"])
	if n != 1 || mov != a.movimentacao || resp != a.usuario {
		t.Fatalf("tarefas do prazo = %d (mov %v, resp %v), quero 1 ligada à movimentação e a quem lançou", n, mov, resp)
	}
	outro := r
	outro.TenantID = b.tenant
	if err := ag.PrazoCriado(t.Context(), outro); err != nil || contar(t, pool, b.tenant) != 0 {
		t.Fatalf("prazo de outro escritório criou tarefa: %v", err)
	}
}

func tarefaFuso(t *testing.T) *time.Location {
	t.Helper()
	fuso, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	return fuso
}
