package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// semente cria num tenant um espaço (privado ou não), uma lista e a tarefa importada do ClickUp com o ID "abc", e a
// falha do ID "xyz" no relatório da importação.
type semente struct{ tenant, membro, estranho, espaco, tarefa pgtype.UUID }

func semear(t *testing.T, pool *pgxpool.Pool, privado bool) semente {
	t.Helper()
	ctx := t.Context()
	var s semente
	um := func(dst *pgtype.UUID, sql string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	const usuario = `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', $2, 'atendente', 'h') RETURNING id`
	um(&s.tenant, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
	um(&s.membro, usuario, s.tenant, "Ana")
	um(&s.estranho, usuario, s.tenant, "Bia")
	um(&s.espaco, `INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'Jurídico', 'a', $2) RETURNING id`,
		s.tenant, privado)
	var lista, importacao pgtype.UUID
	um(&lista, `INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Prazos', 'a') RETURNING id`,
		s.tenant, s.espaco)
	um(&s.tarefa, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo, lista_id)
		VALUES ($1, 'Petição', 'importacao', 'abc', 'Importada do ClickUp', $2) RETURNING id`, s.tenant, lista)
	um(&importacao, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, relatorio)
		VALUES ($1, 'clickup', '9', 'W', '{"falhas":[{"tipo":"tarefa","idExterno":"xyz","motivo":"recusada"}]}')
		RETURNING id`, s.tenant)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
		VALUES ($1, 'clickup', 'tarefa', 'abc', $2, $3)`, s.tenant, s.tarefa, importacao)
	exec(`INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3)`, s.tenant, s.espaco, s.membro)
	exec(`INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) VALUES ($1, $2, $3)`, s.tenant, s.tarefa, s.membro)
	return s
}

// O tenant A só lê o que é dele, mesmo com o mesmo ID do ClickUp no B; espaço privado só para o membro.
func TestHistorico_TenantENaoMembro(t *testing.T) {
	pool := testebanco.Pool(t)
	q := New(pool)
	a, b := semear(t, pool, true), semear(t, pool, false)

	t.Run("mapa", func(t *testing.T) { conferirMapa(t, q, a) })
	t.Run("espacos visiveis", func(t *testing.T) { conferirEspacosVisiveis(t, q, a) })
	t.Run("tarefas atuais", func(t *testing.T) { conferirTarefasAtuais(t, q, a, b) })
	t.Run("situacao na importacao", func(t *testing.T) { conferirSituacao(t, q, a) })
}

func conferirMapa(t *testing.T, q *Queries, a semente) {
	mapa, err := q.TarefasDoMapaClickUp(context.Background(), TarefasDoMapaClickUpParams{TenantID: a.tenant, Ids: []string{"abc", "xyz"}})
	if err != nil || len(mapa) != 1 || mapa[0].TarefaID != a.tarefa || mapa[0].EspacoID != a.espaco || mapa[0].ClienteID.Valid {
		t.Fatalf("mapa do A: %+v (%v)", mapa, err)
	}
}

func conferirEspacosVisiveis(t *testing.T, q *Queries, a semente) {
	ctx := context.Background()
	espacos, err := q.EspacosVisiveisDoUsuario(ctx, EspacosVisiveisDoUsuarioParams{TenantID: a.tenant, UsuarioID: a.estranho})
	if err != nil || len(espacos) != 0 {
		t.Fatalf("estranho viu o espaço privado: %v (%v)", espacos, err)
	}
	espacos, err = q.EspacosVisiveisDoUsuario(ctx, EspacosVisiveisDoUsuarioParams{TenantID: a.tenant, UsuarioID: a.membro})
	if err != nil || len(espacos) != 1 || espacos[0] != a.espaco {
		t.Fatalf("membro: %v (%v)", espacos, err)
	}
}

func conferirTarefasAtuais(t *testing.T, q *Queries, a, b semente) {
	ctx := context.Background()
	atuais, err := q.TarefasAtuaisDoClickUp(ctx, TarefasAtuaisDoClickUpParams{TenantID: a.tenant, UsuarioID: a.membro})
	if err != nil || len(atuais) != 1 || atuais[0].TarefaID != a.tarefa || len(atuais[0].Responsaveis) != 1 ||
		atuais[0].Responsaveis[0] != "Ana" || atuais[0].Lista != "Prazos" || atuais[0].Pasta != "" {
		t.Fatalf("atuais do membro A: %+v (%v)", atuais, err)
	}
	atuais, err = q.TarefasAtuaisDoClickUp(ctx, TarefasAtuaisDoClickUpParams{TenantID: a.tenant, UsuarioID: b.membro, VePrivados: false})
	if err != nil || len(atuais) != 0 {
		t.Fatalf("usuário do B leu tarefa do A: %+v (%v)", atuais, err)
	}
}

func conferirSituacao(t *testing.T, q *Queries, a semente) {
	ctx := context.Background()
	todos, err := q.SituacaoNaImportacao(ctx, SituacaoNaImportacaoParams{TenantID: a.tenant})
	if err != nil || len(todos) != 2 || !todos[0].NoMapa || !todos[0].TarefaExiste || todos[0].Titulo != "Petição" ||
		todos[1].IDExterno != "xyz" || todos[1].NoMapa || todos[1].FalhaRegistrada != "recusada" {
		t.Fatalf("situação de todos no A: %+v (%v)", todos, err)
	}
	pedidos, err := q.SituacaoNaImportacao(ctx, SituacaoNaImportacaoParams{TenantID: a.tenant, Ids: []string{"nada"}})
	if err != nil || len(pedidos) != 1 || pedidos[0].NoMapa || pedidos[0].FalhaRegistrada != "" {
		t.Fatalf("situação de ID desconhecido: %+v (%v)", pedidos, err)
	}
}
