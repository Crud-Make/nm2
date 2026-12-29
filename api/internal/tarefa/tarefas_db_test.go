package tarefa

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Cenários 2, 3, 6, 17, 18 e 19 da spec 045-A e o isolamento de tenant, contra o Postgres.

type escritorio struct {
	tenant, usuario, cliente pgtype.UUID
}

func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	var e escritorio
	ctx := t.Context()
	if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&e.tenant); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'u' || uuidv7() || '@teste.br', 'Dra. Ana', 'admin', 'x') RETURNING id`, e.tenant).Scan(&e.usuario); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id`, e.tenant).Scan(&e.cliente); err != nil {
		t.Fatal(err)
	}
	return e
}

func prazoEm(d time.Duration) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: time.Now().Add(d), Valid: true}
}

func criar(t *testing.T, q *db.Queries, e escritorio, p db.CriarTarefaParams) db.CriarTarefaRow {
	t.Helper()
	p.TenantID = e.tenant
	if p.Descricao == "" {
		p.Descricao = "Falar com o cliente"
	}
	if p.Prioridade == "" {
		p.Prioridade = "media"
	}
	if p.Origem == "" {
		p.Origem = "pessoa"
	}
	r, err := q.CriarTarefa(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// tarefaFilha cria uma tarefa (filha de pai, quando dado) com a estimativa geral dada.
func tarefaFilha(t *testing.T, pool *pgxpool.Pool, e escritorio, pai pgtype.UUID, estimativa int) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tarefas (tenant_id, descricao, origem, motivo, tarefa_pai_id, estimativa_min)
		VALUES ($1, 'T', 'pessoa', 'm', $2, $3) RETURNING id`, e.tenant, pai, estimativa).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestCriarTarefaNaoDuplicaPorOrigem(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	agente := db.CriarTarefaParams{Origem: "agente_tarefas", Motivo: pgtype.Text{String: "audiência de acordo", Valid: true},
		ChaveOrigem: pgtype.Text{String: "audiencia:1", Valid: true}}
	primeira := criar(t, q, e, agente)
	repetida := criar(t, q, e, agente)
	if !primeira.Criada || repetida.Criada || primeira.ID != repetida.ID {
		t.Fatalf("evento repetido duplicou: %+v %+v", primeira, repetida)
	}
	// Outra origem com a mesma chave é outro fato.
	if outra := criar(t, q, e, db.CriarTarefaParams{Origem: "agente_processos", Motivo: agente.Motivo, ChaveOrigem: agente.ChaveOrigem}); !outra.Criada {
		t.Fatal("origem diferente não criou")
	}
	// Pessoa sem chave cria sempre; com Idempotency-Key, repetir devolve a mesma.
	if a, b := criar(t, q, e, db.CriarTarefaParams{}), criar(t, q, e, db.CriarTarefaParams{}); !a.Criada || !b.Criada || a.ID == b.ID {
		t.Fatal("pessoa sem chave deveria criar duas")
	}
	chave := db.CriarTarefaParams{ChaveOrigem: pgtype.Text{String: "idem-1", Valid: true}}
	if a, b := criar(t, q, e, chave), criar(t, q, e, chave); !a.Criada || b.Criada || a.ID != b.ID {
		t.Fatal("Idempotency-Key repetida duplicou")
	}
}

func TestFatal(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	resp := e.usuario
	casos := []struct {
		prazo pgtype.Timestamptz
		fatal bool
	}{
		{prazoEm(-time.Hour), true},
		{prazoEm(47 * time.Hour), true},
		{prazoEm(49 * time.Hour), false},
		{pgtype.Timestamptz{}, false},
	}
	ids := make([]pgtype.UUID, len(casos))
	for i, c := range casos {
		ids[i] = criar(t, q, e, db.CriarTarefaParams{Prazo: c.prazo, ResponsavelID: resp}).ID
	}
	for i, c := range casos {
		tf, err := q.BuscarTarefa(t.Context(), db.BuscarTarefaParams{TenantID: e.tenant, ID: ids[i]})
		if err != nil {
			t.Fatal(err)
		}
		if tf.Fatal != c.fatal || tf.ResponsavelNome.String != "Dra. Ana" {
			t.Errorf("caso %d: fatal = %v, nome = %q", i, tf.Fatal, tf.ResponsavelNome.String)
		}
	}
	conferirOrdem(t, q, e, ids)
}

// conferirOrdem: concluída nunca é fatal; fatais primeiro, sem prazo por último.
func conferirOrdem(t *testing.T, q *db.Queries, e escritorio, ids []pgtype.UUID) {
	t.Helper()
	if _, err := q.MudarStatus(t.Context(), db.MudarStatusParams{TenantID: e.tenant, ID: ids[0], Status: "concluida", UsuarioID: e.usuario}); err != nil {
		t.Fatal(err)
	}
	lista, err := q.ListarTarefas(t.Context(), db.ListarTarefasParams{TenantID: e.tenant, Limite: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 4 || lista[0].ID != ids[1] || !lista[0].Fatal || lista[3].Prazo.Valid {
		t.Fatalf("ordem: fatal primeiro, sem prazo por último; veio %d linhas", len(lista))
	}
	if total, err := q.ContarTarefas(t.Context(), db.ContarTarefasParams{TenantID: e.tenant}); err != nil || total != 4 {
		t.Fatalf("total = %d %v, quero 4", total, err)
	}
	fatais, err := q.ListarTarefas(t.Context(), db.ListarTarefasParams{TenantID: e.tenant, Fatal: pgtype.Bool{Bool: true, Valid: true}, Limite: 50})
	if err != nil || len(fatais) != 1 || fatais[0].ID != ids[1] {
		t.Fatalf("filtro fatal: %v %d", err, len(fatais))
	}
}

func TestVinculoApagadoViraNulo(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	var outro pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'u' || uuidv7() || '@teste.br', 'Dr. Beto', 'atendente', 'x') RETURNING id`, e.tenant).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	id := criar(t, q, e, db.CriarTarefaParams{ClienteID: e.cliente, ResponsavelID: outro}).ID
	if _, err := pool.Exec(t.Context(), `DELETE FROM clientes WHERE tenant_id = $1 AND id = $2`, e.tenant, e.cliente); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `DELETE FROM usuarios WHERE tenant_id = $1 AND id = $2`, e.tenant, outro); err != nil {
		t.Fatal(err)
	}
	tf, err := q.BuscarTarefa(t.Context(), db.BuscarTarefaParams{TenantID: e.tenant, ID: id})
	if err != nil {
		t.Fatal(err)
	}
	if tf.ClienteID.Valid || tf.ResponsavelID.Valid || tf.TenantID != e.tenant {
		t.Fatalf("vínculo deveria ser nulo: %+v", tf)
	}
}

func TestTenantANaoVeNemEditaB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	idB := criar(t, q, b, db.CriarTarefaParams{})
	ctx := t.Context()
	if _, err := q.BuscarTarefa(ctx, db.BuscarTarefaParams{TenantID: a.tenant, ID: idB.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A leu a tarefa de B: %v", err)
	}
	if lista, err := q.ListarTarefas(ctx, db.ListarTarefasParams{TenantID: a.tenant, Limite: 50}); err != nil || len(lista) != 0 {
		t.Fatalf("A listou tarefas de B: %v %d", err, len(lista))
	}
	if _, err := q.EditarTarefa(ctx, db.EditarTarefaParams{TenantID: a.tenant, ID: idB.ID, Descricao: pgtype.Text{String: "x", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A editou a tarefa de B: %v", err)
	}
	if _, err := q.MudarStatus(ctx, db.MudarStatusParams{TenantID: a.tenant, ID: idB.ID, Status: "concluida"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A concluiu a tarefa de B: %v", err)
	}
	if n, err := q.ApagarTarefa(ctx, db.ApagarTarefaParams{TenantID: a.tenant, ID: idB.ID}); err != nil || n != 0 {
		t.Fatalf("A apagou a tarefa de B: %v %d", err, n)
	}
	if _, err := q.CriarObservacao(ctx, db.CriarObservacaoParams{TenantID: a.tenant, TarefaID: idB.ID, Texto: "oi"}); err == nil {
		t.Fatal("A comentou na tarefa de B")
	}
	if obs, err := q.ListarObservacoes(ctx, db.ListarObservacoesParams{TenantID: a.tenant, TarefaID: idB.ID}); err != nil || len(obs) != 0 {
		t.Fatalf("A leu observações de B: %v %d", err, len(obs))
	}
	// Vínculo a cliente de outro tenant é barrado pela FK composta.
	if _, err := q.CriarTarefa(ctx, db.CriarTarefaParams{TenantID: a.tenant, Descricao: "x", Prioridade: "media", Origem: "pessoa", ClienteID: b.cliente}); err == nil {
		t.Fatal("A ligou tarefa ao cliente de B")
	}
}

func buscar(t *testing.T, q *db.Queries, e escritorio, id pgtype.UUID) db.BuscarTarefaRow {
	t.Helper()
	tf, err := q.BuscarTarefa(t.Context(), db.BuscarTarefaParams{TenantID: e.tenant, ID: id})
	if err != nil {
		t.Fatal(err)
	}
	return tf
}

func TestTransicaoDeStatus(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	ctx := t.Context()
	id := criar(t, q, e, db.CriarTarefaParams{}).ID
	mudar := func(status string) bool {
		_, err := q.MudarStatus(ctx, db.MudarStatusParams{TenantID: e.tenant, ID: id, Status: status, UsuarioID: e.usuario})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			t.Fatal(err)
		}
		return err == nil
	}
	if mudar("pendente") {
		t.Fatal("mesmo status mudou")
	}
	if !mudar("concluida") {
		t.Fatal("pendente → concluída deveria valer")
	}
	tf := buscar(t, q, e, id)
	if tf.ConcluidaPor != e.usuario || !tf.ConcluidaEm.Valid || tf.ConcluidaPorNome.String != "Dra. Ana" {
		t.Fatalf("concluir não gravou quem e quando: %+v", tf)
	}
	if mudar("em_andamento") {
		t.Fatal("concluída → em andamento deveria ser barrado")
	}
	if !mudar("pendente") {
		t.Fatal("reabrir deveria valer")
	}
	tf = buscar(t, q, e, id)
	if tf.ConcluidaPor.Valid || tf.ConcluidaEm.Valid {
		t.Fatalf("reabrir não limpou: %+v", tf)
	}
	if !mudar("em_andamento") || !mudar("concluida") {
		t.Fatal("pendente → em andamento → concluída deveria valer")
	}
}

func TestObservacao(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	ctx := t.Context()
	id := criar(t, q, e, db.CriarTarefaParams{}).ID
	if _, err := q.CriarObservacao(ctx, db.CriarObservacaoParams{TenantID: e.tenant, TarefaID: id, AutorID: e.usuario, Texto: "feito"}); err != nil {
		t.Fatal(err)
	}
	obs, err := q.ListarObservacoes(ctx, db.ListarObservacoesParams{TenantID: e.tenant, TarefaID: id})
	if err != nil || len(obs) != 1 || obs[0].AutorNome.String != "Dra. Ana" {
		t.Fatalf("observação: %v %+v", err, obs)
	}
}
