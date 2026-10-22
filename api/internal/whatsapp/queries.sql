-- name: CanalPorToken :one
SELECT id, tenant_id, verify_token_hash
FROM canais_whatsapp
WHERE token_hash = $1;

-- name: GravarWebhook :one
INSERT INTO webhooks_whatsapp (tenant_id, canal_id, corpo)
VALUES ($1, $2, $3)
RETURNING id;
