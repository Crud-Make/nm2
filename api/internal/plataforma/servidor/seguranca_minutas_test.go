package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// minutaDoB grava num escritório novo um contato e uma minuta em falhou e devolve a minuta.
func minutaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5500000000000', 'B' FROM tn
			RETURNING tenant_id, id)
		INSERT INTO minutas (tenant_id, contato_id, titulo, instrucao, documento_ids, estado, chave_idempotencia)
		SELECT tenant_id, id, 'Peça do B', '', '{}', 'falhou', uuidv7() FROM ct RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// modeloPecaDoB grava num escritório novo um modelo de peça ativo e devolve o modelo.
func modeloPecaDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.com', 'B', 'admin', 'h' FROM tn RETURNING tenant_id, id),
		ar AS (INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por)
			SELECT tenant_id, 'modelo', 'm.pdf', 'application/pdf', 1, 's', id FROM us RETURNING tenant_id, id)
		INSERT INTO modelos_peca (tenant_id, nome, arquivo_id) SELECT tenant_id, 'Modelo do B', id FROM ar RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// fonteConhecimentoDoB grava num escritório novo uma fonte de conhecimento pronta e devolve a fonte.
func fonteConhecimentoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.com', 'B', 'admin', 'h' FROM tn RETURNING tenant_id, id)
		INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por)
		SELECT tenant_id, 'FAQ do B', 'faq', '## P: a\n## R: b', 'h', id FROM us RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
