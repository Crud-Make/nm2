package importada

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// escritorioComTarefa cria o escritório, uma tarefa importada do ClickUp (id externo) e um trecho ativo por id dado.
func escritorioComTarefa(t *testing.T, pool *pgxpool.Pool, externo string, trechos ...string) (tenant, tarefa pgtype.UUID) {
	t.Helper()
	err := pool.QueryRow(t.Context(), `
		WITH tn AS (INSERT INTO tenants (nome) VALUES ('acervo') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@x.com', 'u', 'admin', 'h' FROM tn RETURNING tenant_id, id),
		im AS (INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome)
			SELECT id, 'clickup', 'w', 'w' FROM tn RETURNING tenant_id, id),
		ta AS (INSERT INTO tarefas (tenant_id, descricao, origem) SELECT id, 'Aposentadoria', 'pessoa' FROM tn RETURNING tenant_id, id),
		ma AS (INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
			SELECT ta.tenant_id, 'clickup', 'tarefa', $1, ta.id, im.id FROM ta, im)
		SELECT ta.tenant_id, ta.id FROM ta`, externo).Scan(&tenant, &tarefa)
	if err != nil {
		t.Fatal(err)
	}
	var usuario, fonte, versao pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT id FROM usuarios WHERE tenant_id = $1`, tenant).Scan(&usuario); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(t.Context(), `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por)
		VALUES ($1, 'Drive · espacos/12/006.md', 'documento', 't', 'h', $2) RETURNING id`, tenant, usuario).Scan(&fonte); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(t.Context(), `INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo)
		VALUES ($1, $2, 1, 'm', 'h') RETURNING id`, tenant, fonte).Scan(&versao); err != nil {
		t.Fatal(err)
	}
	for i, id := range trechos {
		if _, err := pool.Exec(t.Context(), `INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding, tarefa_id)
			VALUES ($1, $2, $3, $4, 'x', array_fill(0.1::real, ARRAY[1536])::vector, $5)`, tenant, versao, fonte, i, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(t.Context(), `UPDATE fontes_conhecimento SET versao_ativa_id = $2, estado = 'pronta' WHERE tenant_id = $1 AND id = $3`,
		tenant, versao, fonte); err != nil {
		t.Fatal(err)
	}
	return tenant, tarefa
}

// Spec 091, item 6: o ID do ClickUp do trecho vira o link da tarefa importada, só no escritório dela; a auditoria conta
// as tarefas do acervo que batem e as que não.
func TestLinksDasTarefas_SoNoTenantEContagem(t *testing.T) {
	pool := testebanco.Pool(t)
	a, tarefaA := escritorioComTarefa(t, pool, "86adx58y4", "86adx58y4", "86adx58y4", "17tkhj545cb")
	b, _ := escritorioComTarefa(t, pool, "17tkhj545cb")
	links, err := linksDasTarefas(t.Context(), pool, sessao.Identidade{TenantID: a}, []string{"86adx58y4", "17tkhj545cb"})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links["86adx58y4"] != "/tarefas?aberto="+tarefaA.String() {
		t.Fatalf("links = %v", links)
	}
	if outros, err := linksDasTarefas(t.Context(), pool, sessao.Identidade{TenantID: b}, []string{"86adx58y4"}); err != nil || len(outros) != 0 {
		t.Fatalf("link de outro escritório: %v %v", outros, err)
	}
	ligadas, soltas, err := tarefasDoAcervo(t.Context(), pool, a)
	if err != nil || ligadas != 1 || soltas != 1 {
		t.Fatalf("ligadas=%d soltas=%d err=%v", ligadas, soltas, err)
	}
}
