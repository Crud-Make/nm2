package migrations

// SQL da versão da API anterior à 0234 (ee883fc9, api/internal/tarefa/queries.sql), sem mudança: na troca azul-verde ela
// roda com a 0234 já aplicada (decisão 030), e é para ela que se volta (docs/operacao-migration-0234.md).
const (
	antigaCriarImportacao = `
INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, token_cifrado, criada_por, chave_idempotencia)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id`
	antigaTravarImportacao = `UPDATE importacoes SET estado = 'rodando', iniciada_em = coalesce(iniciada_em, now()), atualizada_em = now()
WHERE tenant_id = $1 AND id = $2 AND estado IN ('na_fila', 'rodando')
RETURNING id, fonte, workspace_id, token_cifrado, cursor, progresso, relatorio, criada_por`
	antigaGravarCursorImportacao = `UPDATE importacoes SET cursor = $1, progresso = $2, atualizada_em = now()
WHERE tenant_id = $3 AND id = $4 AND estado = 'rodando'`
	antigaGravarRelatorioImportacao = `UPDATE importacoes SET relatorio = $1, atualizada_em = now()
WHERE tenant_id = $2 AND id = $3`
	antigaMudarEstadoImportacao = `UPDATE importacoes SET
    estado        = $1,
    motivo        = $2,
    concluida_em  = CASE WHEN $1 = 'concluida' THEN now() END,
    atualizada_em = now()
WHERE tenant_id = $3 AND id = $4 AND estado = ANY($5::text[])`
	antigaRetomarImportacao = `UPDATE importacoes SET
    estado        = 'na_fila',
    motivo        = NULL,
    token_cifrado = coalesce($1, token_cifrado),
    cursor        = CASE WHEN estado = 'concluida' THEN NULL ELSE cursor END,
    progresso     = CASE WHEN estado = 'concluida' THEN '{}' ELSE progresso END,
    relatorio     = CASE WHEN estado = 'concluida' THEN NULL ELSE relatorio END,
    concluida_em  = NULL,
    atualizada_em = now()
WHERE tenant_id = $2 AND id = $3 AND estado IN ('concluida', 'falhou')
  AND coalesce($1, token_cifrado) IS NOT NULL`
	antigaApagarTokenImportacao = `UPDATE importacoes SET token_cifrado = NULL, atualizada_em = now()
WHERE tenant_id = $1 AND id = $2`
	antigaBuscarImportacao = `SELECT id, fonte, workspace_id, workspace_nome, (token_cifrado IS NOT NULL)::boolean AS tem_token, estado, motivo,
       progresso, relatorio, criada_por, iniciada_em, concluida_em, criada_em, atualizada_em
FROM importacoes WHERE tenant_id = $1 AND id = $2`
	antigaListarImportacoes = `SELECT id, fonte, workspace_id, workspace_nome, (token_cifrado IS NOT NULL)::boolean AS tem_token, estado, motivo,
       progresso, iniciada_em, concluida_em, criada_em
FROM importacoes WHERE tenant_id = $1
ORDER BY criada_em DESC, id DESC
LIMIT 50`
	antigaMapaDosExternos = `SELECT id_externo, id_interno FROM importacoes_mapa
WHERE tenant_id = $1 AND fonte = $2 AND tipo = $3 AND id_externo = ANY($4::text[])`
	antigaProximoDoMapa = `SELECT id_externo, id_interno FROM importacoes_mapa
WHERE tenant_id = $1 AND fonte = $2 AND tipo = $3 AND importacao_id = $4
  AND id_externo > $5::text
ORDER BY id_externo
LIMIT 1`
	antigaGravarMapa = `INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
SELECT $1::uuid, $2::text, $3::text, e, i, $4::uuid
FROM (SELECT unnest($5::text[]) AS e, unnest($6::uuid[]) AS i) AS m
ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
    SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()`
)
