-- Spec 049-C. Todas filtram tenant_id.

-- name: ListarLembretesPara :many
-- Cenário 14: pendentes primeiro, depois os mais novos; até 100. status nulo traz todos.
SELECT l.id, l.para_usuario_id, l.criado_por, u.nome AS criado_por_nome, l.mensagem, l.status, l.criado_em,
       l.concluido_em
FROM lembretes l
JOIN usuarios u ON u.tenant_id = l.tenant_id AND u.id = l.criado_por
WHERE l.tenant_id = @tenant_id AND l.para_usuario_id = @para_usuario_id
  AND (sqlc.narg(status)::text IS NULL OR l.status = sqlc.narg(status)::text)
ORDER BY (l.status = 'pendente') DESC, l.criado_em DESC
LIMIT 100;

-- name: CriarLembrete :one
-- Cenários 15 e 16: só insere para usuário ativo do mesmo tenant (sem linha = destinatário inválido). A mesma
-- (criado_por, chave_idempotencia) devolve o existente; o DO UPDATE sem mudança existe só para o RETURNING trazer a
-- linha, e criado (xmax = 0) separa o novo da repetição.
INSERT INTO lembretes (tenant_id, para_usuario_id, criado_por, mensagem, chave_idempotencia)
SELECT @tenant_id, u.id, @criado_por, @mensagem, sqlc.narg(chave_idempotencia)
FROM usuarios u
WHERE u.tenant_id = @tenant_id AND u.id = @para_usuario_id AND u.ativo
ON CONFLICT (tenant_id, criado_por, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING id, para_usuario_id, criado_por, mensagem, status, criado_em, concluido_em, (xmax = 0)::boolean AS criado;

-- name: MudarStatusLembrete :one
-- Cenário 17: só o destinatário muda; sem linha (outro usuário, outro tenant ou id inexistente) vira 404.
UPDATE lembretes
SET status = @status,
    concluido_em = CASE WHEN @status::text = 'concluido' THEN coalesce(concluido_em, now()) END
WHERE tenant_id = @tenant_id AND id = @id AND para_usuario_id = @para_usuario_id
RETURNING id, para_usuario_id, criado_por, mensagem, status, criado_em, concluido_em;
