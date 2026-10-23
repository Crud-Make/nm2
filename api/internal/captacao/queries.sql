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
