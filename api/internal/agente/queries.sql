-- name: GarantirPapeis :execrows
-- Cada papel que ainda não existe nasce desligado, com a versão 1 publicada (spec 018, cenário 26); o que já existe
-- fica como está. papeis: [{"papel", "instrucoes", "palavras": [...]}]. Devolve quantos papéis nasceram agora.
-- Os ids saem antes para o agente já nascer apontando a versão (a FK confere no fim do comando).
WITH novos AS MATERIALIZED (
    SELECT e.item ->> 'papel' AS papel, uuidv7() AS agente_id, uuidv7() AS versao_id,
           e.item ->> 'instrucoes' AS instrucoes,
           ARRAY(SELECT jsonb_array_elements_text(COALESCE(e.item -> 'palavras', '[]'))) AS palavras
    FROM jsonb_array_elements(sqlc.arg(papeis)::jsonb) AS e (item)
), criados AS (
    INSERT INTO agentes (id, tenant_id, papel, versao_publicada_id)
    SELECT n.agente_id, sqlc.arg(tenant_id)::uuid, n.papel, n.versao_id FROM novos n
    ON CONFLICT (tenant_id, papel) DO NOTHING
    RETURNING id, papel
)
INSERT INTO versoes_agente (id, tenant_id, agente_id, numero, status, instrucoes, palavras_passagem, publicada_em)
SELECT n.versao_id, sqlc.arg(tenant_id)::uuid, c.id, 1, 'publicada', n.instrucoes, n.palavras, now()
FROM criados c
JOIN novos n ON n.agente_id = c.id;

-- name: ListarPapeis :many
SELECT a.papel, a.ligado, v.numero AS versao_publicada
FROM agentes a
JOIN versoes_agente v ON v.tenant_id = a.tenant_id AND v.id = a.versao_publicada_id
WHERE a.tenant_id = sqlc.arg(tenant_id)
ORDER BY a.papel;

-- name: MudarLigado :one
-- Sem linha de volta: o papel não existe no tenant. mudou vem do valor de antes, para o evento sair só quando trocou.
WITH antes AS (
    SELECT x.id, x.ligado FROM agentes x
    WHERE x.tenant_id = sqlc.arg(tenant_id) AND x.papel = sqlc.arg(papel)
    FOR UPDATE
)
UPDATE agentes a SET ligado = sqlc.arg(ligado)
FROM antes
WHERE a.id = antes.id
RETURNING a.ligado, (antes.ligado <> a.ligado)::bool AS mudou;

-- name: LerPapelParaTurno :one
-- O que o turno usa: se está ligado e a versão publicada. Sem linha de volta: o papel não existe no tenant.
SELECT a.ligado, v.id AS versao_id, v.numero AS versao, v.instrucoes, v.palavras_passagem
FROM agentes a
JOIN versoes_agente v ON v.tenant_id = a.tenant_id AND v.id = a.versao_publicada_id
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.papel = sqlc.arg(papel);

-- name: AbrirTurno :one
-- Turno ainda aberto do mesmo gatilho volta com o mesmo id: a nova tentativa do job retoma (cenário 12).
-- Sem linha de volta (pgx.ErrNoRows): o gatilho já tem turno fechado, ou seja, já foi respondido.
INSERT INTO turnos_agente (tenant_id, conversa_id, mensagem_gatilho_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(conversa_id), sqlc.arg(mensagem_gatilho_id))
ON CONFLICT (tenant_id, mensagem_gatilho_id) DO UPDATE SET iniciado_em = turnos_agente.iniciado_em
    WHERE turnos_agente.terminado_em IS NULL
RETURNING id;

-- name: FecharTurno :execrows
-- Fecha uma vez só: 0 linhas = já fechado ou não é do tenant.
UPDATE turnos_agente
SET resultado      = sqlc.arg(resultado)::text,
    motivo         = sqlc.arg(motivo),
    vetos          = sqlc.arg(vetos),
    ferramentas    = sqlc.arg(ferramentas),
    modelo         = sqlc.arg(modelo),
    tokens_entrada = sqlc.arg(tokens_entrada),
    tokens_saida   = sqlc.arg(tokens_saida),
    custo_centavos = sqlc.arg(custo_centavos)::float8,
    terminado_em   = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND terminado_em IS NULL;

-- name: TravarConversa :one
-- Um turno por conversa (cenário 4). Trava de sessão, não de transação: o turno chama o modelo sem transação aberta.
-- Quem travou destrava na mesma conexão (DestravarConversa). O id da conversa é único entre tenants.
SELECT pg_try_advisory_lock(hashtextextended('agente.turno:' || sqlc.arg(conversa_id)::uuid::text, 0))::bool AS travou;

-- name: DestravarConversa :exec
SELECT pg_advisory_unlock(hashtextextended('agente.turno:' || sqlc.arg(conversa_id)::uuid::text, 0));
