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
