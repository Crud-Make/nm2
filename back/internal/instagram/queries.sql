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

-- name: GravarToken :many
-- Token novo vale a partir de agora e desfaz a queda.
UPDATE canais_instagram SET token_cifrado = sqlc.arg(token_cifrado), token_gravado_em = now(), caiu_em = NULL
WHERE tenant_id = sqlc.arg(tenant_id) AND ig_conta_id = sqlc.arg(ig_conta_id)
RETURNING id;

-- name: GravarUsuario :exec
UPDATE canais_instagram SET usuario = sqlc.arg(usuario)
WHERE tenant_id = sqlc.arg(tenant_id) AND ig_conta_id = sqlc.arg(ig_conta_id);

-- name: SituacaoCanal :one
-- Hoje a conversa não diz a conta: com mais de uma no escritório, vale a mais antiga.
SELECT ig_conta_id, usuario, (token_cifrado IS NOT NULL)::boolean AS tem_token, token_gravado_em, caiu_em
FROM canais_instagram
WHERE tenant_id = $1
ORDER BY criado_em, id
LIMIT 1;

-- name: MarcarCaiu :many
-- Só a primeira queda conta: o erro 190 repete a cada envio até o token ser trocado.
UPDATE canais_instagram SET caiu_em = now()
WHERE tenant_id = $1 AND caiu_em IS NULL
RETURNING id;
