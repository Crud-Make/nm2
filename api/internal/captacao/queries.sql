-- name: FontePorToken :one
-- Devolve também a pausada: quem chama responde 404 e registra o motivo no histórico.
SELECT id, tenant_id, nome, segredo_cifrado, template_id, ia_chama, redirecionar_para, ativa
FROM fontes_de_lead WHERE token = sqlc.arg(token);

-- name: ListarFontes :many
SELECT f.id, f.nome, f.token, f.ativa, (f.segredo_cifrado IS NOT NULL)::bool AS tem_segredo, f.template_id, f.ia_chama,
       f.redirecionar_para,
       (SELECT max(c.recebida_em) FROM chegadas_de_lead c WHERE c.tenant_id = f.tenant_id AND c.fonte_id = f.id)::timestamptz AS ultima_chegada_em
FROM fontes_de_lead f WHERE f.tenant_id = sqlc.arg(tenant_id) ORDER BY f.criada_em, f.id;

-- name: CriarFonte :one
INSERT INTO fontes_de_lead (tenant_id, nome, token, template_id, ia_chama, redirecionar_para, ativa)
VALUES (sqlc.arg(tenant_id), sqlc.arg(nome), sqlc.arg(token), sqlc.narg(template_id), sqlc.arg(ia_chama),
        sqlc.narg(redirecionar_para), sqlc.arg(ativa))
RETURNING id, token;

-- name: AlterarFonte :one
UPDATE fontes_de_lead
SET nome              = COALESCE(sqlc.narg(nome), nome),
    ativa             = COALESCE(sqlc.narg(ativa), ativa),
    template_id       = COALESCE(sqlc.narg(template_id), template_id),
    ia_chama          = COALESCE(sqlc.narg(ia_chama), ia_chama),
    redirecionar_para = COALESCE(sqlc.narg(redirecionar_para), redirecionar_para)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
RETURNING id;

-- name: GravarSegredo :execrows
UPDATE fontes_de_lead SET segredo_cifrado = sqlc.narg(segredo_cifrado)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: ListarChegadas :many
SELECT c.id, c.recebida_em, c.resultado, c.motivo, c.contato_id, ct.nome AS contato_nome
FROM chegadas_de_lead c
LEFT JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.fonte_id = sqlc.arg(fonte_id)
  AND (sqlc.narg(depois_de)::uuid IS NULL OR c.id < sqlc.narg(depois_de)::uuid)
ORDER BY c.id DESC
LIMIT 51;

-- name: FonteExiste :one
SELECT EXISTS (SELECT 1 FROM fontes_de_lead WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id));

-- name: AcharChegadaRepetida :one
-- O lead original (resultado criado): mesmo id externo, ou mesmo telefone na fonte nos últimos 10 minutos.
SELECT id, contato_id FROM chegadas_de_lead
WHERE tenant_id = sqlc.arg(tenant_id) AND fonte_id = sqlc.arg(fonte_id) AND resultado = 'criado'
  AND ((sqlc.narg(id_externo)::text IS NOT NULL AND id_externo = sqlc.narg(id_externo)::text)
       OR (sqlc.narg(telefone)::text IS NOT NULL AND telefone = sqlc.narg(telefone)::text
           AND recebida_em > now() - interval '10 minutes'))
ORDER BY recebida_em
LIMIT 1;

-- name: InserirChegada :one
-- Conflito no id externo (corrida entre dois envios iguais): sem linha de volta, quem chamou trata como repetido.
INSERT INTO chegadas_de_lead (tenant_id, fonte_id, resultado, motivo, id_externo, telefone, contato_id, campos)
VALUES (sqlc.arg(tenant_id), sqlc.arg(fonte_id), sqlc.arg(resultado), sqlc.narg(motivo), sqlc.narg(id_externo),
        sqlc.narg(telefone), sqlc.narg(contato_id), sqlc.arg(campos))
ON CONFLICT DO NOTHING
RETURNING id;

-- name: ListarDestinosWebhook :many
SELECT id, nome, url, eventos, ativo, pausado_motivo, ultima_entrega_em
FROM destinos_webhook WHERE tenant_id = sqlc.arg(tenant_id) ORDER BY criado_em, id;

-- name: DestinoWebhook :one
-- Para o envio: traz os segredos cifrados; o anterior só enquanto vale.
SELECT id, nome, url, eventos, ativo, pausado_motivo, ultima_entrega_em, segredo_cifrado,
       CASE WHEN segredo_anterior_ate > now() THEN segredo_anterior_cifrado END::bytea AS segredo_anterior_cifrado
FROM destinos_webhook WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: CriarDestinoWebhook :one
INSERT INTO destinos_webhook (tenant_id, nome, url, eventos, segredo_cifrado, ativo)
VALUES (sqlc.arg(tenant_id), sqlc.arg(nome), sqlc.arg(url), sqlc.arg(eventos)::text[], sqlc.arg(segredo_cifrado), sqlc.arg(ativo))
RETURNING id, nome, url, eventos, ativo, pausado_motivo, ultima_entrega_em;

-- name: AlterarDestinoWebhook :one
UPDATE destinos_webhook
SET nome    = COALESCE(sqlc.narg(nome), nome),
    url     = COALESCE(sqlc.narg(url), url),
    eventos = COALESCE(sqlc.narg(eventos)::text[], eventos)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
RETURNING id, nome, url, eventos, ativo, pausado_motivo, ultima_entrega_em;

-- name: ApagarDestinoWebhook :execrows
DELETE FROM destinos_webhook WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: PausarDestinoWebhook :execrows
-- Pausa pelo admin (motivo nulo) e para o que estava na fila; falhou continua falhou.
WITH d AS (
    UPDATE destinos_webhook dw SET ativo = false, pausado_motivo = sqlc.narg(motivo)
    WHERE dw.tenant_id = sqlc.arg(tenant_id) AND dw.id = sqlc.arg(id) AND dw.ativo
    RETURNING dw.tenant_id, dw.id
)
UPDATE entregas_webhook e SET status = 'parada'
FROM d WHERE e.tenant_id = d.tenant_id AND e.destino_id = d.id AND e.status = 'pendente';

-- name: PausarDestinoSoComFalha :one
-- Pausa automática (item 13): só se ativo e falhando há 24 h; devolve linha uma vez, para abrir um aviso só.
WITH d AS (
    UPDATE destinos_webhook dw SET ativo = false, pausado_motivo = sqlc.arg(motivo)
    WHERE dw.tenant_id = sqlc.arg(tenant_id) AND dw.id = sqlc.arg(id) AND dw.ativo
      AND dw.falhando_desde <= now() - interval '24 hours'
    RETURNING dw.tenant_id, dw.id, dw.nome
), e AS (
    UPDATE entregas_webhook e SET status = 'parada'
    FROM d WHERE e.tenant_id = d.tenant_id AND e.destino_id = d.id AND e.status = 'pendente'
)
SELECT id, nome FROM d;

-- name: ReativarDestinoWebhook :many
-- Devolve as entregas que voltaram para a fila, para o back enfileirar os jobs.
WITH d AS (
    UPDATE destinos_webhook dw SET ativo = true, pausado_motivo = NULL, falhando_desde = NULL
    WHERE dw.tenant_id = sqlc.arg(tenant_id) AND dw.id = sqlc.arg(id) AND NOT dw.ativo
    RETURNING dw.tenant_id, dw.id
)
UPDATE entregas_webhook e SET status = 'pendente'
FROM d WHERE e.tenant_id = d.tenant_id AND e.destino_id = d.id AND e.status = 'parada'
RETURNING e.id;

-- name: TrocarSegredoDestinoWebhook :execrows
UPDATE destinos_webhook
SET segredo_anterior_cifrado = segredo_cifrado,
    segredo_anterior_ate     = now() + interval '24 hours',
    segredo_cifrado          = sqlc.arg(segredo_cifrado)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: DestinosWebhookPorEvento :many
-- Inclui os pausados: a entrega deles nasce 'parada' e sai ao reativar.
SELECT id, ativo FROM destinos_webhook
WHERE tenant_id = sqlc.arg(tenant_id) AND sqlc.arg(evento)::text = ANY(eventos);

-- name: InserirEntregasWebhook :many
-- Um lote por evento (destinos x fatos); idempotente por (destino_id, id_entrega): repetida não volta.
INSERT INTO entregas_webhook (tenant_id, destino_id, id_entrega, evento, corpo, status)
SELECT sqlc.arg(tenant_id)::uuid, u.destino_id, u.id_entrega, sqlc.arg(evento)::text, u.corpo, u.status
FROM jsonb_to_recordset(sqlc.arg(lote)::jsonb) AS u (destino_id uuid, id_entrega uuid, corpo jsonb, status text)
ON CONFLICT (destino_id, id_entrega) DO NOTHING
RETURNING id, status;

-- name: EntregaWebhook :one
SELECT id, destino_id, id_entrega, evento, corpo, status, tentativas, ultimo_status_http, ultimo_erro, criada_em, entregue_em
FROM entregas_webhook WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: ListarEntregasWebhook :many
-- Cursor (criada_em, id) da última linha da página anterior; nulos = primeira página.
SELECT id, id_entrega, evento, status, tentativas, ultimo_status_http, ultimo_erro, criada_em, entregue_em
FROM entregas_webhook
WHERE tenant_id = sqlc.arg(tenant_id) AND destino_id = sqlc.arg(destino_id)
  AND (sqlc.narg(antes_em)::timestamptz IS NULL
       OR (criada_em, id) < (sqlc.narg(antes_em)::timestamptz, sqlc.narg(antes_id)::uuid))
ORDER BY criada_em DESC, id DESC
LIMIT 51;

-- name: MarcarEntregaEntregue :execrows
-- Só sai de pendente: entrega parada ou já entregue não muda.
WITH e AS (
    UPDATE entregas_webhook ew
    SET status = 'entregue', tentativas = ew.tentativas + 1, ultimo_status_http = sqlc.arg(status_http),
        ultimo_erro = NULL, entregue_em = now()
    WHERE ew.tenant_id = sqlc.arg(tenant_id) AND ew.id = sqlc.arg(id) AND ew.status = 'pendente'
    RETURNING ew.tenant_id, ew.destino_id
)
UPDATE destinos_webhook d SET ultima_entrega_em = now(), falhando_desde = NULL
FROM e WHERE d.tenant_id = e.tenant_id AND d.id = e.destino_id;

-- name: MarcarEntregaFalhou :execrows
-- final = false mantém pendente para a próxima tentativa; true fecha como falhou.
WITH e AS (
    UPDATE entregas_webhook ew
    SET status = CASE WHEN sqlc.arg(final)::bool THEN 'falhou' ELSE 'pendente' END,
        tentativas = ew.tentativas + 1, ultimo_status_http = sqlc.narg(status_http), ultimo_erro = sqlc.narg(erro)
    WHERE ew.tenant_id = sqlc.arg(tenant_id) AND ew.id = sqlc.arg(id) AND ew.status = 'pendente'
    RETURNING ew.tenant_id, ew.destino_id
)
UPDATE destinos_webhook d SET falhando_desde = COALESCE(d.falhando_desde, now())
FROM e WHERE d.tenant_id = e.tenant_id AND d.id = e.destino_id;

-- name: ReenfileirarEntregaWebhook :one
-- Reenviar (item 15): mesmo id_entrega, corpo atual. A linha travada diz o status de antes, para o back só criar
-- job quando ela sai de não-pendente para pendente; com o destino pausado ela fica parada.
WITH antes AS (
    SELECT e.id, e.status, d.ativo FROM entregas_webhook e
    JOIN destinos_webhook d ON d.tenant_id = e.tenant_id AND d.id = e.destino_id
    WHERE e.tenant_id = sqlc.arg(tenant_id) AND e.id = sqlc.arg(id)
    FOR UPDATE OF e
), depois AS (
    UPDATE entregas_webhook e
    SET corpo = sqlc.arg(corpo),
        status = CASE WHEN a.status = 'pendente' OR a.ativo THEN 'pendente' ELSE 'parada' END
    FROM antes a WHERE e.id = a.id
    RETURNING e.status
)
SELECT antes.status AS anterior, depois.status AS atual FROM antes, depois;

-- name: ApagarEntregasWebhookAntigas :execrows
-- Exceção ao filtro de tenant: job de limpeza de todos os escritórios (30 dias); não devolve dado.
DELETE FROM entregas_webhook WHERE criada_em < now() - interval '30 days';

-- name: CriarLinkUtm :one
INSERT INTO links_utm (tenant_id, codigo, utm_source, utm_medium, utm_campaign, utm_term, utm_content, whatsapp_e164, criado_por)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: ListarLinksUtm :many
-- Com o total de cliques de cada link (spec 047 B1).
SELECT l.*, (SELECT count(*) FROM cliques_utm c WHERE c.tenant_id = l.tenant_id AND c.link_id = l.id)::bigint AS cliques
FROM links_utm l
WHERE l.tenant_id = $1
ORDER BY l.criado_em DESC;

-- name: LinkUtmPorCodigo :one
-- Exceção ao filtro de tenant: rota pública /track, o tenant sai do codigo (UNIQUE global). Não devolve segredo.
SELECT sqlc.embed(l), t.nome AS nome_escritorio
FROM links_utm l JOIN tenants t ON t.id = l.tenant_id
WHERE l.codigo = $1;

-- name: RegistrarCliqueUtm :exec
INSERT INTO cliques_utm (tenant_id, link_id, ip_hash) VALUES ($1, $2, $3);

-- name: GravarOrigemContato :execrows
-- Primeira origem vence: repetição não altera (0 linhas).
INSERT INTO origens_contato (tenant_id, contato_id, link_id, utm_source, utm_medium, utm_campaign, utm_term, utm_content)
SELECT l.tenant_id, sqlc.arg(contato_id), l.id, l.utm_source, l.utm_medium, l.utm_campaign, l.utm_term, l.utm_content
FROM links_utm l
WHERE l.tenant_id = sqlc.arg(tenant_id) AND l.id = sqlc.arg(link_id)
ON CONFLICT (tenant_id, contato_id) DO NOTHING;

-- name: ContarCliquesUtm :one
SELECT count(*) FROM cliques_utm WHERE tenant_id = $1 AND link_id = $2;
