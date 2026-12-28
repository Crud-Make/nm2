-- name: ListarRegras :many
-- O nome de quem alterou vem do módulo usuario, em lote.
SELECT id, nome, gatilho, config_gatilho, condicoes, acoes, ativa, alterada_por, alterada_em, alvo_tipo, escopo
FROM regras_automacao
WHERE tenant_id = sqlc.arg(tenant_id)
ORDER BY criada_em, id;

-- name: Regra :one
SELECT id, nome, gatilho, config_gatilho, condicoes, acoes, ativa, alterada_por, alterada_em, alvo_tipo, escopo
FROM regras_automacao
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: CriarRegra :one
-- Nasce pausada (item 1). Sem alvo ou escopo, valem os da coluna (conversa, '{}').
INSERT INTO regras_automacao (tenant_id, nome, gatilho, config_gatilho, condicoes, acoes, alterada_por, alvo_tipo, escopo)
VALUES (sqlc.arg(tenant_id), sqlc.arg(nome), sqlc.arg(gatilho), sqlc.arg(config_gatilho), sqlc.arg(condicoes),
        sqlc.arg(acoes), sqlc.arg(alterada_por), COALESCE(sqlc.narg(alvo_tipo)::text, 'conversa'),
        COALESCE(sqlc.narg(escopo)::jsonb, '{}'))
RETURNING id;

-- name: AlterarRegra :execrows
-- Sem alvo ou escopo, voltam os da coluna (conversa, '{}').
UPDATE regras_automacao
SET nome = sqlc.arg(nome), gatilho = sqlc.arg(gatilho), config_gatilho = sqlc.arg(config_gatilho),
    condicoes = sqlc.arg(condicoes), acoes = sqlc.arg(acoes), alterada_por = sqlc.arg(alterada_por), alterada_em = now(),
    alvo_tipo = COALESCE(sqlc.narg(alvo_tipo)::text, 'conversa'), escopo = COALESCE(sqlc.narg(escopo)::jsonb, '{}')
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: MudarAtivaRegra :execrows
-- Ligar e pausar; repetir o mesmo estado não mexe em quem alterou nem em desde quando está ligada.
UPDATE regras_automacao
SET ativa = sqlc.arg(ativa), alterada_por = sqlc.arg(alterada_por), alterada_em = now(),
    ligada_em = CASE WHEN sqlc.arg(ativa) THEN now() ELSE ligada_em END
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND ativa <> sqlc.arg(ativa);

-- name: ApagarRegra :execrows
DELETE FROM regras_automacao WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: DuplicarRegra :one
-- A cópia nasce pausada, com o nome que o caso de uso der.
INSERT INTO regras_automacao (tenant_id, nome, gatilho, config_gatilho, condicoes, acoes, alterada_por, alvo_tipo, escopo)
SELECT o.tenant_id, sqlc.arg(nome), o.gatilho, o.config_gatilho, o.condicoes, o.acoes, sqlc.arg(alterada_por), o.alvo_tipo, o.escopo
FROM regras_automacao o
WHERE o.tenant_id = sqlc.arg(tenant_id) AND o.id = sqlc.arg(id)
RETURNING id;

-- name: RegrasAtivasPorGatilho :many
SELECT id, nome, config_gatilho, condicoes, acoes, escopo
FROM regras_automacao
WHERE tenant_id = sqlc.arg(tenant_id) AND gatilho = sqlc.arg(gatilho) AND ativa
ORDER BY criada_em, id;

-- name: RegrasSemRespostaAtivas :many
-- Exceção ao filtro de tenant: lista do job da varredura, de todos os escritórios, por cursor (sem teto, item 5).
SELECT id, tenant_id, config_gatilho, condicoes, ligada_em
FROM regras_automacao
WHERE gatilho = 'sem_resposta' AND ativa AND id > sqlc.arg(depois_de)::uuid
ORDER BY id
LIMIT 100;

-- name: RegistrarDisparosTempo :many
-- Uma página de candidatas de uma vez (os dois arrays têm o mesmo tamanho e andam juntos); volta só o que ainda não tinha disparado nesta âncora (item 5).
INSERT INTO disparos_tempo (tenant_id, regra_id, conversa_id, ancora)
SELECT sqlc.arg(tenant_id), sqlc.arg(regra_id), unnest(sqlc.arg(conversa_ids)::uuid[]), unnest(sqlc.arg(ancoras)::timestamptz[])
ON CONFLICT (regra_id, conversa_id, ancora) DO NOTHING
RETURNING conversa_id;

-- name: InserirExecucoesDaRegra :many
-- Várias execuções da mesma regra numa página; as já gravadas (mesma chave) não voltam (item 12).
INSERT INTO execucoes_automacao (tenant_id, regra_id, chave_evento, conversa_id)
SELECT sqlc.arg(tenant_id), sqlc.arg(regra_id), unnest(sqlc.arg(chaves)::text[]), unnest(sqlc.arg(conversa_ids)::uuid[])
ON CONFLICT (regra_id, chave_evento) DO NOTHING
RETURNING id;

-- name: InserirExecucao :one
-- Sem linha (pgx.ErrNoRows): o evento já foi executado por esta regra (item 12).
INSERT INTO execucoes_automacao (tenant_id, regra_id, chave_evento, conversa_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(regra_id), sqlc.arg(chave_evento), sqlc.narg(conversa_id))
ON CONFLICT (regra_id, chave_evento) DO NOTHING
RETURNING id;

-- name: InserirExecucaoTarefa :one
-- Execução de regra de tarefa (spec 055-E1); sem linha: o evento já foi executado por esta regra.
INSERT INTO execucoes_automacao (tenant_id, regra_id, chave_evento, alvo_tipo, tarefa_id, fonte)
VALUES (sqlc.arg(tenant_id), sqlc.arg(regra_id), sqlc.arg(chave_evento), 'tarefa', sqlc.arg(tarefa_id), sqlc.arg(fonte))
ON CONFLICT (regra_id, chave_evento) DO NOTHING
RETURNING id;

-- name: Execucao :one
SELECT id, regra_id, chave_evento, conversa_id, resultado, acoes, aguardar_ate, tentativas, alvo_tipo, tarefa_id, fonte
FROM execucoes_automacao WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: AtualizarExecucao :execrows
-- Execução concluída (sucesso, parcial, falhou, pulada) não volta atrás.
UPDATE execucoes_automacao
SET resultado = sqlc.arg(resultado), acoes = sqlc.arg(acoes), aguardar_ate = sqlc.narg(aguardar_ate),
    tentativas = tentativas + 1, atualizada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND resultado IN ('em_andamento', 'aguardando_horario');

-- name: ListarExecucoes :many
-- Em andamento não aparece: a Atividade mostra só o que tem resultado. Página de 50; a 51ª diz que há mais.
SELECT e.id, e.regra_id, r.nome AS regra_nome, e.conversa_id, e.resultado, e.acoes, e.aguardar_ate, e.criada_em,
       e.alvo_tipo, e.tarefa_id
FROM execucoes_automacao e
JOIN regras_automacao r ON r.tenant_id = e.tenant_id AND r.id = e.regra_id
WHERE e.tenant_id = sqlc.arg(tenant_id)
  AND e.resultado <> 'em_andamento'
  AND (sqlc.narg(regra_id)::uuid IS NULL OR e.regra_id = sqlc.narg(regra_id)::uuid)
  AND (sqlc.narg(resultado)::text IS NULL OR e.resultado = sqlc.narg(resultado)::text)
  AND (sqlc.narg(cursor_em)::timestamptz IS NULL
       OR (e.criada_em, e.id) < (sqlc.narg(cursor_em)::timestamptz, sqlc.narg(cursor_id)::uuid))
ORDER BY e.criada_em DESC, e.id DESC
LIMIT 51;

-- name: ExecucoesAguardandoVencidas :many
-- Exceção ao filtro de tenant: lista do job que retoma o que esperava o horário de envio (item 10).
SELECT id, tenant_id, regra_id
FROM execucoes_automacao
WHERE resultado = 'aguardando_horario' AND aguardar_ate <= now()
ORDER BY aguardar_ate
LIMIT 100;

-- name: LimparExecucoesAntigas :execrows
-- Exceção ao filtro de tenant: limpeza de 90 dias, em lotes pelo id (uuidv7 cresce com o tempo); repetir até 0.
DELETE FROM execucoes_automacao
WHERE id IN (SELECT x.id FROM execucoes_automacao x WHERE x.id < uuidv7(- interval '90 days') ORDER BY x.id LIMIT 1000);

-- name: ExisteRegraAtiva :one
-- Quem emite o evento só enfileira o job se alguma regra ligada assina o gatilho.
SELECT EXISTS (SELECT 1 FROM regras_automacao
               WHERE tenant_id = sqlc.arg(tenant_id) AND gatilho = sqlc.arg(gatilho) AND ativa);

-- name: AvisarAutomacaoAlterada :exec
SELECT pg_notify('conversas', json_build_object(
           'tenantId', sqlc.arg(tenant_id)::uuid, 'automacaoId', sqlc.arg(automacao_id)::uuid,
           'tipo', 'automacao.alterada.v1')::text);
