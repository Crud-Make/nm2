-- name: CanalPorToken :one
SELECT id, tenant_id, verify_token_hash
FROM canais_whatsapp
WHERE token_hash = $1;

-- name: GravarWebhook :one
INSERT INTO webhooks_whatsapp (tenant_id, canal_id, corpo)
VALUES ($1, $2, $3)
RETURNING id;

-- name: WebhookParaProcessar :one
SELECT w.tenant_id, w.corpo, c.phone_number_id
FROM webhooks_whatsapp w
JOIN canais_whatsapp c ON c.id = w.canal_id
WHERE w.id = $1;

-- name: PorEmQuarentena :exec
UPDATE webhooks_whatsapp SET quarentena = $2 WHERE id = $1;

-- name: CanalDeEnvio :one
-- Hoje a conversa não diz o número: com mais de um no escritório, vale o mais antigo.
SELECT phone_number_id, token_cifrado
FROM canais_whatsapp
WHERE tenant_id = $1
ORDER BY (token_cifrado IS NOT NULL) DESC, criado_em, id
LIMIT 1;

-- name: GravarToken :execrows
-- Token novo vale a partir de agora e desfaz a queda.
UPDATE canais_whatsapp SET token_cifrado = sqlc.arg(token_cifrado), token_gravado_em = now(), caiu_em = NULL
WHERE tenant_id = sqlc.arg(tenant_id) AND phone_number_id = sqlc.arg(phone_number_id);

-- name: GravarNumeroExibido :exec
UPDATE canais_whatsapp SET numero_exibido = sqlc.arg(numero_exibido)
WHERE tenant_id = sqlc.arg(tenant_id) AND phone_number_id = sqlc.arg(phone_number_id);

-- name: SituacaoCanal :one
-- Hoje a conversa não diz a conta: com mais de uma no escritório, vale a mais antiga.
SELECT phone_number_id, numero_exibido, (token_cifrado IS NOT NULL)::boolean AS tem_token, token_gravado_em, caiu_em
FROM canais_whatsapp
WHERE tenant_id = $1
ORDER BY (token_cifrado IS NOT NULL) DESC, criado_em, id
LIMIT 1;

-- name: MarcarCaiu :execrows
-- Só a primeira queda conta: o erro 190 repete a cada envio até o token ser trocado.
UPDATE canais_whatsapp SET caiu_em = now()
WHERE tenant_id = $1 AND caiu_em IS NULL;
