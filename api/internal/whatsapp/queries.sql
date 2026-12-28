-- name: CanalPorToken :one
SELECT id, tenant_id, verify_token_hash
FROM canais_whatsapp
WHERE token_hash = $1;

-- name: GravarWebhook :one
INSERT INTO webhooks_whatsapp (tenant_id, canal_id, corpo)
VALUES ($1, $2, $3)
RETURNING id;

-- name: WebhookParaProcessar :one
SELECT w.tenant_id, w.corpo, c.phone_number_id, c.id AS canal_id
FROM webhooks_whatsapp w
JOIN canais_whatsapp c ON c.id = w.canal_id
WHERE w.id = $1;

-- name: PorEmQuarentena :exec
UPDATE webhooks_whatsapp SET quarentena = $2 WHERE id = $1;

-- name: CanalDeEnvio :one
-- Com canal_id, o número da conversa (só dentro do tenant); nulo, o padrão: o mais antigo com token.
SELECT id, phone_number_id, token_cifrado
FROM canais_whatsapp
WHERE tenant_id = sqlc.arg(tenant_id) AND (sqlc.narg(canal_id)::uuid IS NULL OR id = sqlc.narg(canal_id))
ORDER BY (token_cifrado IS NOT NULL) DESC, criado_em, id
LIMIT 1;

-- name: ListarNumerosWhatsapp :many
-- Os números conectados do escritório, para o filtro "Número" da caixa (spec 012, item 14).
SELECT id, numero_exibido::text AS numero_exibido
FROM canais_whatsapp
WHERE tenant_id = $1 AND token_cifrado IS NOT NULL AND numero_exibido IS NOT NULL
ORDER BY criado_em, id;

-- name: GravarToken :many
-- Token novo vale a partir de agora e desfaz a queda.
UPDATE canais_whatsapp SET token_cifrado = sqlc.arg(token_cifrado), token_gravado_em = now(), caiu_em = NULL
WHERE tenant_id = sqlc.arg(tenant_id) AND phone_number_id = sqlc.arg(phone_number_id)
RETURNING id;

-- name: GravarNumeroExibido :exec
UPDATE canais_whatsapp SET numero_exibido = sqlc.arg(numero_exibido)
WHERE tenant_id = sqlc.arg(tenant_id) AND phone_number_id = sqlc.arg(phone_number_id);

-- name: SituacaoCanal :one
-- O cartão é um só: com mais de um número, vale o que caiu, que é o do token a trocar; senão, o mais antigo.
SELECT id, phone_number_id, numero_exibido, (token_cifrado IS NOT NULL)::boolean AS tem_token, token_gravado_em, caiu_em
FROM canais_whatsapp
WHERE tenant_id = $1
ORDER BY (token_cifrado IS NOT NULL) DESC, (caiu_em IS NOT NULL) DESC, criado_em, id
LIMIT 1;

-- name: MarcarCaiu :many
-- Só o número do token recusado, e só a primeira queda conta: o erro 190 repete a cada envio até o token ser trocado.
UPDATE canais_whatsapp SET caiu_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND caiu_em IS NULL
RETURNING id;

-- name: CanalDeTemplates :one
-- A conta (waba) e o token do escritório; com mais de um número, vale o mais antigo com token.
SELECT id, waba_id, token_cifrado
FROM canais_whatsapp
WHERE tenant_id = $1
ORDER BY (token_cifrado IS NOT NULL) DESC, criado_em, id
LIMIT 1;

-- name: CanaisComToken :many
-- Uma conta (waba) por escritório com token, para o job de 30 min: a mesma do CanalDeTemplates, se o número não caiu.
SELECT c.tenant_id, c.waba_id
FROM (SELECT DISTINCT ON (tenant_id) tenant_id, waba_id, caiu_em
      FROM canais_whatsapp
      WHERE token_cifrado IS NOT NULL
      ORDER BY tenant_id, criado_em, id) c
WHERE c.caiu_em IS NULL
ORDER BY c.tenant_id;

-- name: GravarTemplate :one
-- Espelha uma variante: a chave é (tenant, waba, nome, idioma); o que a Meta devolveu sobrescreve.
INSERT INTO templates_whatsapp (tenant_id, waba_id, meta_id, nome, idioma, categoria, situacao, motivo_recusa,
                                componentes, contrato_hash, sincronizado_em)
VALUES (sqlc.arg(tenant_id), sqlc.arg(waba_id), sqlc.arg(meta_id), sqlc.arg(nome), sqlc.arg(idioma), sqlc.arg(categoria),
        sqlc.arg(situacao), sqlc.narg(motivo_recusa), sqlc.arg(componentes), sqlc.arg(contrato_hash), sqlc.arg(rodada))
ON CONFLICT (tenant_id, waba_id, nome, idioma) DO UPDATE
SET meta_id = EXCLUDED.meta_id, categoria = EXCLUDED.categoria, situacao = EXCLUDED.situacao,
    motivo_recusa = EXCLUDED.motivo_recusa, componentes = EXCLUDED.componentes,
    contrato_hash = EXCLUDED.contrato_hash, sincronizado_em = EXCLUDED.sincronizado_em
RETURNING id, waba_id, meta_id, nome, idioma, categoria, situacao, motivo_recusa, componentes, sincronizado_em;

-- name: DesativarSumidos :many
-- Só depois de ler a lista inteira: o que não foi tocado desde o início da rodada sumiu da Meta. Nunca apaga.
UPDATE templates_whatsapp SET situacao = 'desativado', sincronizado_em = sqlc.arg(rodada_desde)
WHERE tenant_id = sqlc.arg(tenant_id) AND waba_id = sqlc.arg(waba_id)
  AND sincronizado_em < sqlc.arg(rodada_desde) AND situacao <> 'desativado'
RETURNING id;

-- name: ListarTemplates :many
SELECT id, waba_id, meta_id, nome, idioma, categoria, situacao, motivo_recusa, componentes, sincronizado_em
FROM templates_whatsapp
WHERE tenant_id = $1
ORDER BY nome, idioma;

-- name: TemplatePorID :one
SELECT id, waba_id, meta_id, nome, idioma, categoria, situacao, motivo_recusa, componentes, sincronizado_em
FROM templates_whatsapp
WHERE tenant_id = $1 AND id = $2;

-- name: ApagarTemplate :execrows
DELETE FROM templates_whatsapp WHERE tenant_id = $1 AND id = $2;

-- name: UltimaSincronizacao :one
SELECT COALESCE(max(sincronizado_em), 'epoch'::timestamptz)::timestamptz AS em
FROM templates_whatsapp
WHERE tenant_id = $1;

-- name: CadastrarCanal :one
-- Cadastro manual do número (spec 030, decisão de 05/11): número já conectado em qualquer escritório não entra de novo.
INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash, numero_exibido,
                             token_cifrado, token_gravado_em)
VALUES (@tenant_id, @waba_id, @phone_number_id, @token_hash, @verify_token_hash, @numero_exibido, @token_cifrado, now())
ON CONFLICT (phone_number_id) DO NOTHING
RETURNING id;
