package tarefa

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// historicoSemeado cria no escritório um espaço privado com lista e a tarefa "86h1" importada do ClickUp, ligada ao
// cliente, e devolve o espaço e a tarefa.
func historicoSemeado(t *testing.T, pool *pgxpool.Pool, e escritorio) (espaco, tarefa pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	var lista, imp pgtype.UUID
	um := func(dst *pgtype.UUID, sql string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	um(&espaco, `INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'Sigilo', 'a', true) RETURNING id`, e.tenant)
	um(&lista, `INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Prazos', 'a') RETURNING id`, e.tenant, espaco)
	um(&tarefa, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo, lista_id, cliente_id)
		VALUES ($1, 'Petição', 'importacao', '86h1', 'Importada', $2, $3) RETURNING id`, e.tenant, lista, e.cliente)
	um(&imp, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, relatorio)
		VALUES ($1, 'clickup', '9', 'W', '{"falhas":[{"tipo":"tarefa","idExterno":"86ff","motivo":"lista sem par"}]}') RETURNING id`, e.tenant)
	if _, err := pool.Exec(ctx, `INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
		VALUES ($1, 'clickup', 'tarefa', '86h1', $2, $3)`, e.tenant, tarefa, imp); err != nil {
		t.Fatal(err)
	}
	return espaco, tarefa
}

// Espaço privado: o atendente fora dele não vê espaço nem tarefa; o admin vê; o escritório B não lê nada do A.
func TestHistoricoMapaPrivadoETenant(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	espaco, tarefa := historicoSemeado(t, pool, a)
	adm := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Admin}
	at := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	doB := sessao.Identidade{TenantID: b.tenant, UsuarioID: b.usuario, Papel: sessao.Admin}
	mapa, err := TarefasDoMapa(ctx, pool, a.tenant, []string{"86h1", "86ff"})
	if err != nil || len(mapa) != 1 || mapa["86h1"] != (DoMapa{TarefaID: tarefa, EspacoID: espaco, ClienteID: a.cliente}) {
		t.Fatalf("mapa do A = %+v (%v)", mapa, err)
	}
	if m, err := TarefasDoMapa(ctx, pool, b.tenant, []string{"86h1"}); err != nil || len(m) != 0 {
		t.Fatalf("B leu o mapa do A: %+v (%v)", m, err)
	}
	for _, c := range []struct {
		quem sessao.Identidade
		n    int
	}{{adm, 1}, {at, 0}, {doB, 0}} {
		esp, err1 := EspacosVisiveis(ctx, pool, c.quem)
		atuais, err2 := TarefasAtuais(ctx, pool, c.quem)
		if err1 != nil || err2 != nil || len(esp) != c.n || len(atuais) != c.n {
			t.Errorf("%v: espaços %v, atuais %+v (%v, %v)", c.quem.Papel, esp, atuais, err1, err2)
		}
	}
	conferirSituacao(t, pool, a.tenant, b.tenant)
}

// conferirSituacao: o A vê a situação dos IDs dele na importação; o B não vê nada do A.
func conferirSituacao(t *testing.T, pool *pgxpool.Pool, a, b pgtype.UUID) {
	t.Helper()
	sit, err := SituacaoNaImportacao(t.Context(), pool, a, nil)
	if err != nil || len(sit) != 2 || !sit["86h1"].TarefaExiste || sit["86h1"].Lista != "Prazos" || sit["86ff"].FalhaRegistrada != "lista sem par" {
		t.Fatalf("situação do A = %+v (%v)", sit, err)
	}
	if s, err := SituacaoNaImportacao(t.Context(), pool, b, nil); err != nil || len(s) != 0 {
		t.Fatalf("situação do B = %+v (%v)", s, err)
	}
}

// Os IDs do ClickUp das tarefas do cliente, pelo mapa da importação e pela chave_origem da pasta; nem os de outro cliente nem
// os de outro escritório.
func TestIDsClickUpDosClientes(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	historicoSemeado(t, pool, a)
	if _, err := pool.Exec(ctx, `WITH outro AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Outro Cliente') RETURNING id)
		INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo, cliente_id)
		SELECT $1, 'Da pasta', 'importacao', 'clickup:86md', 'Importada', $2::uuid UNION ALL
		SELECT $1, 'De outro', 'importacao', 'clickup:86outro', 'Importada', id FROM outro`, a.tenant, a.cliente); err != nil {
		t.Fatal(err)
	}
	ids, err := IDsClickUpDosClientes(ctx, pool, a.tenant, []pgtype.UUID{a.cliente})
	if slices.Sort(ids); err != nil || !slices.Equal(ids, []string{"86h1", "86md"}) {
		t.Errorf("ids = %v (%v)", ids, err)
	}
	if ids, err := IDsClickUpDosClientes(ctx, pool, b.tenant, []pgtype.UUID{a.cliente}); err != nil || len(ids) != 0 {
		t.Errorf("outro escritório leu %v (%v)", ids, err)
	}
}
