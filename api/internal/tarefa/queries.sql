-- Spec 045-A. Todas filtram tenant_id. fatal (cenário 3): não concluída e prazo até 48 h à frente ou vencido; prazo é
-- timestamptz, então a comparação com now() vale em qualquer fuso, inclusive São Paulo.

-- name: CriarTarefa :one
-- Cenários 6 e 17: a mesma (origem, chave_origem) devolve a tarefa existente. O DO UPDATE sem mudança existe só para o
-- RETURNING trazer a linha; criada (xmax = 0) separa a nova da repetição (só a nova publica tarefa.criada.v1).
-- Sem cliente, o do contato (spec 050, a tarefa do parecer nasce na pasta); sem audiência, a da testemunha (spec 033).
INSERT INTO tarefas (tenant_id, descricao, responsavel_id, prioridade, prazo, precisa_ajuda, cliente_id, processo_id,
                     audiencia_id, movimentacao_id, origem, motivo, chave_origem, criada_por, tipo, inicio, duracao_min,
                     contato_id, link_reuniao, testemunha_id)
VALUES (@tenant_id, @descricao, sqlc.narg(responsavel_id), @prioridade, sqlc.narg(prazo), @precisa_ajuda,
        coalesce(sqlc.narg(cliente_id)::uuid, (SELECT cc.cliente_id FROM clientes_contatos cc
                                               WHERE cc.tenant_id = @tenant_id AND cc.contato_id = sqlc.narg(contato_id))),
        sqlc.narg(processo_id),
        coalesce(sqlc.narg(audiencia_id)::uuid, (SELECT ta.audiencia_id FROM testemunhas_audiencia ta
                                                 WHERE ta.tenant_id = @tenant_id AND ta.id = sqlc.narg(testemunha_id))),
        sqlc.narg(movimentacao_id), @origem,
        sqlc.narg(motivo), sqlc.narg(chave_origem), sqlc.narg(criada_por), coalesce(sqlc.narg(tipo)::text, 'tarefa'), sqlc.narg(inicio),
        sqlc.narg(duracao_min), sqlc.narg(contato_id), sqlc.narg(link_reuniao), sqlc.narg(testemunha_id))
ON CONFLICT (tenant_id, origem, chave_origem) DO UPDATE SET chave_origem = EXCLUDED.chave_origem
RETURNING id, (xmax = 0)::boolean AS criada;

-- name: BuscarTarefa :one
SELECT t.*, r.nome AS responsavel_nome, c.nome AS concluida_por_nome,
       (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')::boolean AS fatal
FROM tarefas t
LEFT JOIN usuarios r ON r.tenant_id = t.tenant_id AND r.id = t.responsavel_id
LEFT JOIN usuarios c ON c.tenant_id = t.tenant_id AND c.id = t.concluida_por
WHERE t.tenant_id = @tenant_id AND t.id = @id;

-- name: ListarTarefas :many
-- Cenário 4. O total vem da ContarTarefas, com os mesmos filtros: página além do fim não zera o total.
SELECT t.*, r.nome AS responsavel_nome, c.nome AS concluida_por_nome,
       (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')::boolean AS fatal
FROM tarefas t
LEFT JOIN usuarios r ON r.tenant_id = t.tenant_id AND r.id = t.responsavel_id
LEFT JOIN usuarios c ON c.tenant_id = t.tenant_id AND c.id = t.concluida_por
WHERE t.tenant_id = @tenant_id
  AND (sqlc.narg(responsavel_id)::uuid IS NULL OR t.responsavel_id = sqlc.narg(responsavel_id))
  AND (sqlc.narg(status)::text IS NULL OR t.status = sqlc.narg(status))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR t.cliente_id = sqlc.narg(cliente_id))
  AND (sqlc.narg(processo_id)::uuid IS NULL OR t.processo_id = sqlc.narg(processo_id))
  AND (sqlc.narg(audiencia_id)::uuid IS NULL OR t.audiencia_id = sqlc.narg(audiencia_id))
  AND (sqlc.narg(fatal)::boolean IS NULL
       OR sqlc.narg(fatal) = (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours'))
  AND (sqlc.narg(tipo)::text IS NULL OR t.tipo = sqlc.narg(tipo))
  AND (sqlc.narg(de)::timestamptz IS NULL OR t.inicio >= sqlc.narg(de))
  AND (sqlc.narg(ate)::timestamptz IS NULL OR t.inicio < sqlc.narg(ate))
ORDER BY (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours') DESC,
         t.prazo ASC NULLS LAST, t.criada_em DESC, t.id
LIMIT @limite OFFSET @deslocamento;

-- name: ContarTarefas :one
SELECT count(*) FROM tarefas t
WHERE t.tenant_id = @tenant_id
  AND (sqlc.narg(responsavel_id)::uuid IS NULL OR t.responsavel_id = sqlc.narg(responsavel_id))
  AND (sqlc.narg(status)::text IS NULL OR t.status = sqlc.narg(status))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR t.cliente_id = sqlc.narg(cliente_id))
  AND (sqlc.narg(processo_id)::uuid IS NULL OR t.processo_id = sqlc.narg(processo_id))
  AND (sqlc.narg(audiencia_id)::uuid IS NULL OR t.audiencia_id = sqlc.narg(audiencia_id))
  AND (sqlc.narg(fatal)::boolean IS NULL
       OR sqlc.narg(fatal) = (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours'))
  AND (sqlc.narg(tipo)::text IS NULL OR t.tipo = sqlc.narg(tipo))
  AND (sqlc.narg(de)::timestamptz IS NULL OR t.inicio >= sqlc.narg(de))
  AND (sqlc.narg(ate)::timestamptz IS NULL OR t.inicio < sqlc.narg(ate));

-- name: EditarTarefa :one
-- Campo nulo = não muda. Responsável e prazo aceitam null explícito: mudar_* = true grava o valor, mesmo nulo.
-- responsavel_anterior vem da linha travada (FOR UPDATE) para o caso de uso decidir o tarefa.atribuida.v1.
UPDATE tarefas t SET
    descricao      = coalesce(sqlc.narg(descricao), t.descricao),
    prioridade     = coalesce(sqlc.narg(prioridade), t.prioridade),
    precisa_ajuda  = coalesce(sqlc.narg(precisa_ajuda), t.precisa_ajuda),
    responsavel_id = CASE WHEN @mudar_responsavel::boolean THEN sqlc.narg(responsavel_id) ELSE t.responsavel_id END,
    prazo          = CASE WHEN @mudar_prazo::boolean THEN sqlc.narg(prazo) ELSE t.prazo END,
    tipo           = coalesce(sqlc.narg(tipo), t.tipo),
    -- Spec 051, decisão 2: início novo numa tarefa sem duração ganha a duração padrão do caso de uso (duracaoPadrao, como no POST).
    duracao_min    = coalesce(sqlc.narg(duracao_min), t.duracao_min,
                              CASE WHEN sqlc.narg(inicio)::timestamptz IS NOT NULL THEN @duracao_padrao::int END),
    inicio         = CASE WHEN @mudar_inicio::boolean THEN sqlc.narg(inicio) ELSE t.inicio END,
    contato_id     = CASE WHEN @mudar_contato::boolean THEN sqlc.narg(contato_id) ELSE t.contato_id END,
    link_reuniao   = CASE WHEN @mudar_link::boolean THEN sqlc.narg(link_reuniao) ELSE t.link_reuniao END,
    atualizada_em  = now()
FROM (SELECT a.tenant_id, a.id, a.responsavel_id FROM tarefas a
      WHERE a.tenant_id = @tenant_id AND a.id = @id FOR UPDATE) antes
WHERE t.tenant_id = antes.tenant_id AND t.id = antes.id
RETURNING t.id, antes.responsavel_id AS responsavel_anterior, t.responsavel_id;

-- name: MudarStatus :one
-- Cenário 2: concluir grava quem e quando; sair de concluída limpa. Mesmo status ou concluída → em_andamento não
-- casa e não devolve linha (sem linha: o caso de uso distingue "não existe" de "não mudou" com BuscarTarefa).
UPDATE tarefas SET
    status        = @status,
    concluida_por = CASE WHEN @status = 'concluida' THEN sqlc.narg(usuario_id)::uuid END,
    concluida_em  = CASE WHEN @status = 'concluida' THEN now() END,
    atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND status <> @status
  AND NOT (status = 'concluida' AND @status = 'em_andamento')
RETURNING id, status;

-- name: ApagarTarefa :execrows
DELETE FROM tarefas WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarObservacoes :many
SELECT o.id, o.texto, o.autor_id, a.nome AS autor_nome, o.criada_em
FROM tarefas_observacoes o
LEFT JOIN usuarios a ON a.tenant_id = o.tenant_id AND a.id = o.autor_id
WHERE o.tenant_id = @tenant_id AND o.tarefa_id = @tarefa_id
ORDER BY o.criada_em, o.id
LIMIT 100;

-- name: CriarObservacao :one
-- Tarefa de outro tenant falha na FK composta (23503).
WITH nova AS (
    INSERT INTO tarefas_observacoes (tenant_id, tarefa_id, autor_id, texto)
    VALUES (@tenant_id, @tarefa_id, sqlc.narg(autor_id), @texto)
    RETURNING id, tenant_id, texto, autor_id, criada_em
)
SELECT nova.id, nova.texto, nova.autor_id, a.nome AS autor_nome, nova.criada_em
FROM nova
LEFT JOIN usuarios a ON a.tenant_id = nova.tenant_id AND a.id = nova.autor_id;

-- Spec 045-B/C: o que os agentes fazem com as tarefas deles.

-- name: TravarChave :exec
-- A mesma chave pode vir de dois agentes ao mesmo tempo (prazo criado, prazo vencendo, R2 aprovada): a trava da
-- transação serializa a conferência e a gravação daquele fato no tenant.
-- A chave da trava vem do Go já com o tenant (tenant|chave).
SELECT pg_advisory_xact_lock(hashtextextended(@trava::text, 0));

-- name: TarefaDoAgentePorChave :one
-- O fato já tem tarefa de algum agente (a chave é do fato, não da origem): não cria outra.
SELECT id FROM tarefas
WHERE tenant_id = @tenant_id AND chave_origem = @chave AND origem <> 'pessoa'
ORDER BY criada_em, id
LIMIT 1;

-- name: AbertaDoAgentePorPrefixo :one
-- Item 13: uma tarefa por processo parado enquanto aberta; a chave começa por parado:<processo>.
SELECT EXISTS (SELECT 1 FROM tarefas
               WHERE tenant_id = @tenant_id AND origem <> 'pessoa' AND status <> 'concluida'
                 AND starts_with(chave_origem, @prefixo::text))::boolean;

-- name: SubirPrioridade :execrows
-- Item 14: só a pendente (em andamento já tem quem cuide; concluída fica) e só para cima.
UPDATE tarefas SET prioridade = @prioridade, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND status = 'pendente'
  AND array_position(ARRAY['baixa', 'media', 'alta', 'urgente'], prioridade)
    < array_position(ARRAY['baixa', 'media', 'alta', 'urgente'], @prioridade::text);

-- name: MarcarCobrancaFatal :many
-- Item 11, job diário entre escritórios (exceção declarada: só ids, descrição e nome do responsável, para o aviso).
-- Marca e devolve numa vez só as fatais não cobradas hoje; rodar na transação que abre os avisos (retry seguro).
-- atualizada_em fica: a cobrança não é "mexer" na tarefa.
UPDATE tarefas t SET cobrada_em = @hoje::date
WHERE t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours'
  AND (t.cobrada_em IS NULL OR t.cobrada_em < @hoje::date)
RETURNING t.tenant_id, t.id, t.descricao, t.prazo,
          COALESCE((SELECT u.nome FROM usuarios u WHERE u.tenant_id = t.tenant_id AND u.id = t.responsavel_id), '')::text
              AS responsavel_nome;

-- name: MarcarEscalada :many
-- Item 11: urgente que ninguém mexeu em 24 h avisa o admin, uma vez por dia.
UPDATE tarefas t SET escalada_em = @hoje::date
WHERE t.status <> 'concluida' AND t.prioridade = 'urgente' AND t.atualizada_em <= now() - interval '24 hours'
  AND (t.escalada_em IS NULL OR t.escalada_em < @hoje::date)
RETURNING t.tenant_id, t.id, t.descricao;

-- Spec 049-B, item 12: concluídas no intervalo [de, ate) por quem concluiu.

-- name: ConcluidasPorPessoa :many
SELECT concluida_por::uuid AS usuario_id, count(*) AS total
FROM tarefas
WHERE tenant_id = sqlc.arg(tenant_id) AND status = 'concluida' AND concluida_por IS NOT NULL
  AND (sqlc.narg(usuario_id)::uuid IS NULL OR concluida_por = sqlc.narg(usuario_id)::uuid)
  AND concluida_em >= sqlc.arg(de)::timestamptz AND concluida_em < sqlc.arg(ate)::timestamptz
GROUP BY concluida_por
ORDER BY total DESC, concluida_por;

-- Spec 049-B, paridade com o NM ONE (PainelJuridico.tsx:63, useTarefas): as tarefas que o painel conta, do
-- responsável ou de todos (responsavel nulo, admin). Mais novas primeiro.

-- name: TarefasDoPainel :many
SELECT id, descricao, prazo, status, responsavel_id, concluida_em
FROM tarefas
WHERE tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(responsavel_id)::uuid IS NULL OR responsavel_id = sqlc.narg(responsavel_id)::uuid)
ORDER BY criada_em DESC, id DESC;

-- Spec 051-A, decisão 3: os números da agenda. As janelas [hoje_de, hoje_ate) e [semana_de, semana_ate) vêm do Go
-- no fuso de São Paulo. Atrasada: não concluída com prazo (ou, sem prazo, o início) já passado.

-- name: NumerosDaAgenda :one
SELECT
    count(*) FILTER (WHERE inicio >= sqlc.arg(hoje_de)::timestamptz AND inicio < sqlc.arg(hoje_ate)::timestamptz)
        AS hoje,
    count(*) FILTER (WHERE tipo = 'reuniao' AND inicio >= sqlc.arg(semana_de)::timestamptz
                       AND inicio < sqlc.arg(semana_ate)::timestamptz) AS reunioes_semana,
    count(*) FILTER (WHERE status <> 'concluida' AND coalesce(prazo, inicio) < now()) AS atrasadas
FROM tarefas
WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ProximaReuniao :one
SELECT id, descricao, inicio::timestamptz AS inicio
FROM tarefas
WHERE tenant_id = @tenant_id AND tipo = 'reuniao' AND status <> 'concluida' AND inicio >= now()
ORDER BY inicio, id
LIMIT 1;
