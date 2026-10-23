-- name: GarantirConversa :one
INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id, contato_id, canal) DO UPDATE SET canal = EXCLUDED.canal
RETURNING id;

-- name: InserirMensagem :execrows
INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (tenant_id, canal, id_externo) DO NOTHING;

-- name: AtualizarPorRecebida :exec
UPDATE conversas
SET previa             = CASE WHEN sqlc.arg(enviada_em) >= ultima_mensagem_em THEN sqlc.arg(previa) ELSE previa END,
    ultima_mensagem_em = GREATEST(ultima_mensagem_em, sqlc.arg(enviada_em)),
    janela_aberta_ate  = GREATEST(janela_aberta_ate, sqlc.arg(janela_aberta_ate)),
    nao_lidas          = nao_lidas + 1
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: AvancarStatus :execrows
UPDATE mensagens
SET status = sqlc.arg(status), erro_codigo = sqlc.narg(erro_codigo)
WHERE tenant_id = sqlc.arg(tenant_id) AND canal = sqlc.arg(canal) AND id_externo = sqlc.arg(id_externo)
  AND direcao = 'saida'
  AND status <> 'falhou'
  AND (sqlc.arg(status)::text = 'falhou'
       OR array_position(ARRAY['na_fila', 'enviando', 'enviada', 'entregue', 'lida'], status)
        < array_position(ARRAY['na_fila', 'enviando', 'enviada', 'entregue', 'lida'], sqlc.arg(status)::text));

-- name: AtualizarPorEnviada :exec
UPDATE conversas
SET previa             = CASE WHEN sqlc.arg(enviada_em) >= ultima_mensagem_em THEN sqlc.arg(previa) ELSE previa END,
    ultima_mensagem_em = GREATEST(ultima_mensagem_em, sqlc.arg(enviada_em))
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: MarcarLidasAte :execrows
UPDATE mensagens m SET status = 'lida'
FROM mensagens alvo
WHERE alvo.tenant_id = sqlc.arg(tenant_id) AND alvo.canal = sqlc.arg(canal) AND alvo.id_externo = sqlc.arg(id_externo)
  AND m.tenant_id = alvo.tenant_id AND m.conversa_id = alvo.conversa_id
  AND m.direcao = 'saida' AND m.enviada_em <= alvo.enviada_em
  AND m.status IN ('na_fila', 'enviando', 'enviada', 'entregue');

-- name: ApagarConteudo :execrows
UPDATE mensagens SET tipo = 'apagada', conteudo = '{}'::jsonb
WHERE tenant_id = sqlc.arg(tenant_id) AND canal = sqlc.arg(canal) AND id_externo = sqlc.arg(id_externo);

-- name: Reagir :execrows
UPDATE mensagens SET reacao = sqlc.narg(reacao)
WHERE tenant_id = sqlc.arg(tenant_id) AND canal = sqlc.arg(canal) AND id_externo = sqlc.arg(id_externo);

-- name: Avisar :exec
SELECT pg_notify('conversas', json_build_object(
           'tenantId', tenant_id, 'conversaId', conversa_id, 'tipo', sqlc.arg(tipo)::text)::text)
FROM mensagens
WHERE tenant_id = sqlc.arg(tenant_id) AND canal = sqlc.arg(canal) AND id_externo = sqlc.arg(id_externo);

-- name: ListarConversas :many
-- Sem cursor, a tela manda ('infinity', uuid máximo): a comparação de tupla segue usando o índice.
SELECT c.id, c.canal, c.previa, c.nao_lidas, c.ultima_mensagem_em, c.contato_id,
       ct.nome AS contato_nome, ct.id_externo AS contato_id_externo
FROM conversas c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(canal)::text IS NULL OR c.canal = sqlc.narg(canal)::text)
  AND (NOT sqlc.arg(so_nao_lidas)::bool OR c.nao_lidas > 0)
  AND (c.ultima_mensagem_em, c.id) < (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
ORDER BY c.ultima_mensagem_em DESC, c.id DESC
LIMIT sqlc.arg(limite);

-- name: ListarMensagens :many
SELECT id, id_externo, direcao, tipo, conteudo, status, reacao, enviada_em
FROM mensagens
WHERE tenant_id = sqlc.arg(tenant_id) AND conversa_id = sqlc.arg(conversa_id)
  AND (enviada_em, id) < (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
ORDER BY enviada_em DESC, id DESC
LIMIT sqlc.arg(limite);

-- name: MarcarLida :one
-- O SELECT vê a foto de antes do UPDATE: por isso as não lidas saem do CASE.
WITH lida AS (
    UPDATE conversas u SET nao_lidas = 0
    WHERE u.tenant_id = sqlc.arg(tenant_id) AND u.id = sqlc.arg(id)
      AND u.ultima_mensagem_em <= sqlc.arg(vista_ate)::timestamptz AND u.nao_lidas > 0
    RETURNING u.id
)
SELECT (CASE WHEN lida.id IS NULL THEN c.nao_lidas ELSE 0 END)::int AS nao_lidas,
       (lida.id IS NOT NULL)::bool AS zerou
FROM conversas c
LEFT JOIN lida ON lida.id = c.id
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(id);

-- name: AvisarConversa :exec
SELECT pg_notify('conversas', json_build_object(
           'tenantId', sqlc.arg(tenant_id)::uuid, 'conversaId', sqlc.arg(conversa_id)::uuid, 'tipo', sqlc.arg(tipo)::text)::text);
