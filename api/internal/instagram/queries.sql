-- name: GravarWebhook :one
INSERT INTO webhooks_instagram (corpo) VALUES ($1) RETURNING id;

-- name: WebhookParaProcessar :one
SELECT corpo FROM webhooks_instagram WHERE id = $1;

-- name: TenantDaConta :one
SELECT tenant_id FROM canais_instagram WHERE ig_conta_id = $1;

-- name: AnotarQuarentena :exec
UPDATE webhooks_instagram SET quarentena = concat_ws('; ', quarentena, sqlc.arg(motivo)::text)
WHERE id = sqlc.arg(id);

-- name: CanalDeEnvio :one
-- Hoje a conversa não diz a conta: com mais de uma no escritório, vale a mais antiga.
SELECT ig_conta_id, token_cifrado
FROM canais_instagram
WHERE tenant_id = $1
ORDER BY criado_em, id
LIMIT 1;

-- name: GravarToken :execrows
UPDATE canais_instagram SET token_cifrado = sqlc.arg(token_cifrado)
WHERE tenant_id = sqlc.arg(tenant_id) AND ig_conta_id = sqlc.arg(ig_conta_id);
