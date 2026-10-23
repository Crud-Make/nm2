-- name: GravarWebhook :one
INSERT INTO webhooks_instagram (corpo) VALUES ($1) RETURNING id;

-- name: WebhookParaProcessar :one
SELECT corpo FROM webhooks_instagram WHERE id = $1;

-- name: TenantDaConta :one
SELECT tenant_id FROM canais_instagram WHERE ig_conta_id = $1;

-- name: AnotarQuarentena :exec
UPDATE webhooks_instagram SET quarentena = concat_ws('; ', quarentena, sqlc.arg(motivo)::text)
WHERE id = sqlc.arg(id);
