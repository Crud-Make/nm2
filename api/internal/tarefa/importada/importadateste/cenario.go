// Package importadateste monta no banco de teste o escritório com tarefas importadas do ClickUp e o acervo delas.
package importadateste

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// EscritorioDoClickUp cria o escritório com uma pessoa (Ana Souza).
func EscritorioDoClickUp(t *testing.T, pool *pgxpool.Pool) (tenant, usuario pgtype.UUID) {
	t.Helper()
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('clickup') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@x.com', 'Ana Souza', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&tenant, &usuario)
	if err != nil {
		t.Fatal(err)
	}
	return tenant, usuario
}

// TarefaImportada grava como a importação do ClickNM: espaço, pasta, lista, status, a tarefa com o mapa, a responsável,
// a descrição em blocos (com um token), três comentários (o 2º responde ao 1º, o 3º com senha), um anexo e o histórico.
func TarefaImportada(t *testing.T, pool *pgxpool.Pool, tenant, usuario pgtype.UUID, id string) pgtype.UUID {
	t.Helper()
	var tarefa pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH es AS (INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, 'Previdenciário', 'a') RETURNING id),
		pa AS (INSERT INTO pastas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Clientes 2026', 'a' FROM es RETURNING espaco_id, id),
		li AS (INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, ordem) SELECT $1, espaco_id, id, 'Maria da Silva', 'a' FROM pa RETURNING id),
		st AS (INSERT INTO status_tarefa (tenant_id, lista_id, nome, grupo, ordem) SELECT $1, id, 'aguardando cliente', 'ativo', 1 FROM li
			RETURNING lista_id, id),
		im AS (INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome) VALUES ($1, 'clickup', 'w', 'w') RETURNING id),
		ta AS (INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo, lista_id, status_id, status, prioridade, prazo,
				descricao_rica)
			SELECT $1, 'Pedir CNIS da Maria', 'importacao', $2, 'Importada do ClickUp', lista_id, id, 'em_andamento', 'alta',
				'2026-03-10T15:00:00Z', '{"blocos":[{"id":"b1","tipo":"paragrafo","texto":"Token: abc123 do INSS"}]}' FROM st RETURNING id),
		ma AS (INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
			SELECT $1, 'clickup', 'tarefa', $2, ta.id, im.id FROM ta, im),
		re AS (INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) SELECT $1, id, $3 FROM ta)
		SELECT id FROM ta`, tenant, id, usuario).Scan(&tarefa)
	if err != nil {
		t.Fatal(err)
	}
	var primeiro pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto, criado_em)
		VALUES ($1, $2, $3, 'Pedi o CNIS no Meu INSS.', '2026-01-02T10:00:00Z') RETURNING id`, tenant, tarefa, usuario).Scan(&primeiro); err != nil {
		t.Fatal(err)
	}
	Gravar(t, pool, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, pai_id, autor_id, texto, criado_em) VALUES
		($1, $2, $3, NULL, '(do ClickUp: João) Recebido, obrigado.', '2026-01-03T10:00:00Z'),
		($1, $2, NULL, $4, 'Acesso do Meu INSS: senha: Segredo@123', '2026-01-04T10:00:00Z')`, tenant, tarefa, primeiro, usuario)
	Gravar(t, pool, `WITH mi AS (INSERT INTO midias (tenant_id, mime, estado) VALUES ($1, 'application/pdf', 'indisponivel') RETURNING id)
		INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome) SELECT $1, $2, id, 'CNIS Maria.pdf' FROM mi`, tenant, tarefa)
	Gravar(t, pool, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, fonte)
		VALUES ($1, $2, 'descricao', NULL, '"Pedir CNIS da Maria"', 'sistema')`, tenant, tarefa)
	return tarefa
}

// FonteComTrechos cria a fonte pronta com os trechos da tarefa e, com arquivo, o arquivo do Drive dela.
func FonteComTrechos(t *testing.T, pool *pgxpool.Pool, tenant, usuario pgtype.UUID, nome, arquivo, id string, trechos ...string) {
	t.Helper()
	var fonte, versao pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por)
		VALUES ($1, $2, 'documento', 't', 'h', $3) RETURNING id`, tenant, nome, usuario).Scan(&fonte); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(t.Context(), `INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo)
		VALUES ($1, $2, 1, 'm', 'h') RETURNING id`, tenant, fonte).Scan(&versao); err != nil {
		t.Fatal(err)
	}
	for i, c := range trechos {
		Gravar(t, pool, `INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding, tarefa_id)
			VALUES ($1, $2, $3, $4, $5, array_fill(0.1::real, ARRAY[1536])::vector, $6)`, tenant, versao, fonte, i, c, id)
	}
	Gravar(t, pool, `UPDATE fontes_conhecimento SET versao_ativa_id = $2, estado = 'pronta' WHERE tenant_id = $1 AND id = $3`,
		tenant, versao, fonte)
	if arquivo != "" {
		Gravar(t, pool, `INSERT INTO drive_arquivos (tenant_id, arquivo_id, modificado_em, fonte_id, nome, caminho)
			VALUES ($1, $2, now(), $3, 'x.md', 'Clientes/' || $2 || '.md')`, tenant, arquivo, fonte)
	}
}

// Gravar roda o SQL do cenário.
func Gravar(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// Atendente cria mais uma pessoa do escritório e devolve a identidade dela como atendente.
func Atendente(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) sessao.Identidade {
	t.Helper()
	quem := sessao.Identidade{TenantID: tenant, Papel: sessao.Atendente}
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'Bruno', 'atendente', 'h') RETURNING id`, tenant).Scan(&quem.UsuarioID); err != nil {
		t.Fatal(err)
	}
	return quem
}

// EscritorioDoAcervo cria o escritório com as tarefas importadas do ClickUp (ID → nome, gravado em tarefas.descricao
// como a importação faz) e uma fonte ativa com os trechos dados ([conteúdo, tarefa_id]). Devolve o tenant e o id de
// cada tarefa no NM.
func EscritorioDoAcervo(t *testing.T, pool *pgxpool.Pool, importadas map[string]string, trechos ...[2]string) (pgtype.UUID, map[string]string) {
	t.Helper()
	ctx := t.Context()
	var tenant, usuario, importacao, fonte, versao pgtype.UUID
	if err := pool.QueryRow(ctx, `WITH tn AS (INSERT INTO tenants (nome) VALUES ('acervo') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@x.com', 'u', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&tenant, &usuario); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome)
		VALUES ($1, 'clickup', 'w', 'w') RETURNING id`, tenant).Scan(&importacao); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for externo, nome := range importadas {
		var id string
		if err := pool.QueryRow(ctx, `WITH ta AS (INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, $2, 'pessoa') RETURNING id)
			INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
			SELECT $1, 'clickup', 'tarefa', $3, ta.id, $4 FROM ta RETURNING id_interno::text`, tenant, nome, externo, importacao).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids[externo] = id
	}
	// O original traz os corpos dos trechos: a conferência por fonte sai limpa e só o título acusa.
	if err := pool.QueryRow(ctx, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por)
		VALUES ($1, 'Drive · espacos/12/006.md', 'documento', 'corpo parte 2', 'h', $2) RETURNING id`, tenant, usuario).Scan(&fonte); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo)
		VALUES ($1, $2, 1, 'm', 'h') RETURNING id`, tenant, fonte).Scan(&versao); err != nil {
		t.Fatal(err)
	}
	for i, tr := range trechos {
		if _, err := pool.Exec(ctx, `INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding, tarefa_id)
			VALUES ($1, $2, $3, $4, $5, array_fill(0.1::real, ARRAY[1536])::vector, nullif($6::text, ''))`,
			tenant, versao, fonte, i, tr[0], tr[1]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE fontes_conhecimento SET versao_ativa_id = $2, estado = 'pronta' WHERE tenant_id = $1 AND id = $3`,
		tenant, versao, fonte); err != nil {
		t.Fatal(err)
	}
	return tenant, ids
}
