-- name: CriarLigacao :one
-- Idempotente pelo Idempotency-Key: o repetido não insere e devolve a existente (sem chave, sempre insere).
WITH nova AS (
    INSERT INTO ligacoes (tenant_id, contato_id, midia_id, enviado_por, chave_idempotencia)
    VALUES (@tenant_id, @contato_id, @midia_id, @enviado_por, sqlc.narg(chave_idempotencia))
    ON CONFLICT (tenant_id, chave_idempotencia) DO NOTHING
    RETURNING *
)
SELECT * FROM nova
UNION ALL
SELECT * FROM ligacoes
WHERE tenant_id = @tenant_id AND chave_idempotencia = sqlc.narg(chave_idempotencia)
  AND NOT EXISTS (SELECT 1 FROM nova);

-- name: ContatoDoTenant :one
SELECT EXISTS (SELECT 1 FROM contatos WHERE id = @contato_id AND tenant_id = @tenant_id);

-- name: VerLigacao :one
SELECT l.*, u.nome AS enviado_por_nome
FROM ligacoes l JOIN usuarios u ON u.tenant_id = l.tenant_id AND u.id = l.enviado_por
WHERE l.id = @id AND l.tenant_id = @tenant_id;

-- name: ListarLigacoesDoContato :many
SELECT l.*, u.nome AS enviado_por_nome
FROM ligacoes l JOIN usuarios u ON u.tenant_id = l.tenant_id AND u.id = l.enviado_por
WHERE l.tenant_id = @tenant_id AND l.contato_id = @contato_id
ORDER BY l.criado_em DESC
LIMIT 50;

-- name: GravarDuracao :exec
UPDATE ligacoes SET duracao_segundos = @duracao_segundos, atualizado_em = now()
WHERE id = @id AND tenant_id = @tenant_id AND estado = 'ouvindo';

-- name: GravarTranscricao :exec
-- Falha parcial: a transcrição fica, e o reprocessamento refaz só o parecer.
UPDATE ligacoes SET transcricao = @transcricao, atualizado_em = now()
WHERE id = @id AND tenant_id = @tenant_id AND estado = 'ouvindo';

-- name: MarcarPronto :one
UPDATE ligacoes SET estado = 'pronto', motivo = NULL, parecer = @parecer, modelo = @modelo,
    tentativas = tentativas + 1, atualizado_em = now()
WHERE id = @id AND tenant_id = @tenant_id AND estado = 'ouvindo'
RETURNING *;

-- name: MarcarFalhou :one
UPDATE ligacoes SET estado = 'falhou', motivo = @motivo, tentativas = tentativas + 1, atualizado_em = now()
WHERE id = @id AND tenant_id = @tenant_id AND estado = 'ouvindo'
RETURNING *;

-- name: MarcarNaoGravada :one
UPDATE ligacoes SET estado = 'nao_gravada', motivo = @motivo, tentativas = tentativas + 1, atualizado_em = now()
WHERE id = @id AND tenant_id = @tenant_id AND estado = 'ouvindo'
RETURNING *;

-- name: MarcarOuvindo :one
-- Corrida do reprocessar (decisão 003): só quem virou para ouvindo enfileira.
UPDATE ligacoes SET estado = 'ouvindo', motivo = NULL, atualizado_em = now()
WHERE id = @id AND tenant_id = @tenant_id AND estado <> 'ouvindo'
RETURNING *;

-- name: ApagarLigacao :one
-- Só quem enviou ou o admin apaga; devolve midia_id para remover o arquivo do disco.
DELETE FROM ligacoes
WHERE id = @id AND tenant_id = @tenant_id AND (enviado_por = @usuario_id OR @admin::boolean)
RETURNING midia_id, enviado_por;
