-- Spec 045-A. Todas filtram tenant_id. fatal (cenário 3): não concluída e prazo até 48 h à frente ou vencido; prazo é
-- timestamptz, então a comparação com now() vale em qualquer fuso, inclusive São Paulo.

-- name: CriarTarefa :one
-- Cenários 6 e 17: a mesma (origem, chave_origem) devolve a tarefa existente. O DO UPDATE sem mudança existe só para o
-- RETURNING trazer a linha; criada (xmax = 0) separa a nova da repetição (só a nova publica tarefa.criada.v1).
-- Sem cliente, o do contato (spec 050, a tarefa do parecer nasce na pasta); sem audiência, a da testemunha (spec 033).
-- Sem um nem outro, o da tarefa de cima, como na importação (spec 100, item 1.4): é o cliente que diz quem pode ler a subtarefa.
-- Spec 055-B: lista, status, pai, tipo do tenant e os campos do ClickNM (prazo_com_hora sem valor = true).
INSERT INTO tarefas (tenant_id, descricao, responsavel_id, prioridade, prazo, precisa_ajuda, cliente_id, processo_id,
                     audiencia_id, movimentacao_id, origem, motivo, chave_origem, criada_por, tipo, inicio, duracao_min,
                     contato_id, link_reuniao, testemunha_id, lista_id, status_id, tarefa_pai_id, tipo_id,
                     descricao_rica, prazo_com_hora, estimativa_min, pontos, ordem, recorrencia)
VALUES (@tenant_id, @descricao, sqlc.narg(responsavel_id), @prioridade, sqlc.narg(prazo), @precisa_ajuda,
        coalesce(sqlc.narg(cliente_id)::uuid, (SELECT cc.cliente_id FROM clientes_contatos cc
                                               WHERE cc.tenant_id = @tenant_id AND cc.contato_id = sqlc.narg(contato_id)),
                 (SELECT p.cliente_id FROM tarefas p WHERE p.tenant_id = @tenant_id AND p.id = sqlc.narg(tarefa_pai_id))),
        sqlc.narg(processo_id),
        coalesce(sqlc.narg(audiencia_id)::uuid, (SELECT ta.audiencia_id FROM testemunhas_audiencia ta
                                                 WHERE ta.tenant_id = @tenant_id AND ta.id = sqlc.narg(testemunha_id))),
        sqlc.narg(movimentacao_id), @origem,
        sqlc.narg(motivo), sqlc.narg(chave_origem), sqlc.narg(criada_por), coalesce(sqlc.narg(tipo)::text, 'tarefa'), sqlc.narg(inicio),
        sqlc.narg(duracao_min), sqlc.narg(contato_id), sqlc.narg(link_reuniao), sqlc.narg(testemunha_id),
        sqlc.narg(lista_id), sqlc.narg(status_id), sqlc.narg(tarefa_pai_id), sqlc.narg(tipo_id), sqlc.narg(descricao_rica),
        coalesce(sqlc.narg(prazo_com_hora)::boolean, true), sqlc.narg(estimativa_min), sqlc.narg(pontos), sqlc.narg(ordem),
        sqlc.narg(recorrencia))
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
  AND (sqlc.narg(contato_id)::uuid IS NULL OR t.contato_id = sqlc.narg(contato_id))
  AND (sqlc.narg(processo_id)::uuid IS NULL OR t.processo_id = sqlc.narg(processo_id))
  AND (sqlc.narg(audiencia_id)::uuid IS NULL OR t.audiencia_id = sqlc.narg(audiencia_id))
  AND (sqlc.narg(fatal)::boolean IS NULL
       OR sqlc.narg(fatal) = (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours'))
  AND (sqlc.narg(tipo)::text IS NULL OR t.tipo = sqlc.narg(tipo))
  AND (sqlc.narg(de)::timestamptz IS NULL OR t.inicio >= sqlc.narg(de))
  AND (sqlc.narg(ate)::timestamptz IS NULL OR t.inicio < sqlc.narg(ate))
  -- Spec 055-B: tarefa de espaço privado só para membros ou quem vê todos (admin e gestor, decidido no Go).
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
ORDER BY (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours') DESC,
         t.prazo ASC NULLS LAST, t.criada_em DESC, t.id
LIMIT @limite OFFSET @deslocamento;

-- name: ContarTarefas :one
SELECT count(*) FROM tarefas t
WHERE t.tenant_id = @tenant_id
  AND (sqlc.narg(responsavel_id)::uuid IS NULL OR t.responsavel_id = sqlc.narg(responsavel_id))
  AND (sqlc.narg(status)::text IS NULL OR t.status = sqlc.narg(status))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR t.cliente_id = sqlc.narg(cliente_id))
  AND (sqlc.narg(contato_id)::uuid IS NULL OR t.contato_id = sqlc.narg(contato_id))
  AND (sqlc.narg(processo_id)::uuid IS NULL OR t.processo_id = sqlc.narg(processo_id))
  AND (sqlc.narg(audiencia_id)::uuid IS NULL OR t.audiencia_id = sqlc.narg(audiencia_id))
  AND (sqlc.narg(fatal)::boolean IS NULL
       OR sqlc.narg(fatal) = (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours'))
  AND (sqlc.narg(tipo)::text IS NULL OR t.tipo = sqlc.narg(tipo))
  AND (sqlc.narg(de)::timestamptz IS NULL OR t.inicio >= sqlc.narg(de))
  AND (sqlc.narg(ate)::timestamptz IS NULL OR t.inicio < sqlc.narg(ate))
  -- Spec 055-B: tarefa de espaço privado só para membros ou quem vê todos (admin e gestor, decidido no Go).
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)));

-- name: EditarTarefa :one
-- Campo nulo = não muda. Responsável e prazo aceitam null explícito: mudar_* = true grava o valor, mesmo nulo.
-- responsavel_anterior vem da linha travada (FOR UPDATE) para o caso de uso decidir o tarefa.atribuida.v1.
-- Spec 055-B: os campos do ClickNM seguem a mesma regra (nulo = não muda; mudar_* grava, mesmo nulo).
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
    tarefa_pai_id  = CASE WHEN @mudar_pai::boolean THEN sqlc.narg(tarefa_pai_id) ELSE t.tarefa_pai_id END,
    tipo_id        = CASE WHEN @mudar_tipo_id::boolean THEN sqlc.narg(tipo_id) ELSE t.tipo_id END,
    descricao_rica = CASE WHEN @mudar_descricao_rica::boolean THEN sqlc.narg(descricao_rica) ELSE t.descricao_rica END,
    prazo_com_hora = coalesce(sqlc.narg(prazo_com_hora), t.prazo_com_hora),
    estimativa_min = CASE WHEN @mudar_estimativa::boolean THEN sqlc.narg(estimativa_min) ELSE t.estimativa_min END,
    pontos         = CASE WHEN @mudar_pontos::boolean THEN sqlc.narg(pontos) ELSE t.pontos END,
    ordem          = coalesce(sqlc.narg(ordem), t.ordem),
    recorrencia    = CASE WHEN @mudar_recorrencia::boolean THEN sqlc.narg(recorrencia) ELSE t.recorrencia END,
    arquivada_em   = CASE WHEN @mudar_arquivada::boolean
                          THEN CASE WHEN @arquivada::boolean THEN coalesce(t.arquivada_em, now()) END
                          ELSE t.arquivada_em END,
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
-- As subtarefas vão junto (cascade), menos a de espaço privado que quem apaga não vê: essa só perde a mãe e segura o que
-- está debaixo dela. A descida para nela, como o cascade: abaixo dela ninguém perde a mãe.
WITH RECURSIVE abaixo (id, fica) AS (
    SELECT @id::uuid, false
    UNION
    SELECT f.id, NOT @ve_privado::boolean AND EXISTS (
        SELECT 1 FROM listas l
        JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id AND e.privado
        WHERE l.tenant_id = f.tenant_id AND l.id = f.lista_id
          AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                          WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id::uuid))
    FROM tarefas f JOIN abaixo a ON f.tarefa_pai_id = a.id AND NOT a.fica
    WHERE f.tenant_id = @tenant_id
), soltas AS (
    UPDATE tarefas s SET tarefa_pai_id = NULL
    FROM abaixo a WHERE s.tenant_id = @tenant_id AND s.id = a.id AND a.fica
)
DELETE FROM tarefas WHERE tarefas.tenant_id = @tenant_id AND tarefas.id = @id;

-- Spec 055-B: as observações da 045 leem e gravam os comentários (tarefas_observacoes fica parada).

-- name: ListarObservacoes :many
SELECT o.id, o.texto, o.autor_id, a.nome AS autor_nome, o.criado_em AS criada_em
FROM tarefas_comentarios o
LEFT JOIN usuarios a ON a.tenant_id = o.tenant_id AND a.id = o.autor_id
WHERE o.tenant_id = @tenant_id AND o.tarefa_id = @tarefa_id
ORDER BY o.criado_em, o.id
LIMIT 100;

-- name: CriarObservacao :one
-- Tarefa de outro tenant falha na FK composta (23503).
WITH nova AS (
    INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto)
    VALUES (@tenant_id, @tarefa_id, sqlc.narg(autor_id), @texto)
    RETURNING id, tenant_id, texto, autor_id, criado_em AS criada_em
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
-- atualizada_em fica: a cobrança não é "mexer" na tarefa. privada: de espaço privado, o aviso sai sem nome nenhum.
-- Spec 055-L1: arquivada, de lista na lixeira e de status do grupo fechado não cobram (tarefa apagada é DELETE). Os
-- responsáveis são o principal mais os da tarefas_responsaveis, o principal primeiro; o aviso da tarefa nomeia todos,
-- então a marca do dia por tarefa já dá uma cobrança por pessoa por dia.
UPDATE tarefas t SET cobrada_em = @hoje::date
WHERE t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours'
  AND (t.cobrada_em IS NULL OR t.cobrada_em < @hoje::date)
  AND t.arquivada_em IS NULL
  AND NOT EXISTS (SELECT 1 FROM listas l WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND l.apagado_em IS NOT NULL)
  AND NOT EXISTS (SELECT 1 FROM status_tarefa s WHERE s.tenant_id = t.tenant_id AND s.id = t.status_id AND s.grupo = 'fechado')
RETURNING t.tenant_id, t.id, t.descricao, t.prazo,
          COALESCE((SELECT string_agg(u.nome, ', ' ORDER BY u.id IS DISTINCT FROM t.responsavel_id, u.nome, u.id)
                    FROM usuarios u
                    WHERE u.tenant_id = t.tenant_id
                      AND (u.id = t.responsavel_id
                           OR u.id IN (SELECT r.usuario_id FROM tarefas_responsaveis r
                                       WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id))), '')::text
              AS responsavel_nome,
          (SELECT count(*) FROM usuarios u
           WHERE u.tenant_id = t.tenant_id
             AND (u.id = t.responsavel_id
                  OR u.id IN (SELECT r.usuario_id FROM tarefas_responsaveis r
                              WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id))) AS responsaveis,
          EXISTS (SELECT 1 FROM listas l
                  JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                  WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado)::boolean AS privada;

-- name: MarcarEscalada :many
-- Item 11: urgente que ninguém mexeu em 24 h avisa o admin, uma vez por dia.
UPDATE tarefas t SET escalada_em = @hoje::date
WHERE t.status <> 'concluida' AND t.prioridade = 'urgente' AND t.atualizada_em <= now() - interval '24 hours'
  AND (t.escalada_em IS NULL OR t.escalada_em < @hoje::date)
  AND t.arquivada_em IS NULL
  AND NOT EXISTS (SELECT 1 FROM listas l WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND l.apagado_em IS NOT NULL)
  AND NOT EXISTS (SELECT 1 FROM status_tarefa s WHERE s.tenant_id = t.tenant_id AND s.id = t.status_id AND s.grupo = 'fechado')
RETURNING t.tenant_id, t.id, t.descricao,
          EXISTS (SELECT 1 FROM listas l
                  JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                  WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado)::boolean AS privada;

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
-- no fuso de São Paulo. Atrasada: não concluída com prazo (ou, sem prazo, o início) já passado. Só conta o que a
-- pessoa vê: a regra do espaço privado da ListarTarefas, aqui, na ProximaReuniao e na TarefasAtrasadas.

-- name: NumerosDaAgenda :one
SELECT
    count(*) FILTER (WHERE inicio >= sqlc.arg(hoje_de)::timestamptz AND inicio < sqlc.arg(hoje_ate)::timestamptz)
        AS hoje,
    count(*) FILTER (WHERE tipo = 'reuniao' AND inicio >= sqlc.arg(semana_de)::timestamptz
                       AND inicio < sqlc.arg(semana_ate)::timestamptz) AS reunioes_semana,
    count(*) FILTER (WHERE status <> 'concluida' AND coalesce(prazo, inicio) < now()) AS atrasadas
FROM tarefas t
WHERE t.tenant_id = sqlc.arg(tenant_id)
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)));

-- name: ProximaReuniao :one
SELECT t.id, t.descricao, t.inicio::timestamptz AS inicio
FROM tarefas t
WHERE t.tenant_id = @tenant_id AND t.tipo = 'reuniao' AND t.status <> 'concluida' AND t.inicio >= now()
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
ORDER BY t.inicio, t.id
LIMIT 1;

-- name: TarefasAtrasadas :many
-- Situação do escritório do Caco (spec 078), a mais vencida primeiro; sem usuário e sem ve_privado (a rodada), só o
-- que é aberto a todos.
SELECT t.id, t.descricao, t.responsavel_id, coalesce(t.prazo, t.inicio)::timestamptz AS vencida
FROM tarefas t
WHERE t.tenant_id = @tenant_id AND t.status <> 'concluida' AND t.arquivada_em IS NULL AND coalesce(t.prazo, t.inicio) < now()
  AND NOT EXISTS (SELECT 1 FROM listas l WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND l.apagado_em IS NOT NULL)
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
ORDER BY coalesce(t.prazo, t.inicio)
LIMIT @limite;

-- Spec 055-A1 (ClickNM): espaços → pastas → listas, status por nó e templates. Todas filtram tenant_id.
-- ordem é o índice fracionário (COLLATE "C"); a chave nova vem do Go, entre a anterior e a seguinte.
-- Status em vigor de uma lista: os dela se status_proprios, senão os da pasta se a pasta tem próprios, senão os do
-- espaço. Grupo → status da 045: nao_iniciado → pendente, ativo → em_andamento, fechado → concluida.

-- name: TravarArvore :exec
-- Serializa as escritas do ClickNM no tenant: primeira execução (cenário 69), status, lugar e troca de pasta.
SELECT pg_advisory_xact_lock(hashtextextended('clicknm|' || sqlc.arg(tenant_id)::uuid::text, 0));

-- name: SemearModelosStatus :exec
-- Os 4 templates de fábrica; repetir não faz nada.
SELECT semear_modelos_status(sqlc.arg(tenant_id)::uuid);

-- name: BuscarEntrada :one
SELECT e.id AS espaco_id, l.id AS lista_id
FROM espacos e
JOIN listas l ON l.tenant_id = e.tenant_id AND l.espaco_id = e.id AND l.entrada
WHERE e.tenant_id = @tenant_id AND e.padrao;

-- name: CriarEspacoPadrao :one
-- Sem linha: o espaço padrão já existe.
INSERT INTO espacos (tenant_id, nome, padrao, ordem, criado_por)
VALUES (@tenant_id, @nome, true, @ordem, sqlc.narg(criado_por))
ON CONFLICT (tenant_id) WHERE padrao DO NOTHING
RETURNING id;

-- name: CriarListaEntrada :one
-- Sem linha: a Entrada já existe.
INSERT INTO listas (tenant_id, espaco_id, nome, ordem, entrada)
VALUES (@tenant_id, @espaco_id, @nome, @ordem, true)
ON CONFLICT (tenant_id) WHERE entrada DO NOTHING
RETURNING id;

-- name: MoverTarefasSemListaParaEntrada :execrows
-- Cenário 69: as tarefas sem lista (ou só tarefa_id, a criada depois pela 045) vão para a lista dada com o primeiro
-- status em vigor do grupo equivalente ao status atual. Repetir não faz nada (só pega lista_id nulo).
WITH l AS (
    SELECT l.id, l.espaco_id, l.pasta_id, l.status_proprios, coalesce(p.status_proprios, false) AS pasta_propria
    FROM listas l
    LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
    WHERE l.tenant_id = @tenant_id AND l.id = @lista_id
),
vigor AS (
    SELECT DISTINCT ON (s.grupo) s.id, s.grupo
    FROM status_tarefa s, l
    WHERE s.tenant_id = @tenant_id
      AND s.dono = CASE WHEN l.status_proprios THEN l.id WHEN l.pasta_propria THEN l.pasta_id ELSE l.espaco_id END
    ORDER BY s.grupo, s.ordem, s.id
)
UPDATE tarefas t SET lista_id = l.id, status_id = v.id, atualizada_em = now()
FROM l, vigor v
WHERE t.tenant_id = @tenant_id AND t.lista_id IS NULL
  AND (sqlc.narg(tarefa_id)::uuid IS NULL OR t.id = sqlc.narg(tarefa_id))
  AND v.grupo = CASE t.status WHEN 'pendente' THEN 'nao_iniciado' WHEN 'em_andamento' THEN 'ativo' ELSE 'fechado' END;

-- name: ListarEspacosVisiveis :many
-- Espaço privado só para membros ou quem vê todos (admin e gestor, decidido no Go). O da lixeira nunca vem; o
-- arquivado só com incluir_arquivados (spec 055-A2).
SELECT e.id, e.nome, e.cor, e.icone, e.privado, e.padrao, e.ordem, e.arquivado_em,
       coalesce((SELECT array_agg(m.usuario_id ORDER BY m.usuario_id) FROM espacos_membros m
                 WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id), '{}')::uuid[] AS membros
FROM espacos e
WHERE e.tenant_id = @tenant_id AND e.apagado_em IS NULL AND (e.arquivado_em IS NULL OR @incluir_arquivados::boolean)
  AND (NOT e.privado OR @ve_todos::boolean
       OR EXISTS (SELECT 1 FROM espacos_membros m
                  WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id))
ORDER BY e.ordem, e.id;

-- name: ListarPastasDosEspacos :many
-- Sem as da lixeira; as arquivadas só com incluir_arquivados (spec 055-A2).
SELECT id, espaco_id, nome, cor, ordem, status_proprios, arquivado_em
FROM pastas
WHERE tenant_id = @tenant_id AND espaco_id = ANY(@espaco_ids::uuid[]) AND apagado_em IS NULL
  AND (arquivado_em IS NULL OR @incluir_arquivados::boolean)
ORDER BY espaco_id, ordem, id;

-- name: ListarListasDosEspacos :many
-- abertas: tarefas não concluídas da lista. Sem as da lixeira; as arquivadas só com incluir_arquivados (055-A2); a
-- lista de pasta que ficou de fora o Go não encaixa.
SELECT l.id, l.espaco_id, l.pasta_id, l.nome, l.cor, l.ordem, l.status_proprios, l.entrada,
       coalesce(a.abertas, 0)::bigint AS abertas, l.sprint_numero, l.sprint_inicio, l.sprint_fim, l.sprint_estado,
       l.arquivado_em
FROM listas l
LEFT JOIN (SELECT t.lista_id, count(*) AS abertas FROM tarefas t
           WHERE t.tenant_id = @tenant_id AND t.status <> 'concluida' AND t.lista_id IS NOT NULL
           GROUP BY t.lista_id) a ON a.lista_id = l.id
WHERE l.tenant_id = @tenant_id AND l.espaco_id = ANY(@espaco_ids::uuid[]) AND l.apagado_em IS NULL
  AND (l.arquivado_em IS NULL OR @incluir_arquivados::boolean)
ORDER BY l.espaco_id, l.pasta_id NULLS FIRST, l.ordem, l.id;

-- name: BuscarEspaco :one
-- membro: o usuário dado é membro (para o 404 do espaço privado).
SELECT e.id, e.nome, e.cor, e.icone, e.privado, e.padrao, e.ordem, e.arquivado_em, e.apagado_em,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id)::boolean AS membro
FROM espacos e
WHERE e.tenant_id = @tenant_id AND e.id = @id;

-- name: BuscarPasta :one
SELECT p.id, p.espaco_id, p.nome, p.cor, p.ordem, p.status_proprios, e.privado AS espaco_privado, p.arquivado_em,
       p.apagado_em,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = p.tenant_id AND m.espaco_id = p.espaco_id AND m.usuario_id = @usuario_id)::boolean AS membro
FROM pastas p
JOIN espacos e ON e.tenant_id = p.tenant_id AND e.id = p.espaco_id
WHERE p.tenant_id = @tenant_id AND p.id = @id;

-- name: BuscarLista :one
-- pasta_propria: a pasta da lista tem status próprios (falso sem pasta).
SELECT l.id, l.espaco_id, l.pasta_id, l.nome, l.cor, l.ordem, l.status_proprios, l.entrada,
       coalesce(p.status_proprios, false)::boolean AS pasta_propria, e.privado AS espaco_privado, l.arquivado_em,
       l.apagado_em,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = l.tenant_id AND m.espaco_id = l.espaco_id AND m.usuario_id = @usuario_id)::boolean AS membro
FROM listas l
JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
WHERE l.tenant_id = @tenant_id AND l.id = @id;

-- name: CriarEspaco :one
-- Sem linha: a Idempotency-Key já criou um espaço (EspacoPorChave o devolve).
INSERT INTO espacos (tenant_id, nome, cor, icone, privado, ordem, criado_por, chave_idempotencia)
VALUES (@tenant_id, @nome, coalesce(sqlc.narg(cor)::text, '#6b7280'), sqlc.narg(icone), @privado, @ordem,
        sqlc.narg(criado_por), sqlc.narg(chave))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id;

-- name: EspacoPorChave :one
SELECT id FROM espacos WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: EditarEspaco :one
-- Campo nulo = não muda; mudar_icone = true grava o ícone, mesmo nulo.
UPDATE espacos SET
    nome          = coalesce(sqlc.narg(nome), nome),
    cor           = coalesce(sqlc.narg(cor), cor),
    icone         = CASE WHEN @mudar_icone::boolean THEN sqlc.narg(icone) ELSE icone END,
    privado       = coalesce(sqlc.narg(privado), privado),
    ordem         = coalesce(sqlc.narg(ordem), ordem),
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id;

-- name: TrocarMembrosEspaco :exec
-- Os membros passam a ser exatamente os dados; usuário de outro tenant falha na FK composta (23503).
WITH fora AS (
    DELETE FROM espacos_membros
    WHERE tenant_id = @tenant_id AND espaco_id = @espaco_id AND usuario_id <> ALL(@usuario_ids::uuid[])
)
INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id)
SELECT @tenant_id, @espaco_id, u FROM unnest(@usuario_ids::uuid[]) AS u
ON CONFLICT DO NOTHING;

-- name: CriarPasta :one
-- Espaço de outro tenant falha na FK composta (23503). Sem linha: a Idempotency-Key já criou uma (PastaPorChave).
INSERT INTO pastas (tenant_id, espaco_id, nome, cor, ordem, chave_idempotencia)
VALUES (@tenant_id, @espaco_id, @nome, coalesce(sqlc.narg(cor)::text, '#6b7280'), @ordem, sqlc.narg(chave))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id;

-- name: PastaPorChave :one
SELECT id, espaco_id FROM pastas WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: EditarPasta :one
UPDATE pastas SET
    nome            = coalesce(sqlc.narg(nome), nome),
    cor             = coalesce(sqlc.narg(cor), cor),
    ordem           = coalesce(sqlc.narg(ordem), ordem),
    status_proprios = coalesce(sqlc.narg(status_proprios), status_proprios),
    atualizado_em   = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id;

-- name: CriarLista :one
-- Pasta de outro espaço ou tenant falha na FK composta (23503). Sem linha: a Idempotency-Key já criou uma
-- (ListaPorChave).
INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, cor, ordem, chave_idempotencia)
VALUES (@tenant_id, @espaco_id, sqlc.narg(pasta_id), @nome, coalesce(sqlc.narg(cor)::text, '#6b7280'), @ordem,
        sqlc.narg(chave))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id;

-- name: ListaPorChave :one
SELECT id, espaco_id FROM listas WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: EditarLista :one
-- mudar_lugar = true grava espaco_id e pasta_id (pasta nula = raiz do espaço).
UPDATE listas SET
    nome            = coalesce(sqlc.narg(nome), nome),
    cor             = coalesce(sqlc.narg(cor), cor),
    ordem           = coalesce(sqlc.narg(ordem), ordem),
    status_proprios = coalesce(sqlc.narg(status_proprios), status_proprios),
    espaco_id       = CASE WHEN @mudar_lugar::boolean THEN @espaco_id ELSE espaco_id END,
    pasta_id        = CASE WHEN @mudar_lugar::boolean THEN sqlc.narg(pasta_id) ELSE pasta_id END,
    atualizado_em   = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id;

-- Vizinhos para o índice fracionário: anterior é a ordem de depois_de_id (vazio = início), seguinte a menor ordem
-- acima dela entre os irmãos, sem contar o nó que se move (vazio = fim). achou falso: depois_de_id não é irmão (422).

-- name: VizinhosEspaco :one
WITH ref AS (SELECT ordem FROM espacos WHERE tenant_id = @tenant_id AND id = sqlc.narg(depois_de_id))
SELECT coalesce((SELECT ordem FROM ref), '')::text AS anterior,
       coalesce((SELECT min(e.ordem) FROM espacos e
                 WHERE e.tenant_id = @tenant_id AND e.id IS DISTINCT FROM sqlc.narg(mover_id)::uuid
                   AND e.ordem > coalesce((SELECT ordem FROM ref), '')), '')::text AS seguinte,
       (sqlc.narg(depois_de_id)::uuid IS NULL OR EXISTS (SELECT 1 FROM ref))::boolean AS achou;

-- name: VizinhosPasta :one
WITH ref AS (SELECT ordem FROM pastas
             WHERE tenant_id = @tenant_id AND espaco_id = @espaco_id AND id = sqlc.narg(depois_de_id))
SELECT coalesce((SELECT ordem FROM ref), '')::text AS anterior,
       coalesce((SELECT min(p.ordem) FROM pastas p
                 WHERE p.tenant_id = @tenant_id AND p.espaco_id = @espaco_id
                   AND p.id IS DISTINCT FROM sqlc.narg(mover_id)::uuid
                   AND p.ordem > coalesce((SELECT ordem FROM ref), '')), '')::text AS seguinte,
       (sqlc.narg(depois_de_id)::uuid IS NULL OR EXISTS (SELECT 1 FROM ref))::boolean AS achou;

-- name: VizinhosLista :one
-- Irmãs: mesmo espaço e mesma pasta (nula = raiz do espaço).
WITH ref AS (SELECT ordem FROM listas
             WHERE tenant_id = @tenant_id AND espaco_id = @espaco_id
               AND pasta_id IS NOT DISTINCT FROM sqlc.narg(pasta_id)::uuid AND id = sqlc.narg(depois_de_id))
SELECT coalesce((SELECT ordem FROM ref), '')::text AS anterior,
       coalesce((SELECT min(l.ordem) FROM listas l
                 WHERE l.tenant_id = @tenant_id AND l.espaco_id = @espaco_id
                   AND l.pasta_id IS NOT DISTINCT FROM sqlc.narg(pasta_id)::uuid
                   AND l.id IS DISTINCT FROM sqlc.narg(mover_id)::uuid
                   AND l.ordem > coalesce((SELECT ordem FROM ref), '')), '')::text AS seguinte,
       (sqlc.narg(depois_de_id)::uuid IS NULL OR EXISTS (SELECT 1 FROM ref))::boolean AS achou;

-- A maior ordem entre os irmãos, para criar no fim. Vazio = nível sem ninguém.

-- name: UltimaOrdemEspaco :one
SELECT coalesce(max(ordem), '')::text AS ordem FROM espacos WHERE tenant_id = @tenant_id;

-- name: UltimaOrdemPasta :one
SELECT coalesce(max(ordem), '')::text AS ordem FROM pastas WHERE tenant_id = @tenant_id AND espaco_id = @espaco_id;

-- name: UltimaOrdemLista :one
SELECT coalesce(max(ordem), '')::text AS ordem
FROM listas
WHERE tenant_id = @tenant_id AND espaco_id = @espaco_id AND pasta_id IS NOT DISTINCT FROM sqlc.narg(pasta_id)::uuid;

-- name: StatusDoDono :many
-- Os status gravados num dono (espaço, pasta, lista ou template). O dono em vigor da lista vem da BuscarLista.
-- limite_andamento nulo = sem limite (spec 055-D, item 23).
SELECT id, nome, cor, grupo, ordem, limite_andamento
FROM status_tarefa
WHERE tenant_id = @tenant_id AND dono = @dono
ORDER BY ordem, id;

-- name: StatusDosDonos :many
-- Os status próprios de vários donos numa consulta (055-A2: capturarEstrutura, sem query dentro de for).
SELECT dono, id, nome, cor, grupo, ordem, limite_andamento
FROM status_tarefa
WHERE tenant_id = @tenant_id AND dono = ANY(@donos::uuid[])
ORDER BY dono, ordem, id;

-- name: StatusEmVigorDaLista :many
SELECT s.id, s.nome, s.cor, s.grupo, s.ordem, s.limite_andamento
FROM listas l
LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
JOIN status_tarefa s ON s.tenant_id = l.tenant_id
 AND s.dono = CASE WHEN l.status_proprios THEN l.id WHEN coalesce(p.status_proprios, false) THEN l.pasta_id
                   ELSE l.espaco_id END
WHERE l.tenant_id = @tenant_id AND l.id = @lista_id
ORDER BY s.ordem, s.id;

-- name: PrimeiroStatusDoGrupo :one
-- Concluir ou reabrir pela 045: o primeiro status em vigor do grupo na lista da tarefa.
SELECT s.id
FROM listas l
LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
JOIN status_tarefa s ON s.tenant_id = l.tenant_id
 AND s.dono = CASE WHEN l.status_proprios THEN l.id WHEN coalesce(p.status_proprios, false) THEN l.pasta_id
                   ELSE l.espaco_id END
WHERE l.tenant_id = @tenant_id AND l.id = @lista_id AND s.grupo = @grupo
ORDER BY s.ordem, s.id
LIMIT 1;

-- name: ListasHerdeiras :many
-- As listas cujo status em vigor vem do nó: do espaço, as sem próprios fora de pasta com próprios; da pasta, as dela
-- sem próprios; da lista, ela mesma. Exatamente um de espaco_id, pasta_id, lista_id.
SELECT l.id
FROM listas l
LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
WHERE l.tenant_id = @tenant_id
  AND ((l.id = sqlc.narg(lista_id)::uuid)
       OR (NOT l.status_proprios AND l.pasta_id = sqlc.narg(pasta_id)::uuid)
       OR (NOT l.status_proprios AND l.espaco_id = sqlc.narg(espaco_id)::uuid AND NOT coalesce(p.status_proprios, false)));

-- name: ContarTarefasPorStatus :many
-- Status com tarefa (o mapa precisa cobrir todos os que saem).
SELECT status_id::uuid AS status_id, count(*) AS total
FROM tarefas
WHERE tenant_id = @tenant_id AND lista_id = ANY(@lista_ids::uuid[]) AND status_id IS NOT NULL
GROUP BY status_id;

-- name: GravarStatusDoDono :many
-- Grava os status do dono (exatamente um de espaco_id, pasta_id, lista_id, modelo_id): id nulo cria, id do mesmo dono
-- atualiza, id de outro dono não volta. A unicidade do nome é conferida no commit (troca de nomes na mesma transação).
-- Spec 055-D: limites[i] = 0 grava sem limite (nulo); limites vazio = todos sem limite. Fora de 1–999: 23514.
INSERT INTO status_tarefa (tenant_id, id, espaco_id, pasta_id, lista_id, modelo_id, nome, cor, grupo, ordem,
                           limite_andamento)
SELECT @tenant_id, coalesce(s.id, uuidv7()), sqlc.narg(espaco_id), sqlc.narg(pasta_id), sqlc.narg(lista_id),
       sqlc.narg(modelo_id), s.nome, s.cor, s.grupo, s.ordem, nullif(s.limite, 0)
FROM (SELECT unnest(@ids::uuid[]) AS id, unnest(@nomes::text[]) AS nome, unnest(@cores::text[]) AS cor,
             unnest(@grupos::text[]) AS grupo, unnest(@ordens::int[]) AS ordem,
             unnest(@limites::int[]) AS limite) AS s
ON CONFLICT (tenant_id, id) DO UPDATE SET
    nome = EXCLUDED.nome, cor = EXCLUDED.cor, grupo = EXCLUDED.grupo, ordem = EXCLUDED.ordem,
    limite_andamento = EXCLUDED.limite_andamento
WHERE status_tarefa.espaco_id IS NOT DISTINCT FROM EXCLUDED.espaco_id
  AND status_tarefa.pasta_id IS NOT DISTINCT FROM EXCLUDED.pasta_id
  AND status_tarefa.lista_id IS NOT DISTINCT FROM EXCLUDED.lista_id
  AND status_tarefa.modelo_id IS NOT DISTINCT FROM EXCLUDED.modelo_id
RETURNING id, nome;

-- name: ApagarStatusDoDono :execrows
-- Apaga os status do dono fora de manter_ids. Status com tarefa falha no RESTRICT (aplicar o mapa antes).
DELETE FROM status_tarefa
WHERE tenant_id = @tenant_id AND dono = @dono AND id <> ALL(@manter_ids::uuid[]);

-- name: AplicarMapaStatus :execrows
-- As tarefas das listas dadas com status de[i] passam para para[i]; o status da 045 segue o grupo (concluir grava
-- quem e quando, sair de concluída limpa). para de outro tenant falha na FK composta.
UPDATE tarefas t SET
    status_id     = m.para,
    status        = CASE s.grupo WHEN 'nao_iniciado' THEN 'pendente' WHEN 'ativo' THEN 'em_andamento' ELSE 'concluida' END,
    concluida_por = CASE WHEN s.grupo <> 'fechado' THEN NULL WHEN t.status = 'concluida' THEN t.concluida_por
                         ELSE sqlc.narg(usuario_id)::uuid END,
    concluida_em  = CASE WHEN s.grupo <> 'fechado' THEN NULL WHEN t.status = 'concluida' THEN t.concluida_em
                         ELSE now() END,
    atualizada_em = now()
FROM (SELECT unnest(@de::uuid[]) AS de, unnest(@para::uuid[]) AS para) AS m
JOIN status_tarefa s ON s.tenant_id = @tenant_id AND s.id = m.para
WHERE t.tenant_id = @tenant_id AND t.lista_id = ANY(@lista_ids::uuid[]) AND t.status_id = m.de;

-- name: AcertarStatusPeloGrupo :execrows
-- Depois de gravar os status: tarefa cujo status mudou de grupo acompanha o grupo novo.
UPDATE tarefas t SET
    status        = CASE s.grupo WHEN 'nao_iniciado' THEN 'pendente' WHEN 'ativo' THEN 'em_andamento' ELSE 'concluida' END,
    concluida_por = CASE WHEN s.grupo = 'fechado' THEN sqlc.narg(usuario_id)::uuid END,
    concluida_em  = CASE WHEN s.grupo = 'fechado' THEN now() END,
    atualizada_em = now()
FROM status_tarefa s
WHERE t.tenant_id = @tenant_id AND t.lista_id = ANY(@lista_ids::uuid[])
  AND s.tenant_id = t.tenant_id AND s.id = t.status_id
  AND t.status <> CASE s.grupo WHEN 'nao_iniciado' THEN 'pendente' WHEN 'ativo' THEN 'em_andamento' ELSE 'concluida' END;

-- name: ListarModelosStatus :many
-- Uma linha por status de cada template.
SELECT m.id AS modelo_id, m.nome AS modelo_nome, m.de_fabrica, s.id, s.nome, s.cor, s.grupo, s.ordem,
       s.limite_andamento
FROM modelos_status m
JOIN status_tarefa s ON s.tenant_id = m.tenant_id AND s.modelo_id = m.id
WHERE m.tenant_id = @tenant_id
ORDER BY m.de_fabrica DESC, m.nome, s.ordem, s.id;

-- name: CriarModeloStatus :one
-- Sem linha: já há template com esse nome ou com essa Idempotency-Key (ModeloPorChave separa os dois). Os status
-- entram pela GravarStatusDoDono com modelo_id.
INSERT INTO modelos_status (tenant_id, nome, chave_idempotencia)
VALUES (@tenant_id, @nome, sqlc.narg(chave))
ON CONFLICT DO NOTHING
RETURNING id;

-- name: ModeloPorChave :one
SELECT id, nome FROM modelos_status WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: TarefasDaLista :many
-- Página de 200 (limite do Go) da lista: só os status dados, na ordem em que vêm (a dos status em vigor); dentro do
-- status, a ordem manual (spec 055-B, item 19; sem ordem vai para o fim). Arquivada não aparece.
SELECT t.*, r.nome AS responsavel_nome, c.nome AS concluida_por_nome,
       (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')::boolean AS fatal
FROM tarefas t
LEFT JOIN usuarios r ON r.tenant_id = t.tenant_id AND r.id = t.responsavel_id
LEFT JOIN usuarios c ON c.tenant_id = t.tenant_id AND c.id = t.concluida_por
WHERE t.tenant_id = @tenant_id AND t.lista_id = @lista_id AND t.status_id = ANY(@status_ids::uuid[])
  AND t.arquivada_em IS NULL
ORDER BY array_position(@status_ids::uuid[], t.status_id), t.ordem ASC NULLS LAST, t.prazo ASC NULLS LAST,
         t.criada_em DESC, t.id
LIMIT @limite OFFSET @deslocamento;

-- name: ContarTarefasDaLista :many
-- Total por status da lista (o cabeçalho de cada grupo), sem as arquivadas.
SELECT status_id::uuid AS status_id, count(*) AS total
FROM tarefas
WHERE tenant_id = @tenant_id AND lista_id = @lista_id AND status_id IS NOT NULL AND arquivada_em IS NULL
GROUP BY status_id;

-- name: TravarLugarTarefa :one
-- Trava a linha até o fim da transação do PUT tarefas/{id}/lugar.
SELECT id, lista_id, status_id, status
FROM tarefas
WHERE tenant_id = @tenant_id AND id = @id
FOR UPDATE;

-- name: GravarLugarTarefa :one
-- Grava lista e status; o status da 045 segue o grupo (concluir grava quem e quando, continuar concluída mantém,
-- sair limpa). Que o status vale na lista é conferido no Go antes (422).
UPDATE tarefas t SET
    lista_id      = @lista_id,
    status_id     = s.id,
    ordem         = coalesce(sqlc.narg(ordem), t.ordem),
    status        = CASE s.grupo WHEN 'nao_iniciado' THEN 'pendente' WHEN 'ativo' THEN 'em_andamento' ELSE 'concluida' END,
    concluida_por = CASE WHEN s.grupo <> 'fechado' THEN NULL WHEN t.status = 'concluida' THEN t.concluida_por
                         ELSE sqlc.narg(usuario_id)::uuid END,
    concluida_em  = CASE WHEN s.grupo <> 'fechado' THEN NULL WHEN t.status = 'concluida' THEN t.concluida_em
                         ELSE now() END,
    atualizada_em = now()
FROM status_tarefa s
WHERE t.tenant_id = @tenant_id AND t.id = @id AND s.tenant_id = @tenant_id AND s.id = @status_id
RETURNING t.id, t.lista_id, t.status_id, t.status, s.grupo;

-- name: AvisarClickNM :exec
-- A tela invalida ["clicknm"] (spec 055-A1). O aviso vai a todo o tenant: leva os ids só quando o espaço (o dado
-- ou o da lista) é público e existe; privado, apagado ou não achado sai sem ids, para não vazar o privado.
SELECT pg_notify('conversas', json_build_object(
           'tenantId', sqlc.arg(tenant_id)::uuid, 'tipo', 'clicknm.mudou.v1',
           'espacoId', CASE WHEN v.publico THEN sqlc.narg(espaco_id)::uuid END,
           'listaId', CASE WHEN v.publico THEN sqlc.narg(lista_id)::uuid END)::text)
FROM (SELECT EXISTS (
          SELECT 1 FROM espacos e
          WHERE e.tenant_id = sqlc.arg(tenant_id)::uuid AND NOT e.privado
            AND e.id = coalesce(sqlc.narg(espaco_id)::uuid,
                                (SELECT l.espaco_id FROM listas l
                                 WHERE l.tenant_id = sqlc.arg(tenant_id)::uuid AND l.id = sqlc.narg(lista_id)::uuid))
      ) AS publico) v;

-- Spec 055-B (ClickNM, tarefa completa). Todas filtram tenant_id; usuário, tag, tarefa ou mídia de outro tenant
-- falha na FK composta (23503). Os limites e as regras de negócio (níveis, ciclo, 20 tipos) são do Go; aqui só o que
-- o banco garante sozinho.

-- name: TravarTarefa :one
-- A linha travada até o fim da transação: o "antes" do histórico e a dependência sem corrida (ciclo checado com a
-- tarefa travada).
SELECT * FROM tarefas WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: TarefasOcultas :many
-- Das tarefas dadas, as de espaço privado de que a pessoa não é membro (a regra da AcessoDaTarefa, em lote); gestor e
-- admin nem perguntam (decidido no Go).
SELECT t.id FROM tarefas t
JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
WHERE t.tenant_id = @tenant_id AND t.id = ANY(@ids::uuid[]) AND e.privado
  AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                  WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id);

-- name: AcessoDaTarefa :one
-- Espaço privado (055-A1): 404 para quem não é membro, admin ou gestor (decidido no Go). Tarefa sem lista não tem
-- espaço (espaco_privado falso).
SELECT t.id, t.lista_id, l.espaco_id, coalesce(e.privado, false)::boolean AS espaco_privado,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = t.tenant_id AND m.espaco_id = l.espaco_id AND m.usuario_id = @usuario_id)::boolean AS membro
FROM tarefas t
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
WHERE t.tenant_id = @tenant_id AND t.id = @id;

-- name: AcessoDasRefs :many
-- As tarefas, listas, pastas e espaços citados (Atividade, valor de relação, dono do campo), com o espaço de cada um,
-- numa ida só: o Go decide com a regra da AcessoDaTarefa (055-A1). O id que não volta é de outro tenant ou foi apagado.
SELECT t.id, coalesce(e.privado, false)::boolean AS espaco_privado,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = t.tenant_id AND m.espaco_id = l.espaco_id AND m.usuario_id = @usuario_id)::boolean AS membro
FROM tarefas t
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
WHERE t.tenant_id = @tenant_id AND t.id = ANY(@ids::uuid[])
UNION ALL
SELECT l.id, e.privado,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = l.tenant_id AND m.espaco_id = l.espaco_id AND m.usuario_id = @usuario_id)::boolean
FROM listas l
JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
WHERE l.tenant_id = @tenant_id AND l.id = ANY(@ids::uuid[])
UNION ALL
SELECT p.id, e.privado,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = p.tenant_id AND m.espaco_id = p.espaco_id AND m.usuario_id = @usuario_id)::boolean
FROM pastas p
JOIN espacos e ON e.tenant_id = p.tenant_id AND e.id = p.espaco_id
WHERE p.tenant_id = @tenant_id AND p.id = ANY(@ids::uuid[])
UNION ALL
SELECT e.id, e.privado,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id)::boolean
FROM espacos e
WHERE e.tenant_id = @tenant_id AND e.id = ANY(@ids::uuid[]);

-- Tipos de tarefa do tenant (item 20). Os de sistema são o tipo da 0122 e não estão aqui.

-- name: ListarTiposTarefa :many
SELECT id, nome, icone, criado_em FROM tipos_tarefa WHERE tenant_id = @tenant_id ORDER BY lower(nome), id;

-- name: CriarTipoTarefa :one
-- Sem linha: nome repetido ou já há @limite tipos (o Go segura a TravarArvore e separa os dois pela ContarTiposTarefa).
INSERT INTO tipos_tarefa (tenant_id, nome, icone)
SELECT @tenant_id, @nome, sqlc.narg(icone)
WHERE (SELECT count(*) FROM tipos_tarefa WHERE tenant_id = @tenant_id) < @limite::int
ON CONFLICT DO NOTHING
RETURNING id;

-- name: ContarTiposTarefa :one
SELECT count(*) FROM tipos_tarefa WHERE tenant_id = @tenant_id;

-- name: EditarTipoTarefa :execrows
-- Nome repetido: 23505.
UPDATE tipos_tarefa SET
    nome  = coalesce(sqlc.narg(nome), nome),
    icone = CASE WHEN @mudar_icone::boolean THEN sqlc.narg(icone) ELSE icone END
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ApagarTipoTarefa :execrows
-- As tarefas do tipo ficam com tipo_id nulo (SET NULL).
DELETE FROM tipos_tarefa WHERE tenant_id = @tenant_id AND id = @id;

-- Responsáveis e observadores: a lista passa a ser exatamente a dada. tarefas.responsavel_id (o primeiro) é gravado
-- pelo Go na mesma transação, pela EditarTarefa.

-- name: TrocarResponsaveis :exec
WITH fora AS (
    DELETE FROM tarefas_responsaveis
    WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND usuario_id <> ALL(@usuario_ids::uuid[])
)
INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id)
SELECT @tenant_id, @tarefa_id, u FROM unnest(@usuario_ids::uuid[]) AS u
ON CONFLICT DO NOTHING;

-- name: TrocarObservadores :exec
WITH fora AS (
    DELETE FROM tarefas_observadores
    WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND usuario_id <> ALL(@usuario_ids::uuid[])
)
INSERT INTO tarefas_observadores (tenant_id, tarefa_id, usuario_id)
SELECT @tenant_id, @tarefa_id, u FROM unnest(@usuario_ids::uuid[]) AS u
ON CONFLICT DO NOTHING;

-- name: ResponsaveisDasTarefas :many
-- O primeiro de cada tarefa é o tarefas.responsavel_id; os outros na ordem em que entraram.
SELECT r.tarefa_id, r.usuario_id, u.nome
FROM tarefas_responsaveis r
JOIN tarefas t ON t.tenant_id = r.tenant_id AND t.id = r.tarefa_id
JOIN usuarios u ON u.tenant_id = r.tenant_id AND u.id = r.usuario_id
WHERE r.tenant_id = @tenant_id AND r.tarefa_id = ANY(@tarefa_ids::uuid[])
ORDER BY r.tarefa_id, (r.usuario_id = t.responsavel_id) DESC, r.criado_em, r.usuario_id;

-- name: ObservadoresDasTarefas :many
SELECT o.tarefa_id, o.usuario_id, u.nome
FROM tarefas_observadores o
JOIN usuarios u ON u.tenant_id = o.tenant_id AND u.id = o.usuario_id
WHERE o.tenant_id = @tenant_id AND o.tarefa_id = ANY(@tarefa_ids::uuid[])
ORDER BY o.tarefa_id, o.criado_em, o.usuario_id;

-- Tags por espaço (item 10).

-- name: ListarTagsDoEspaco :many
SELECT id, nome, cor FROM tags_tarefa WHERE tenant_id = @tenant_id AND espaco_id = @espaco_id ORDER BY lower(nome), id;

-- name: BuscarTag :one
SELECT id, espaco_id, nome, cor FROM tags_tarefa WHERE tenant_id = @tenant_id AND id = @id;

-- name: CriarTag :one
-- Sem linha: nome repetido no espaço ou já há @limite tags nele (o Go segura a TravarArvore e separa os dois pela
-- ContarTagsDoEspaco).
INSERT INTO tags_tarefa (tenant_id, espaco_id, nome, cor)
SELECT @tenant_id, @espaco_id, @nome, coalesce(sqlc.narg(cor)::text, '#6b7280')
WHERE (SELECT count(*) FROM tags_tarefa WHERE tenant_id = @tenant_id AND espaco_id = @espaco_id) < @limite::int
ON CONFLICT DO NOTHING
RETURNING id;

-- name: ContarTagsDoEspaco :one
SELECT count(*) FROM tags_tarefa WHERE tenant_id = @tenant_id AND espaco_id = @espaco_id;

-- name: EditarTag :execrows
-- Nome repetido no espaço: 23505.
UPDATE tags_tarefa SET nome = coalesce(sqlc.narg(nome), nome), cor = coalesce(sqlc.narg(cor), cor)
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ApagarTag :execrows
DELETE FROM tags_tarefa WHERE tenant_id = @tenant_id AND id = @id;

-- name: TagsForaDoEspacoDaTarefa :many
-- As tags dadas que não são do espaço da lista da tarefa (422 com os ids).
SELECT u.id::uuid AS tag_id
FROM unnest(@tag_ids::uuid[]) AS u (id)
WHERE NOT EXISTS (
    SELECT 1 FROM tags_tarefa g
    JOIN listas l ON l.tenant_id = g.tenant_id AND l.espaco_id = g.espaco_id
    JOIN tarefas t ON t.tenant_id = l.tenant_id AND t.lista_id = l.id
    WHERE g.tenant_id = @tenant_id AND g.id = u.id AND t.id = @tarefa_id);

-- name: TrocarTagsTarefa :exec
WITH fora AS (
    DELETE FROM tarefas_tags
    WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND tag_id <> ALL(@tag_ids::uuid[])
)
INSERT INTO tarefas_tags (tenant_id, tarefa_id, tag_id)
SELECT @tenant_id, @tarefa_id, g FROM unnest(@tag_ids::uuid[]) AS g
ON CONFLICT DO NOTHING;

-- name: TagsDasTarefas :many
SELECT tt.tarefa_id, g.id, g.nome, g.cor
FROM tarefas_tags tt
JOIN tags_tarefa g ON g.tenant_id = tt.tenant_id AND g.id = tt.tag_id
WHERE tt.tenant_id = @tenant_id AND tt.tarefa_id = ANY(@tarefa_ids::uuid[])
ORDER BY tt.tarefa_id, lower(g.nome), g.id;

-- Ordem manual da tarefa (item 19): irmãs são as da mesma lista e status. Mesma regra dos vizinhos da A1; tarefa sem
-- ordem não serve de referência (achou falso).

-- name: VizinhosTarefa :one
WITH ref AS (SELECT ordem FROM tarefas
             WHERE tenant_id = @tenant_id AND lista_id = @lista_id AND status_id = @status_id
               AND id = sqlc.narg(depois_de_id) AND ordem IS NOT NULL)
SELECT coalesce((SELECT ordem FROM ref), '')::text AS anterior,
       coalesce((SELECT min(t.ordem) FROM tarefas t
                 WHERE t.tenant_id = @tenant_id AND t.lista_id = @lista_id AND t.status_id = @status_id
                   AND t.id IS DISTINCT FROM sqlc.narg(mover_id)::uuid
                   AND t.ordem > coalesce((SELECT ordem FROM ref), '')), '')::text AS seguinte,
       (sqlc.narg(depois_de_id)::uuid IS NULL OR EXISTS (SELECT 1 FROM ref))::boolean AS achou;

-- name: UltimaOrdemTarefa :one
SELECT coalesce(max(ordem), '')::text AS ordem
FROM tarefas
WHERE tenant_id = @tenant_id AND lista_id = @lista_id AND status_id = @status_id;

-- Subtarefas (item 11): tarefa com tarefa_pai_id. A lista e a contagem só têm as filhas que a pessoa vê (regra do
-- espaço privado da ListarTarefas).

-- name: SubtarefasDiretas :many
SELECT t.*, r.nome AS responsavel_nome, c.nome AS concluida_por_nome,
       (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')::boolean AS fatal
FROM tarefas t
LEFT JOIN usuarios r ON r.tenant_id = t.tenant_id AND r.id = t.responsavel_id
LEFT JOIN usuarios c ON c.tenant_id = t.tenant_id AND c.id = t.concluida_por
WHERE t.tenant_id = @tenant_id AND t.tarefa_pai_id = @tarefa_pai_id
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
ORDER BY t.ordem ASC NULLS LAST, t.criada_em, t.id;

-- name: ContarSubtarefas :many
-- Filhas diretas de cada pai: total e fechadas (status concluida).
SELECT t.tarefa_pai_id::uuid AS tarefa_pai_id, count(*) AS total, count(*) FILTER (WHERE t.status = 'concluida') AS fechadas
FROM tarefas t
WHERE t.tenant_id = @tenant_id AND t.tarefa_pai_id = ANY(@tarefa_ids::uuid[])
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
GROUP BY t.tarefa_pai_id;

-- name: ProfundidadeTarefa :one
-- Nível do nó: 1 = sem pai. O UNION descarta o nó repetido, então termina mesmo num laço.
WITH RECURSIVE acima (id, pai) AS (
    SELECT t.id, t.tarefa_pai_id FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.id = sqlc.arg(id)::uuid
    UNION
    SELECT t.id, t.tarefa_pai_id FROM tarefas t JOIN acima a ON t.id = a.pai WHERE t.tenant_id = @tenant_id
)
SELECT count(*)::int FROM acima;

-- name: NiveisAbaixo :one
-- Quantos níveis há abaixo do nó (0 = sem filhas): mover uma subárvore soma isso à profundidade do novo pai.
WITH RECURSIVE abaixo (id, nivel) AS (
    SELECT t.id, 1 FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.tarefa_pai_id = sqlc.arg(id)::uuid
    UNION
    SELECT t.id, a.nivel + 1 FROM tarefas t JOIN abaixo a ON t.tarefa_pai_id = a.id
    WHERE t.tenant_id = @tenant_id AND a.nivel < 100
)
SELECT coalesce(max(nivel), 0)::int FROM abaixo;

-- name: EhDescendente :one
-- Verdadeiro se @tarefa_id é @ancestral_id ou está abaixo dele: virar filha de si mesma ou de uma descendente (422).
WITH RECURSIVE acima (id, pai) AS (
    SELECT t.id, t.tarefa_pai_id FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.id = sqlc.arg(tarefa_id)::uuid
    UNION
    SELECT t.id, t.tarefa_pai_id FROM tarefas t JOIN acima a ON t.id = a.pai WHERE t.tenant_id = @tenant_id
)
SELECT EXISTS (SELECT 1 FROM acima WHERE id = sqlc.arg(ancestral_id)::uuid)::boolean;

-- name: TemSubtarefaAberta :one
-- Aviso "subtarefas_abertas" ao fechar a pai: só pelas que quem fecha vê (055-A1).
SELECT EXISTS (SELECT 1 FROM tarefas t
               WHERE t.tenant_id = @tenant_id AND t.tarefa_pai_id = @id AND t.status <> 'concluida'
                 AND (t.lista_id IS NULL OR @ve_privado::boolean
                      OR NOT EXISTS (SELECT 1 FROM listas l
                                     JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                                     WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                                       AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                                       WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                                         AND m.usuario_id = @usuario_id::uuid))))::boolean;

-- Checklists (item 12). Item com pai é de um nível só: CriarItemChecklist e EditarItemChecklist só gravam com pai
-- de primeiro nível (e, ao mudar o pai, só item sem filhos); sem linha = 422 (o 404 vem antes, pela BuscarItemChecklist).

-- name: ChecklistsDaTarefa :many
SELECT id, nome, ordem FROM checklists WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id ORDER BY ordem, id;

-- name: ItensDaTarefa :many
-- Todos os itens dos checklists da tarefa: primeiro nível e, abaixo de cada um, os filhos (pai_id), na ordem.
SELECT i.id, i.checklist_id, i.pai_id, i.texto, i.responsavel_id, u.nome AS responsavel_nome, i.feito_em, i.feito_por,
       f.nome AS feito_por_nome, i.ordem
FROM checklist_itens i
JOIN checklists c ON c.tenant_id = i.tenant_id AND c.id = i.checklist_id
LEFT JOIN usuarios u ON u.tenant_id = i.tenant_id AND u.id = i.responsavel_id
LEFT JOIN usuarios f ON f.tenant_id = i.tenant_id AND f.id = i.feito_por
WHERE i.tenant_id = @tenant_id AND c.tarefa_id = @tarefa_id
ORDER BY i.checklist_id, i.pai_id NULLS FIRST, i.ordem, i.id;

-- name: ContarChecklist :many
-- checklist {total, feitos} de cada tarefa.
SELECT c.tarefa_id, count(*) AS total, count(*) FILTER (WHERE i.feito_em IS NOT NULL) AS feitos
FROM checklist_itens i
JOIN checklists c ON c.tenant_id = i.tenant_id AND c.id = i.checklist_id
WHERE i.tenant_id = @tenant_id AND c.tarefa_id = ANY(@tarefa_ids::uuid[])
GROUP BY c.tarefa_id;

-- name: BuscarChecklist :one
SELECT id, tarefa_id, nome, ordem FROM checklists WHERE tenant_id = @tenant_id AND id = @id;

-- name: CriarChecklist :one
INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem)
VALUES (@tenant_id, @tarefa_id, @nome, @ordem)
RETURNING id;

-- name: EditarChecklist :execrows
UPDATE checklists SET nome = coalesce(sqlc.narg(nome), nome), ordem = coalesce(sqlc.narg(ordem), ordem)
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ApagarChecklist :execrows
DELETE FROM checklists WHERE tenant_id = @tenant_id AND id = @id;

-- name: BuscarItemChecklist :one
SELECT i.id, i.checklist_id, c.tarefa_id, i.pai_id, i.feito_em
FROM checklist_itens i
JOIN checklists c ON c.tenant_id = i.tenant_id AND c.id = i.checklist_id
WHERE i.tenant_id = @tenant_id AND i.id = @id;

-- name: CriarItemChecklist :one
-- Pai de outro checklist falha na FK (23503); pai que já tem pai não grava (sem linha).
INSERT INTO checklist_itens (tenant_id, checklist_id, pai_id, texto, responsavel_id, ordem)
SELECT @tenant_id, @checklist_id, sqlc.narg(pai_id), @texto, sqlc.narg(responsavel_id), @ordem
WHERE sqlc.narg(pai_id)::uuid IS NULL
   OR EXISTS (SELECT 1 FROM checklist_itens p
              WHERE p.tenant_id = @tenant_id AND p.id = sqlc.narg(pai_id) AND p.pai_id IS NULL)
RETURNING id;

-- name: EditarItemChecklist :execrows
-- feito = true marca quem e quando (já feito mantém); false limpa. mudar_pai grava o pai, mesmo nulo.
UPDATE checklist_itens i SET
    texto          = coalesce(sqlc.narg(texto), i.texto),
    responsavel_id = CASE WHEN @mudar_responsavel::boolean THEN sqlc.narg(responsavel_id) ELSE i.responsavel_id END,
    feito_em       = CASE sqlc.narg(feito)::boolean WHEN true THEN coalesce(i.feito_em, now()) WHEN false THEN NULL
                          ELSE i.feito_em END,
    feito_por      = CASE sqlc.narg(feito)::boolean WHEN true THEN coalesce(i.feito_por, sqlc.narg(usuario_id)::uuid)
                          WHEN false THEN NULL ELSE i.feito_por END,
    pai_id         = CASE WHEN @mudar_pai::boolean THEN sqlc.narg(pai_id) ELSE i.pai_id END,
    ordem          = coalesce(sqlc.narg(ordem), i.ordem)
WHERE i.tenant_id = @tenant_id AND i.id = sqlc.arg(id)::uuid
  AND (NOT @mudar_pai::boolean OR sqlc.narg(pai_id)::uuid IS NULL
       OR (EXISTS (SELECT 1 FROM checklist_itens p
                   WHERE p.tenant_id = @tenant_id AND p.id = sqlc.narg(pai_id) AND p.pai_id IS NULL AND p.id <> i.id)
           AND NOT EXISTS (SELECT 1 FROM checklist_itens f WHERE f.tenant_id = @tenant_id AND f.pai_id = i.id)));

-- name: ApagarItemChecklist :execrows
-- Os filhos vão junto (cascade).
DELETE FROM checklist_itens WHERE tenant_id = @tenant_id AND id = @id;

-- name: VizinhosChecklist :one
-- Irmãos: os checklists da tarefa.
WITH ref AS (SELECT ordem FROM checklists
             WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND id = sqlc.narg(depois_de_id))
SELECT coalesce((SELECT ordem FROM ref), '')::text AS anterior,
       coalesce((SELECT min(c.ordem) FROM checklists c
                 WHERE c.tenant_id = @tenant_id AND c.tarefa_id = @tarefa_id
                   AND c.id IS DISTINCT FROM sqlc.narg(mover_id)::uuid
                   AND c.ordem > coalesce((SELECT ordem FROM ref), '')), '')::text AS seguinte,
       (sqlc.narg(depois_de_id)::uuid IS NULL OR EXISTS (SELECT 1 FROM ref))::boolean AS achou;

-- name: VizinhosItemChecklist :one
-- Irmãos: os itens do checklist com o mesmo pai (nulo = primeiro nível).
WITH ref AS (SELECT ordem FROM checklist_itens
             WHERE tenant_id = @tenant_id AND checklist_id = @checklist_id
               AND pai_id IS NOT DISTINCT FROM sqlc.narg(pai_id)::uuid AND id = sqlc.narg(depois_de_id))
SELECT coalesce((SELECT ordem FROM ref), '')::text AS anterior,
       coalesce((SELECT min(i.ordem) FROM checklist_itens i
                 WHERE i.tenant_id = @tenant_id AND i.checklist_id = @checklist_id
                   AND i.pai_id IS NOT DISTINCT FROM sqlc.narg(pai_id)::uuid
                   AND i.id IS DISTINCT FROM sqlc.narg(mover_id)::uuid
                   AND i.ordem > coalesce((SELECT ordem FROM ref), '')), '')::text AS seguinte,
       (sqlc.narg(depois_de_id)::uuid IS NULL OR EXISTS (SELECT 1 FROM ref))::boolean AS achou;

-- name: UltimaOrdemChecklist :one
SELECT coalesce(max(ordem), '')::text AS ordem FROM checklists WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id;

-- name: UltimaOrdemItemChecklist :one
SELECT coalesce(max(ordem), '')::text AS ordem
FROM checklist_itens
WHERE tenant_id = @tenant_id AND checklist_id = @checklist_id AND pai_id IS NOT DISTINCT FROM sqlc.narg(pai_id)::uuid;

-- Dependências (item 13): tarefa_id espera por espera_por_id. Consigo mesma falha no CHECK (23514).

-- name: DependenciaFariaCiclo :one
-- Gravar "tarefa espera por espera_por" fecha um ciclo se espera_por já espera (direta ou indiretamente) pela tarefa.
-- Rodar com a tarefa travada (TravarTarefa), na transação que grava.
WITH RECURSIVE alcance (id) AS (
    SELECT @espera_por_id::uuid
    UNION
    SELECT d.espera_por_id FROM tarefas_dependencias d JOIN alcance a ON d.tarefa_id = a.id
    WHERE d.tenant_id = @tenant_id
)
SELECT EXISTS (SELECT 1 FROM alcance WHERE id = @tarefa_id::uuid)::boolean;

-- name: CriarDependencia :execrows
-- 0 = já existia.
INSERT INTO tarefas_dependencias (tenant_id, tarefa_id, espera_por_id)
VALUES (@tenant_id, @tarefa_id, @espera_por_id)
ON CONFLICT DO NOTHING;

-- name: ApagarDependencia :execrows
DELETE FROM tarefas_dependencias WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND espera_por_id = @espera_por_id;

-- name: EsperaPor :many
-- As tarefas pelas quais esta espera.
SELECT t.id, t.descricao, t.status, t.status_id, t.lista_id, t.prazo, t.prioridade, t.responsavel_id,
       r.nome AS responsavel_nome,
       (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')::boolean AS fatal
FROM tarefas_dependencias d
JOIN tarefas t ON t.tenant_id = d.tenant_id AND t.id = d.espera_por_id
LEFT JOIN usuarios r ON r.tenant_id = t.tenant_id AND r.id = t.responsavel_id
WHERE d.tenant_id = @tenant_id AND d.tarefa_id = @tarefa_id
ORDER BY t.prazo ASC NULLS LAST, t.id;

-- name: Bloqueia :many
-- As tarefas que esperam por esta.
SELECT t.id, t.descricao, t.status, t.status_id, t.lista_id, t.prazo, t.prioridade, t.responsavel_id,
       r.nome AS responsavel_nome,
       (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')::boolean AS fatal
FROM tarefas_dependencias d
JOIN tarefas t ON t.tenant_id = d.tenant_id AND t.id = d.tarefa_id
LEFT JOIN usuarios r ON r.tenant_id = t.tenant_id AND r.id = t.responsavel_id
WHERE d.tenant_id = @tenant_id AND d.espera_por_id = @tarefa_id
ORDER BY t.prazo ASC NULLS LAST, t.id;

-- name: EsperaPorAberta :one
-- Aviso "dependencia_aberta" ao fechar a tarefa: só pelas que quem fecha vê (055-A1).
SELECT EXISTS (SELECT 1 FROM tarefas_dependencias d
               JOIN tarefas t ON t.tenant_id = d.tenant_id AND t.id = d.espera_por_id
               WHERE d.tenant_id = @tenant_id AND d.tarefa_id = @tarefa_id AND t.status <> 'concluida'
                 AND (t.lista_id IS NULL OR @ve_privado::boolean
                      OR NOT EXISTS (SELECT 1 FROM listas l
                                     JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                                     WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                                       AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                                       WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                                         AND m.usuario_id = @usuario_id::uuid))))::boolean;

-- name: DesbloqueadasAoFechar :many
-- Ao fechar @tarefa_id: as que esperavam por ela e não esperam por mais nenhuma aberta (tarefa.desbloqueada.v1).
SELECT d.tarefa_id
FROM tarefas_dependencias d
WHERE d.tenant_id = @tenant_id AND d.espera_por_id = @tarefa_id
  AND NOT EXISTS (SELECT 1 FROM tarefas_dependencias o
                  JOIN tarefas t ON t.tenant_id = o.tenant_id AND t.id = o.espera_por_id
                  WHERE o.tenant_id = @tenant_id AND o.tarefa_id = d.tarefa_id AND o.espera_por_id <> @tarefa_id
                    AND t.status <> 'concluida')
ORDER BY d.tarefa_id;

-- Relações (item 14): o par é guardado uma vez, com a < b. Consigo mesma falha no CHECK (23514).

-- name: CriarRelacao :execrows
-- 0 = já existia.
INSERT INTO tarefas_relacoes (tenant_id, tarefa_a_id, tarefa_b_id)
VALUES (@tenant_id, least(@tarefa_id::uuid, @outra_id::uuid), greatest(@tarefa_id::uuid, @outra_id::uuid))
ON CONFLICT DO NOTHING;

-- name: ApagarRelacao :execrows
DELETE FROM tarefas_relacoes
WHERE tenant_id = @tenant_id AND tarefa_a_id = least(@tarefa_id::uuid, @outra_id::uuid)
  AND tarefa_b_id = greatest(@tarefa_id::uuid, @outra_id::uuid);

-- name: Relacionadas :many
SELECT t.id, t.descricao, t.status, t.status_id, t.lista_id, t.prazo, t.prioridade, t.responsavel_id,
       r.nome AS responsavel_nome,
       (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')::boolean AS fatal
FROM tarefas_relacoes rel
JOIN tarefas t ON t.tenant_id = rel.tenant_id
 AND t.id = CASE WHEN rel.tarefa_a_id = @tarefa_id THEN rel.tarefa_b_id ELSE rel.tarefa_a_id END
LEFT JOIN usuarios r ON r.tenant_id = t.tenant_id AND r.id = t.responsavel_id
WHERE rel.tenant_id = @tenant_id AND (rel.tarefa_a_id = @tarefa_id OR rel.tarefa_b_id = @tarefa_id)
ORDER BY t.id;

-- Comentários (item 15). Editar texto e apagar só pelo autor (autor_id no WHERE; sem linha = não é dele ou não existe).

-- name: ComentariosDaTarefa :many
-- Os da tarefa (com as respostas), mais antigos primeiro; a tela monta a thread pelo pai_id.
SELECT c.id, c.pai_id, c.autor_id, a.nome AS autor_nome, c.texto, c.mencionados, c.atribuido_a,
       c.resolvido_em, c.resolvido_por, c.editado_em, c.criado_em
FROM tarefas_comentarios c
LEFT JOIN usuarios a ON a.tenant_id = c.tenant_id AND a.id = c.autor_id
WHERE c.tenant_id = @tenant_id AND c.tarefa_id = @tarefa_id
ORDER BY c.criado_em, c.id
LIMIT 500;

-- name: RespostasDoComentario :many
SELECT c.id, c.pai_id, c.autor_id, a.nome AS autor_nome, c.texto, c.mencionados, c.atribuido_a,
       c.resolvido_em, c.resolvido_por, c.editado_em, c.criado_em
FROM tarefas_comentarios c
LEFT JOIN usuarios a ON a.tenant_id = c.tenant_id AND a.id = c.autor_id
WHERE c.tenant_id = @tenant_id AND c.pai_id = @pai_id
ORDER BY c.criado_em, c.id;

-- name: BuscarComentario :one
-- As colunas da ComentariosDaTarefa e, no fim, a tarefa.
SELECT c.id, c.pai_id, c.autor_id, a.nome AS autor_nome, c.texto, c.mencionados, c.atribuido_a,
       c.resolvido_em, c.resolvido_por, c.editado_em, c.criado_em, c.tarefa_id
FROM tarefas_comentarios c
LEFT JOIN usuarios a ON a.tenant_id = c.tenant_id AND a.id = c.autor_id
WHERE c.tenant_id = @tenant_id AND c.id = @id;

-- name: CriarComentario :one
-- A resposta à resposta vira resposta ao pai dela (um nível). Pai de outra tarefa falha na FK (23503). Sem linha: a
-- Idempotency-Key já criou um nesta tarefa (ComentarioPorChave o devolve).
INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, pai_id, autor_id, texto, mencionados, atribuido_a,
                                 chave_idempotencia)
VALUES (@tenant_id, @tarefa_id,
        coalesce((SELECT p.pai_id FROM tarefas_comentarios p
                  WHERE p.tenant_id = @tenant_id AND p.id = sqlc.narg(pai_id)::uuid), sqlc.narg(pai_id)::uuid),
        sqlc.narg(autor_id), @texto, @mencionados::uuid[], sqlc.narg(atribuido_a), sqlc.narg(chave_idempotencia))
ON CONFLICT (tenant_id, tarefa_id, chave_idempotencia) DO NOTHING
RETURNING id, pai_id, criado_em;

-- name: NomesDosAvisosDeComentario :many
-- Os nomes dos avisos de comentário da tarefa (055-B, item 15): 'mencao' = os mencionados de todos os comentários,
-- 'atribuido' = os atribuídos dos ainda não resolvidos; distintos e na ordem do nome, para o título ser estável.
SELECT x.tipo::text AS tipo, u.nome
FROM (SELECT 'mencao' AS tipo, m.id AS usuario_id
      FROM tarefas_comentarios c CROSS JOIN unnest(c.mencionados) AS m(id)
      WHERE c.tenant_id = @tenant_id AND c.tarefa_id = @tarefa_id
      UNION
      SELECT 'atribuido', c.atribuido_a
      FROM tarefas_comentarios c
      WHERE c.tenant_id = @tenant_id AND c.tarefa_id = @tarefa_id AND c.atribuido_a IS NOT NULL
        AND c.resolvido_em IS NULL) x
JOIN usuarios u ON u.tenant_id = @tenant_id AND u.id = x.usuario_id
ORDER BY x.tipo, u.nome, u.id;

-- name: ComentarioPorChave :one
SELECT id FROM tarefas_comentarios
WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND chave_idempotencia = @chave_idempotencia;

-- name: EditarComentario :execrows
UPDATE tarefas_comentarios SET
    texto       = coalesce(sqlc.narg(texto), texto),
    mencionados = coalesce(sqlc.narg(mencionados)::uuid[], mencionados),
    editado_em  = CASE WHEN sqlc.narg(texto)::text IS NOT NULL THEN now() ELSE editado_em END
WHERE tenant_id = @tenant_id AND id = @id AND autor_id = @autor_id;

-- name: AtribuirComentario :execrows
-- Quem vê a tarefa atribui (ou tira, com nulo); não é só o autor.
UPDATE tarefas_comentarios SET atribuido_a = sqlc.narg(atribuido_a) WHERE tenant_id = @tenant_id AND id = @id;

-- name: ResolverComentario :execrows
-- resolvido = true grava quem e quando (já resolvido mantém); false reabre.
UPDATE tarefas_comentarios SET
    resolvido_em  = CASE WHEN @resolvido::boolean THEN coalesce(resolvido_em, now()) END,
    resolvido_por = CASE WHEN @resolvido::boolean THEN coalesce(resolvido_por, sqlc.narg(usuario_id)::uuid) END
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ApagarComentario :execrows
-- As respostas, reações e anexos do comentário vão junto (cascade).
DELETE FROM tarefas_comentarios WHERE tenant_id = @tenant_id AND id = @id AND autor_id = @autor_id;

-- name: ReagirComentario :execrows
-- 0 = já tinha reagido com esse emoji. Emoji fora da lista: 23514.
INSERT INTO tarefas_comentarios_reacoes (tenant_id, comentario_id, usuario_id, emoji)
VALUES (@tenant_id, @comentario_id, @usuario_id, @emoji)
ON CONFLICT DO NOTHING;

-- name: TirarReacao :execrows
DELETE FROM tarefas_comentarios_reacoes
WHERE tenant_id = @tenant_id AND comentario_id = @comentario_id AND usuario_id = @usuario_id AND emoji = @emoji;

-- name: ReacoesDaTarefa :many
-- Por comentário e emoji: quem reagiu.
SELECT r.comentario_id, r.emoji, array_agg(r.usuario_id ORDER BY r.criado_em, r.usuario_id)::uuid[] AS usuarios
FROM tarefas_comentarios_reacoes r
JOIN tarefas_comentarios c ON c.tenant_id = r.tenant_id AND c.id = r.comentario_id
WHERE r.tenant_id = @tenant_id AND c.tarefa_id = @tarefa_id
GROUP BY r.comentario_id, r.emoji
ORDER BY r.comentario_id, min(r.criado_em), r.emoji;

-- Anexos (item 16): o arquivo é a mídia (decisão 008); a mesma mídia não vira dois anexos (UNIQUE midia_id).

-- name: CriarAnexo :one
-- Comentário de outra tarefa falha na FK (23503). Sem linha: a Idempotency-Key já criou um nesta tarefa
-- (AnexoPorChave o devolve).
INSERT INTO tarefas_anexos (tenant_id, tarefa_id, comentario_id, midia_id, nome, enviado_por, chave_idempotencia)
VALUES (@tenant_id, @tarefa_id, sqlc.narg(comentario_id), @midia_id, @nome, sqlc.narg(enviado_por),
        sqlc.narg(chave_idempotencia))
ON CONFLICT (tenant_id, tarefa_id, chave_idempotencia) DO NOTHING
RETURNING id, criado_em;

-- name: CriarAnexosEmLote :many
-- 055-F2: até 5 anexos do envio multipart (Arquivo/Assinatura) numa consulta, sem Idempotency-Key — o envio não se
-- repete por anexo. midia_id é único por tenant (0116), então devolve para religar ao destino sem depender da ordem.
INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome)
SELECT @tenant_id, @tarefa_id, a.midia_id, a.nome
FROM (SELECT unnest(@midia_ids::uuid[]) AS midia_id, unnest(@nomes::text[]) AS nome) AS a
RETURNING id, midia_id;

-- name: AnexoPorChave :one
SELECT id FROM tarefas_anexos
WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND chave_idempotencia = @chave_idempotencia;

-- name: LigarAnexosAoComentario :execrows
-- anexoIds[] do POST de comentário: só anexos da tarefa ainda soltos.
UPDATE tarefas_anexos SET comentario_id = @comentario_id
WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND id = ANY(@anexo_ids::uuid[]) AND comentario_id IS NULL;

-- name: AnexosDaTarefa :many
SELECT a.id, a.comentario_id, a.midia_id, a.nome, m.mime, coalesce(m.tamanho, 0)::bigint AS tamanho,
       a.enviado_por, coalesce(u.nome, '')::text AS enviado_por_nome, a.criado_em
FROM tarefas_anexos a
JOIN midias m ON m.tenant_id = a.tenant_id AND m.id = a.midia_id
LEFT JOIN usuarios u ON u.tenant_id = a.tenant_id AND u.id = a.enviado_por
WHERE a.tenant_id = @tenant_id AND a.tarefa_id = @tarefa_id
ORDER BY a.criado_em, a.id;

-- name: BuscarAnexo :one
SELECT a.id, a.tarefa_id, a.comentario_id, a.midia_id, a.nome, m.mime, coalesce(m.tamanho, 0)::bigint AS tamanho,
       a.enviado_por
FROM tarefas_anexos a
JOIN midias m ON m.tenant_id = a.tenant_id AND m.id = a.midia_id
WHERE a.tenant_id = @tenant_id AND a.id = @id;

-- name: ApagarAnexo :one
DELETE FROM tarefas_anexos WHERE tenant_id = @tenant_id AND id = @id RETURNING midia_id, tarefa_id;

-- Recorrência (item 21): a próxima nasce da anterior com origem 'recorrencia' e chave_origem = id da anterior; o
-- UNIQUE (tenant_id, origem, chave_origem) garante uma só por ciclo. O status_id vem da PrimeiroStatusDoGrupo.

-- name: CriarRecorrencia :one
-- Copia da anterior o que é dela; responsável e descrição rica só quando marcados (nulos = não copia). Sem linha: o
-- ciclo já gerou a próxima.
INSERT INTO tarefas (tenant_id, descricao, responsavel_id, prioridade, prazo, precisa_ajuda, cliente_id, processo_id,
                     audiencia_id, movimentacao_id, origem, motivo, chave_origem, criada_por, tipo, inicio, duracao_min,
                     contato_id, link_reuniao, testemunha_id, lista_id, status_id, tarefa_pai_id, tipo_id,
                     descricao_rica, prazo_com_hora, estimativa_min, pontos, ordem, recorrencia)
SELECT a.tenant_id, a.descricao, sqlc.narg(responsavel_id), a.prioridade, sqlc.narg(prazo), a.precisa_ajuda,
       a.cliente_id, a.processo_id, a.audiencia_id, a.movimentacao_id, 'recorrencia', @motivo, a.id::text,
       sqlc.narg(criada_por), a.tipo, sqlc.narg(inicio), a.duracao_min, a.contato_id, a.link_reuniao, a.testemunha_id,
       a.lista_id, @status_id, a.tarefa_pai_id, a.tipo_id, sqlc.narg(descricao_rica), a.prazo_com_hora,
       a.estimativa_min, a.pontos, sqlc.narg(ordem), a.recorrencia
FROM tarefas a
WHERE a.tenant_id = @tenant_id AND a.id = @anterior_id
ON CONFLICT (tenant_id, origem, chave_origem) DO NOTHING
RETURNING id;

-- name: ReabrirRecorrencia :execrows
-- acao "reabrir": a mesma tarefa volta a não iniciada com as datas do ciclo novo.
UPDATE tarefas SET
    status        = 'pendente',
    status_id     = @status_id,
    concluida_em  = NULL,
    concluida_por = NULL,
    prazo         = sqlc.narg(prazo),
    inicio        = sqlc.narg(inicio),
    atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- Histórico (item 17): uma linha por campo mudado, na transação da escrita. campo = nome do campo no contrato
-- (statusId, responsaveis, prazo, listaId…).

-- name: InserirHistorico :execrows
-- campos[i], antes[i] e depois[i] formam uma linha; todas com o mesmo autor, fonte e hora.
INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, autor_id, fonte)
SELECT @tenant_id, @tarefa_id, h.campo, h.antes, h.depois, sqlc.narg(autor_id), @fonte
FROM (SELECT unnest(@campos::text[]) AS campo, unnest(@antes::jsonb[]) AS antes,
             unnest(@depois::jsonb[]) AS depois) AS h;

-- name: PrioridadeJaDefinida :one
-- Spec 055-L1: alguém já definiu a prioridade (mudou depois, ou escolheu a média de propósito ao criar, que grava a
-- linha com antes nulo); o triar não troca a média que tem essa linha.
SELECT EXISTS (SELECT 1 FROM tarefas_historico
               WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND campo = 'prioridade')::bool;

-- name: HistoricoDoStatus :many
-- As trocas de status da tarefa, mais antigas primeiro (tempo em status, item 18). A passagem do ClickUp (pessoa sem autor,
-- ImportarPassagens) só vale até a primeira troca feita no próprio NM: dali em diante quem diz o status é o NM.
SELECT h.antes, h.depois, h.em
FROM tarefas_historico h
WHERE h.tenant_id = @tenant_id AND h.tarefa_id = @tarefa_id AND h.campo = 'statusId'
  AND NOT (h.fonte = 'pessoa' AND h.autor_id IS NULL AND EXISTS (
      SELECT 1 FROM tarefas_historico n
      WHERE n.tenant_id = h.tenant_id AND n.tarefa_id = h.tarefa_id AND n.campo = 'statusId' AND n.em <= h.em
        AND (n.fonte IN ('agente', 'automacao') OR (n.fonte = 'pessoa' AND n.autor_id IS NOT NULL))))
ORDER BY h.em, h.id;

-- name: AtividadeDaTarefa :many
-- Comentários e histórico juntos, do mais novo para o mais velho; filtro tudo|comentarios|historico. Cursor: o (em,
-- id) da última linha da página anterior (antes_em nulo = primeira página). No histórico, texto vem vazio.
SELECT x.tipo, x.id, x.em, x.autor_id, a.nome AS autor_nome, coalesce(x.texto, '')::text AS texto, x.pai_id, x.mencionados, x.atribuido_a,
       x.resolvido_em, x.resolvido_por, x.editado_em, x.campo, x.antes, x.depois, x.fonte
FROM (
    SELECT 'comentario'::text AS tipo, c.id, c.criado_em AS em, c.autor_id, c.texto, c.pai_id, c.mencionados,
           c.atribuido_a, c.resolvido_em, c.resolvido_por, c.editado_em,
           NULL::text AS campo, NULL::jsonb AS antes, NULL::jsonb AS depois, NULL::text AS fonte
    FROM tarefas_comentarios c
    WHERE c.tenant_id = @tenant_id AND c.tarefa_id = @tarefa_id AND @filtro::text IN ('tudo', 'comentarios')
    UNION ALL
    SELECT 'historico'::text, h.id, h.em, h.autor_id, NULL::text, NULL::uuid, NULL::uuid[], NULL::uuid,
           NULL::timestamptz, NULL::uuid, NULL::timestamptz, h.campo, h.antes, h.depois, h.fonte
    FROM tarefas_historico h
    WHERE h.tenant_id = @tenant_id AND h.tarefa_id = @tarefa_id AND @filtro::text IN ('tudo', 'historico')
) x
LEFT JOIN usuarios a ON a.tenant_id = @tenant_id AND a.id = x.autor_id
WHERE sqlc.narg(antes_em)::timestamptz IS NULL OR (x.em, x.id) < (sqlc.narg(antes_em)::timestamptz, sqlc.narg(antes_id)::uuid)
ORDER BY x.em DESC, x.id DESC
LIMIT @limite;

-- Spec 055-C (ClickNM, campos personalizados). Todas filtram tenant_id; dono, lista, tarefa ou usuário de outro tenant
-- falha na FK composta (23503); nome repetido no dono entre os não apagados, 23505. O valor é conferido por tipo no Go;
-- aqui só o que o banco garante sozinho. Usuário da equipe: Donos.Nomes (como os mencionados da 055-B).

-- name: CriarCampo :one
-- Dono: no máximo um de espaco_id, pasta_id, lista_id (nenhum = campo do escritório). Sem linha: a Idempotency-Key
-- já criou um (CampoPorChave o devolve).
INSERT INTO campos (tenant_id, nome, tipo, config, descricao, obrigatorio, espaco_id, pasta_id, lista_id, ordem,
                    criado_por, chave_idempotencia)
VALUES (@tenant_id, @nome, @tipo, @config, sqlc.narg(descricao), @obrigatorio, sqlc.narg(espaco_id),
        sqlc.narg(pasta_id), sqlc.narg(lista_id), sqlc.narg(ordem), sqlc.narg(criado_por), sqlc.narg(chave))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING *;

-- name: CriarCamposEmLote :many
-- Copia vários campos próprios de um nó de uma vez (055-A2: duplicar e aplicar template, sem query dentro de for).
-- Sem Idempotency-Key: duplicar e template não repetem por chave.
INSERT INTO campos (tenant_id, nome, tipo, config, descricao, obrigatorio, espaco_id, pasta_id, lista_id, ordem, criado_por)
SELECT @tenant_id, c.nome, c.tipo, c.config, nullif(c.descricao, ''), c.obrigatorio, sqlc.narg(espaco_id),
       sqlc.narg(pasta_id), sqlc.narg(lista_id), nullif(c.ordem, ''), sqlc.narg(criado_por)
FROM (SELECT unnest(@nomes::text[]) AS nome, unnest(@tipos::text[]) AS tipo, unnest(@configs::jsonb[]) AS config,
             unnest(@descricoes::text[]) AS descricao, unnest(@obrigatorios::boolean[]) AS obrigatorio,
             unnest(@ordens::text[]) AS ordem) AS c
RETURNING id;

-- name: CampoPorChave :one
SELECT * FROM campos WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: BuscarCampo :one
-- Também o da lixeira (Restaurar e o 404 decidem no Go pelo apagado_em).
SELECT * FROM campos WHERE tenant_id = @tenant_id AND id = @id;

-- name: TravarCampo :one
-- A linha travada até o fim da transação: a config de antes (opções removidas) sem corrida com outra edição.
SELECT * FROM campos WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL FOR UPDATE;

-- name: EditarCampo :one
-- Campo nulo = não muda; mudar_descricao = true grava a descrição, mesmo nula. O tipo e o dono não mudam. Sem linha:
-- não existe ou está na lixeira.
UPDATE campos SET
    nome          = coalesce(sqlc.narg(nome), nome),
    config        = coalesce(sqlc.narg(config), config),
    descricao     = CASE WHEN @mudar_descricao::boolean THEN sqlc.narg(descricao) ELSE descricao END,
    obrigatorio   = coalesce(sqlc.narg(obrigatorio), obrigatorio),
    ordem         = coalesce(sqlc.narg(ordem), ordem),
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL
RETURNING *;

-- name: ApagarCampo :execrows
-- Vai para a lixeira guardando os valores. Sem confirmar, só apaga o campo sem valores (update condicional); 0 = não
-- existe, já está na lixeira ou tem valores (o 409 conta pela ContarValoresDoCampo).
UPDATE campos c SET apagado_em = now(), atualizado_em = now()
WHERE c.tenant_id = @tenant_id AND c.id = @id AND c.apagado_em IS NULL
  AND (@confirmar::boolean
       OR NOT EXISTS (SELECT 1 FROM tarefas_campos_valores v WHERE v.tenant_id = c.tenant_id AND v.campo_id = c.id));

-- name: RestaurarCampo :one
-- Volta com os valores. Sem linha: não existe ou não está na lixeira; outro campo com o mesmo nome no dono: 23505.
UPDATE campos SET apagado_em = NULL, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NOT NULL
RETURNING *;

-- name: ListarCampos :many
-- O gerenciador central: os fora da lixeira (apagados = false) ou os da lixeira (true), com onde cada um é usado: o
-- dono (os três nulos = escritório; dono_nome vazio), as listas a que foi acrescentado e as tarefas com valor. Fora da
-- lixeira, sem os de nó apagado ou arquivado (055-A2).
SELECT c.id, c.nome, c.tipo, c.config, c.descricao, c.obrigatorio, c.espaco_id, c.pasta_id, c.lista_id,
       coalesce(e.nome, p.nome, l.nome, '')::text AS dono_nome, c.ordem, c.apagado_em, c.criado_em, c.atualizado_em,
       (SELECT count(*) FROM campos_listas cl WHERE cl.tenant_id = c.tenant_id AND cl.campo_id = c.id) AS listas,
       (SELECT count(*) FROM tarefas_campos_valores v WHERE v.tenant_id = c.tenant_id AND v.campo_id = c.id) AS valores
FROM campos c
LEFT JOIN espacos e ON e.tenant_id = c.tenant_id AND e.id = c.espaco_id
LEFT JOIN pastas p ON p.tenant_id = c.tenant_id AND p.id = c.pasta_id
LEFT JOIN listas l ON l.tenant_id = c.tenant_id AND l.id = c.lista_id
WHERE c.tenant_id = @tenant_id AND (c.apagado_em IS NOT NULL) = @apagados::boolean
  AND (@apagados::boolean OR (e.apagado_em IS NULL AND p.apagado_em IS NULL AND l.apagado_em IS NULL
                              AND e.arquivado_em IS NULL AND p.arquivado_em IS NULL AND l.arquivado_em IS NULL))
ORDER BY lower(c.nome), c.id
LIMIT 1000;

-- name: CamposEmVigorDaLista :many
-- Os do espaço, da pasta e da própria lista, mais os acrescentados (campos_listas), sem os da lixeira nem os de nó na
-- lixeira; o acrescentado de nó arquivado também sai (055-A2; o da própria linhagem fica: a lista segue usável). Um campo herdado
-- que também foi acrescentado vem uma vez, com a origem herdada (tirá-lo da lista é 422). Ordem: espaço, pasta, lista,
-- acrescentados; dentro de cada um, a ordem do campo (ou a da lista, no acrescentado) e a criação.
WITH no AS (
    SELECT l.id AS lista_id, l.espaco_id, l.pasta_id FROM listas l WHERE l.tenant_id = @tenant_id AND l.id = @lista_id
), em_vigor AS (
    SELECT c.id AS campo_id, 1 AS nivel, c.ordem FROM campos c JOIN no ON c.espaco_id = no.espaco_id
    WHERE c.tenant_id = @tenant_id
    UNION ALL
    SELECT c.id, 2, c.ordem FROM campos c JOIN no ON c.pasta_id = no.pasta_id WHERE c.tenant_id = @tenant_id
    UNION ALL
    SELECT c.id, 3, c.ordem FROM campos c JOIN no ON c.lista_id = no.lista_id WHERE c.tenant_id = @tenant_id
    UNION ALL
    SELECT cl.campo_id, 4, cl.ordem FROM campos_listas cl WHERE cl.tenant_id = @tenant_id AND cl.lista_id = @lista_id
), um AS (
    SELECT DISTINCT ON (ev.campo_id) ev.campo_id, ev.nivel, ev.ordem FROM em_vigor ev ORDER BY ev.campo_id, ev.nivel
)
SELECT c.id, c.nome, c.tipo, c.config, c.descricao, c.obrigatorio, c.espaco_id, c.pasta_id, c.lista_id,
       (CASE um.nivel WHEN 1 THEN 'espaco' WHEN 2 THEN 'pasta' WHEN 3 THEN 'lista' ELSE 'adicionado' END)::text AS origem
FROM um
JOIN campos c ON c.tenant_id = @tenant_id AND c.id = um.campo_id
LEFT JOIN espacos de ON de.tenant_id = c.tenant_id AND de.id = c.espaco_id
LEFT JOIN pastas dp ON dp.tenant_id = c.tenant_id AND dp.id = c.pasta_id
LEFT JOIN listas dl ON dl.tenant_id = c.tenant_id AND dl.id = c.lista_id
WHERE c.apagado_em IS NULL AND de.apagado_em IS NULL AND dp.apagado_em IS NULL AND dl.apagado_em IS NULL
  AND (um.nivel < 4 OR (de.arquivado_em IS NULL AND dp.arquivado_em IS NULL AND dl.arquivado_em IS NULL))
ORDER BY um.nivel, um.ordem NULLS LAST, c.criado_em, c.id
LIMIT 500;

-- name: AdicionarCampoNaLista :execrows
-- "Adicionar existente". 0 = já estava na lista (o PUT repetido dá o mesmo resultado).
INSERT INTO campos_listas (tenant_id, campo_id, lista_id, ordem)
VALUES (@tenant_id, @campo_id, @lista_id, sqlc.narg(ordem))
ON CONFLICT DO NOTHING;

-- name: TirarCampoDaLista :execrows
-- 0 = não estava acrescentado (o herdado não sai por aqui: 422 no Go pela origem).
DELETE FROM campos_listas WHERE tenant_id = @tenant_id AND campo_id = @campo_id AND lista_id = @lista_id;

-- name: GravarValorCampo :one
-- Upsert do valor; antes = o valor anterior (nulo = não tinha), para o histórico. A tarefa está travada
-- (TravarTarefa), então o antes não corre com outra escrita.
WITH anterior AS (
    SELECT valor FROM tarefas_campos_valores
    WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND campo_id = @campo_id
)
INSERT INTO tarefas_campos_valores (tenant_id, tarefa_id, campo_id, valor, atualizado_por)
VALUES (@tenant_id, @tarefa_id, @campo_id, @valor, sqlc.narg(atualizado_por))
ON CONFLICT (tenant_id, tarefa_id, campo_id) DO UPDATE
    SET valor = excluded.valor, atualizado_por = excluded.atualizado_por, atualizado_em = now()
RETURNING valor, atualizado_em, (SELECT valor FROM anterior) AS antes;

-- name: GravarValoresCamposEmLote :exec
-- 055-F2: os campos tipo arquivos que o envio preenche, numa consulta (sem query dentro de for). Sem histórico
-- (como já era antes desta query, no laço por campo que ela substitui).
INSERT INTO tarefas_campos_valores (tenant_id, tarefa_id, campo_id, valor, atualizado_por)
SELECT @tenant_id, @tarefa_id, v.campo_id, v.valor, sqlc.narg(atualizado_por)
FROM (SELECT unnest(@campo_ids::uuid[]) AS campo_id, unnest(@valores::jsonb[]) AS valor) AS v
ON CONFLICT (tenant_id, tarefa_id, campo_id) DO UPDATE
    SET valor = excluded.valor, atualizado_por = excluded.atualizado_por, atualizado_em = now();

-- name: ApagarValorCampo :one
-- Devolve o valor apagado (o antes do histórico). Sem linha: não tinha valor.
DELETE FROM tarefas_campos_valores
WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND campo_id = @campo_id
RETURNING valor;

-- name: ValoresDaTarefa :many
-- Todos os valores gravados; o Go mostra só os dos campos em vigor na lista da tarefa.
SELECT campo_id, valor, atualizado_por, atualizado_em
FROM tarefas_campos_valores
WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id;

-- name: ContarValoresDoCampo :one
SELECT count(*) FROM tarefas_campos_valores WHERE tenant_id = @tenant_id AND campo_id = @campo_id;

-- name: LimparOpcoesRemovidas :many
-- Opções apagadas de lista_suspensa (valor = id da opção) ou etiquetas (valor = ids): a etiqueta removida sai do
-- array, e o valor que fica vazio (ou a lista suspensa com a opção) é apagado. Uma linha no histórico por tarefa
-- (campo "campo:<id>"), na mesma transação; devolve as tarefas afetadas para o evento.
WITH alvo AS (
    SELECT v.tarefa_id, v.valor AS antes,
           nullif(CASE WHEN jsonb_typeof(v.valor) = 'array' THEN v.valor - @opcoes::text[] END, '[]'::jsonb)::jsonb AS depois
    FROM tarefas_campos_valores v
    WHERE v.tenant_id = @tenant_id AND v.campo_id = @campo_id AND v.valor ?| @opcoes::text[]
    FOR UPDATE
), apagados AS (
    DELETE FROM tarefas_campos_valores v USING alvo a
    WHERE v.tenant_id = @tenant_id AND v.campo_id = @campo_id AND v.tarefa_id = a.tarefa_id AND a.depois IS NULL
), mudados AS (
    UPDATE tarefas_campos_valores v SET valor = a.depois, atualizado_por = sqlc.narg(autor_id), atualizado_em = now()
    FROM alvo a
    WHERE v.tenant_id = @tenant_id AND v.campo_id = @campo_id AND v.tarefa_id = a.tarefa_id AND a.depois IS NOT NULL
), historico AS (
    INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, autor_id, fonte)
    SELECT @tenant_id, a.tarefa_id, 'campo:' || sqlc.arg(campo_id)::uuid::text, a.antes, a.depois, sqlc.narg(autor_id), @fonte
    FROM alvo a
)
SELECT a.tarefa_id, a.antes, a.depois FROM alvo a ORDER BY a.tarefa_id;

-- name: Votar :execrows
-- 0 = já tinha votado.
INSERT INTO campos_votos (tenant_id, campo_id, tarefa_id, usuario_id)
VALUES (@tenant_id, @campo_id, @tarefa_id, @usuario_id)
ON CONFLICT DO NOTHING;

-- name: Desvotar :execrows
DELETE FROM campos_votos
WHERE tenant_id = @tenant_id AND campo_id = @campo_id AND tarefa_id = @tarefa_id AND usuario_id = @usuario_id;

-- name: QuemVotou :many
-- Por campo de votação da tarefa: quem votou, na ordem do voto.
SELECT campo_id, array_agg(usuario_id ORDER BY criado_em, usuario_id)::uuid[] AS usuarios
FROM campos_votos
WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id
GROUP BY campo_id;

-- name: CamposDeRelacao :many
-- Dos campos citados numa página da Atividade, os do tipo relacao (mesmo na lixeira): o valor deles cita tarefas.
SELECT id FROM campos WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) AND tipo = 'relacao';

-- name: AnexosDaTarefaEntre :many
-- Valor do tipo arquivos: dos ids dados, os que são anexos desta tarefa.
SELECT id FROM tarefas_anexos WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND id = ANY(@ids::uuid[]);

-- name: AcessoDasTarefas :many
-- Valor do tipo relacao: as tarefas dadas com a lista e o espaço, para o Go aplicar a regra da AcessoDaTarefa (055-A1)
-- e a listaId da config. O id que não volta é de outro tenant ou foi apagado.
SELECT t.id, t.lista_id, coalesce(e.privado, false)::boolean AS espaco_privado,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = t.tenant_id AND m.espaco_id = l.espaco_id AND m.usuario_id = @usuario_id)::boolean AS membro
FROM tarefas t
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
WHERE t.tenant_id = @tenant_id AND t.id = ANY(@ids::uuid[]);

-- Spec 055-D (ClickNM, visualizações Lista e Quadro). Todas filtram tenant_id; nó ou usuário de outro tenant falha na
-- FK composta (23503). O dono vem em espaco_id, pasta_id ou lista_id (no máximo um; os três nulos = escritório). A
-- config é validada no Go; a consulta das tarefas é o montador da decisão 025, fora do sqlc. Privada de outra pessoa
-- não volta (404); protegida só o criador mexe, ou admin e gestor (ve_todos) quando é da equipe (403, decidido no Go
-- pela BuscarVisualizacao quando a escrita volta sem linha).

-- name: ListarVisualizacoes :many
-- As do nó que a pessoa vê: a privada só para quem criou. Fixadas primeiro; depois a ordem manual (as padrões da
-- lista nascem sem ordem e vêm antes) e a criação.
SELECT v.*
FROM visualizacoes v
WHERE v.tenant_id = @tenant_id
  AND (NOT v.privada OR v.criada_por = @usuario_id)
  AND (v.espaco_id = sqlc.narg(espaco_id)::uuid OR v.pasta_id = sqlc.narg(pasta_id)::uuid
       OR v.lista_id = sqlc.narg(lista_id)::uuid
       OR (sqlc.narg(espaco_id)::uuid IS NULL AND sqlc.narg(pasta_id)::uuid IS NULL AND sqlc.narg(lista_id)::uuid IS NULL
           AND v.espaco_id IS NULL AND v.pasta_id IS NULL AND v.lista_id IS NULL))
ORDER BY v.fixada DESC, v.ordem ASC NULLS FIRST, v.criado_em, v.id
LIMIT 200;

-- name: BuscarVisualizacao :one
-- Sem linha: não existe, é de outro tenant ou é privada de outra pessoa (404).
SELECT * FROM visualizacoes
WHERE tenant_id = @tenant_id AND id = @id AND (NOT privada OR criada_por = @usuario_id);

-- name: UltimaOrdemVisualizacao :one
-- A maior ordem do nó (a nova vai depois, pela ChaveEntre); vazio = nenhuma com ordem.
SELECT coalesce(max(ordem), '')::text AS ordem
FROM visualizacoes
WHERE tenant_id = @tenant_id AND espaco_id IS NOT DISTINCT FROM sqlc.narg(espaco_id)::uuid
  AND pasta_id IS NOT DISTINCT FROM sqlc.narg(pasta_id)::uuid AND lista_id IS NOT DISTINCT FROM sqlc.narg(lista_id)::uuid;

-- name: CriarVisualizacao :one
-- Nasce sem padrão (a padrão é trocada pela TrocarPadraoVisualizacao). Sem linha: a Idempotency-Key já criou uma
-- (VisualizacaoPorChave a devolve).
INSERT INTO visualizacoes (tenant_id, tipo, nome, espaco_id, pasta_id, lista_id, config, privada, protegida, fixada,
                           salvar_sozinho, criada_por, ordem, chave_idempotencia)
VALUES (@tenant_id, @tipo, @nome, sqlc.narg(espaco_id), sqlc.narg(pasta_id), sqlc.narg(lista_id), @config, @privada,
        @protegida, @fixada, @salvar_sozinho, @criada_por, sqlc.narg(ordem), sqlc.narg(chave))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING *;

-- name: VisualizacaoPorChave :one
SELECT * FROM visualizacoes WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: EditarVisualizacao :one
-- Campo nulo = não muda; o tipo, o dono, a padrão e a "Minhas tarefas" não mudam por aqui. Update condicional: sem
-- linha = não existe, privada de outra pessoa (404) ou protegida sem permissão (403).
UPDATE visualizacoes SET
    nome           = coalesce(sqlc.narg(nome), nome),
    config         = coalesce(sqlc.narg(config), config),
    privada        = coalesce(sqlc.narg(privada), privada),
    protegida      = coalesce(sqlc.narg(protegida), protegida),
    fixada         = coalesce(sqlc.narg(fixada), fixada),
    salvar_sozinho = coalesce(sqlc.narg(salvar_sozinho), salvar_sozinho),
    ordem          = coalesce(sqlc.narg(ordem), ordem),
    atualizado_em  = now()
WHERE tenant_id = @tenant_id AND id = @id
  AND (NOT privada OR criada_por = @usuario_id)
  AND (NOT protegida OR criada_por = @usuario_id OR (@ve_todos::boolean AND NOT privada))
RETURNING *;

-- name: ApagarVisualizacao :execrows
-- 0 = não existe, privada de outra pessoa (404) ou protegida sem permissão (403).
DELETE FROM visualizacoes
WHERE tenant_id = @tenant_id AND id = @id
  AND (NOT privada OR criada_por = @usuario_id)
  AND (NOT protegida OR criada_por = @usuario_id OR (@ve_todos::boolean AND NOT privada));

-- name: TrocarPadraoVisualizacao :one
-- padrao = true marca esta e tira a padrão anterior do mesmo nó no mesmo comando (o CTE roda antes, porque o
-- UPDATE o lê); false só tira. Mesma permissão da EditarVisualizacao; sem linha = 404 ou 403. Duas trocas ao mesmo
-- tempo no nó: a segunda pode dar 23505 (uq_visualizacoes_padrao).
WITH alvo AS (
    SELECT a.id, a.espaco_id, a.pasta_id, a.lista_id
    FROM visualizacoes a
    WHERE a.tenant_id = @tenant_id AND a.id = @id
      AND (NOT a.privada OR a.criada_por = @usuario_id)
      AND (NOT a.protegida OR a.criada_por = @usuario_id OR (@ve_todos::boolean AND NOT a.privada))
    FOR UPDATE
), tirada AS (
    UPDATE visualizacoes o SET padrao = false, atualizado_em = now()
    FROM alvo
    WHERE @padrao::boolean AND o.tenant_id = @tenant_id AND o.padrao AND o.id <> alvo.id
      AND o.espaco_id IS NOT DISTINCT FROM alvo.espaco_id AND o.pasta_id IS NOT DISTINCT FROM alvo.pasta_id
      AND o.lista_id IS NOT DISTINCT FROM alvo.lista_id
    RETURNING o.id
)
UPDATE visualizacoes v SET padrao = @padrao::boolean, atualizado_em = now()
FROM alvo
WHERE v.tenant_id = @tenant_id AND v.id = alvo.id AND (SELECT count(*) FROM tirada) >= 0
RETURNING v.*;

-- name: CriarVisualizacoesPadrao :execrows
-- Primeira leitura (spec 055-D, item 28): cada lista dada sem nenhuma visualização ganha a "Lista" (padrão) e o
-- "Quadro". Idempotente e sem corrida: a chave de idempotência sai do tipo e do id da lista, e o ON CONFLICT pula a
-- repetida. Lista de outro tenant é ignorada. Apagar todas as da lista faz as duas voltarem na próxima leitura.
INSERT INTO visualizacoes (tenant_id, tipo, nome, lista_id, config, padrao, chave_idempotencia)
SELECT l.tenant_id, p.tipo, p.nome, l.id, p.config, p.padrao,
       md5('clicknm.visualizacao|' || p.tipo || '|' || l.id::text)::uuid
FROM listas l
CROSS JOIN (VALUES ('lista', 'Lista', @config_lista::jsonb, true),
                   ('quadro', 'Quadro', @config_quadro::jsonb, false)) AS p (tipo, nome, config, padrao)
WHERE l.tenant_id = @tenant_id AND l.id = ANY(@lista_ids::uuid[])
  AND NOT EXISTS (SELECT 1 FROM visualizacoes v WHERE v.tenant_id = l.tenant_id AND v.lista_id = l.id)
ON CONFLICT DO NOTHING;

-- name: CriarVisualizacaoPadraoDoNo :execrows
-- Primeira leitura do espaço, da pasta ou do escritório (os dois nulos): o nó sem nenhuma visualização (fora as
-- "Minhas tarefas") ganha a Lista padrão, com o nome dado ("Lista" ou "Todas as tarefas"). Idempotente e sem corrida
-- como a CriarVisualizacoesPadrao: a chave sai do tipo do dono e do id dele, e o ON CONFLICT pula a repetida.
INSERT INTO visualizacoes (tenant_id, tipo, nome, espaco_id, pasta_id, config, padrao, chave_idempotencia)
SELECT @tenant_id::uuid, 'lista', @nome::text, sqlc.narg(espaco_id)::uuid, sqlc.narg(pasta_id)::uuid, @config::jsonb,
       true, md5('clicknm.visualizacao|lista|' || coalesce('espaco|' || sqlc.narg(espaco_id)::uuid::text,
                                                        'pasta|' || sqlc.narg(pasta_id)::uuid::text, 'escritorio'))::uuid
WHERE NOT EXISTS (SELECT 1 FROM visualizacoes v
                  WHERE v.tenant_id = @tenant_id::uuid AND NOT v.minhas AND v.lista_id IS NULL
                    AND v.espaco_id IS NOT DISTINCT FROM sqlc.narg(espaco_id)::uuid
                    AND v.pasta_id IS NOT DISTINCT FROM sqlc.narg(pasta_id)::uuid)
ON CONFLICT DO NOTHING;

-- name: CriarMinhasTarefas :exec
-- A "Minhas tarefas" do usuário (do escritório, privada), criada na primeira leitura; a config traz o filtro
-- responsavel = eu. Repetir não faz nada (uq_visualizacoes_minhas).
INSERT INTO visualizacoes (tenant_id, tipo, nome, config, privada, minhas, criada_por)
VALUES (@tenant_id, 'lista', 'Minhas tarefas', @config, true, true, @usuario_id)
ON CONFLICT DO NOTHING;

-- name: BuscarMinhasTarefas :one
SELECT * FROM visualizacoes WHERE tenant_id = @tenant_id AND criada_por = @usuario_id AND minhas;

-- Spec 055-I (painéis): o resumo de IA do painel é cache, um por painel; gerar de novo substitui. As duas filtram
-- tenant_id e só valem para painel que a pessoa vê (privada de outra pessoa não volta). O limite de 1 a cada 5 min
-- fica no banco, na GravarResumoPainel (upsert condicional, sem consulta-e-depois-grava); a LerResumoPainel só
-- adianta o 429 antes de chamar a IA e diz quando libera.

-- name: LerResumoPainel :one
-- Sem linha: o painel não tem resumo (204), não existe, é de outro tenant ou é privado de outra pessoa (o back sabe
-- qual pela BuscarVisualizacao). liberado_em: a partir de quando dá para gerar de novo.
-- so_sem_privado (painel do escritório lido por quem não é gestor nem admin): só o gerado sem os espaços privados, e
-- nenhum espaço que já existia mudou para privado depois dele.
SELECT r.texto, r.gerado_em, r.gerado_por, (r.gerado_em + interval '5 minutes')::timestamptz AS liberado_em
FROM paineis_resumos r
JOIN visualizacoes v ON v.tenant_id = r.tenant_id AND v.id = r.visualizacao_id
WHERE r.tenant_id = @tenant_id AND r.visualizacao_id = @visualizacao_id
  AND v.tipo = 'painel' AND (NOT v.privada OR v.criada_por = @usuario_id)
  AND (NOT @so_sem_privado::boolean
       OR (r.sem_privado AND NOT EXISTS (SELECT 1 FROM espacos e
                                         WHERE e.tenant_id = r.tenant_id AND e.privado
                                           AND e.criado_em <= r.gerado_em AND e.atualizado_em >= r.gerado_em)));

-- name: GravarResumoPainel :one
-- Grava ou substitui o resumo, só se o anterior tiver 5 min ou mais. Rodar depois da chamada à IA, fora de
-- transação. Sem linha: o painel não existe, não é painel, é de outro tenant ou privado de outra pessoa (404) ou o
-- resumo foi gerado há menos de 5 min, inclusive por um pedido simultâneo (429). O gerado sem os espaços privados não
-- espera o que a LerResumoPainel esconde da equipe. lido_em: quando os números foram lidos, para o espaço que virou
-- privado durante a chamada à IA contar como depois.
INSERT INTO paineis_resumos (tenant_id, visualizacao_id, texto, gerado_por, gerado_em, sem_privado)
SELECT v.tenant_id, v.id, @texto::text, @usuario_id::uuid, coalesce(sqlc.narg(lido_em)::timestamptz, now()), @sem_privado::boolean
FROM visualizacoes v
WHERE v.tenant_id = @tenant_id AND v.id = @visualizacao_id
  AND v.tipo = 'painel' AND (NOT v.privada OR v.criada_por = @usuario_id::uuid)
ON CONFLICT (tenant_id, visualizacao_id) DO UPDATE
    SET texto = excluded.texto, gerado_em = excluded.gerado_em, gerado_por = excluded.gerado_por,
        sem_privado = excluded.sem_privado
    WHERE paineis_resumos.gerado_em <= now() - interval '5 minutes'
       OR (excluded.sem_privado
           AND (NOT paineis_resumos.sem_privado
                OR EXISTS (SELECT 1 FROM espacos e
                           WHERE e.tenant_id = paineis_resumos.tenant_id AND e.privado
                             AND e.criado_em <= paineis_resumos.gerado_em AND e.atualizado_em >= paineis_resumos.gerado_em)))
RETURNING texto, gerado_em;

-- name: ApagarResumoPainel :exec
-- O painel privado foi aberto para a equipe: o resumo guardado podia citar tarefa de espaço privado.
DELETE FROM paineis_resumos WHERE tenant_id = @tenant_id AND visualizacao_id = @visualizacao_id;

-- Spec 055-I2 (discussão do painel): a conversa do card discussao, sem thread, reação nem anexo. Ler e comentar só em
-- painel que a pessoa vê (como o resumo: privada de outra pessoa não volta); editar e apagar só pelo autor (autor_id no
-- WHERE; sem linha = não é dele ou não existe, 404). As quatro devolvem as mesmas colunas.

-- name: ComentariosDoPainel :many
-- Até 50, do mais novo para o mais velho. antes_de: o id do mais antigo já visto; a página segue depois dele pela
-- ordem (criado_em, id), sem repetir. Cursor que não é deste painel (ou já apagado) devolve vazio.
SELECT c.id, c.visualizacao_id, c.autor_id, a.nome AS autor_nome, c.texto, c.mencionados, c.editado_em, c.criado_em
FROM visualizacoes_comentarios c
JOIN visualizacoes v ON v.tenant_id = c.tenant_id AND v.id = c.visualizacao_id
LEFT JOIN usuarios a ON a.tenant_id = c.tenant_id AND a.id = c.autor_id
WHERE c.tenant_id = @tenant_id AND c.visualizacao_id = @visualizacao_id
  AND v.tipo = 'painel' AND (NOT v.privada OR v.criada_por = @usuario_id)
  AND (sqlc.narg(antes_de)::uuid IS NULL
       OR (c.criado_em, c.id) < (SELECT x.criado_em, x.id FROM visualizacoes_comentarios x
                                 WHERE x.tenant_id = @tenant_id AND x.visualizacao_id = @visualizacao_id
                                   AND x.id = sqlc.narg(antes_de)::uuid))
ORDER BY c.criado_em DESC, c.id DESC
LIMIT 50;

-- name: CriarComentarioPainel :one
-- Sem linha: o painel não existe, não é painel, é de outro tenant ou privado de outra pessoa (404), ou a
-- Idempotency-Key já criou um neste painel (ComentarioPainelPorChave o devolve). Mencionado de outro tenant não é
-- barrado aqui: o back confere contra a equipe antes.
WITH novo AS (
    INSERT INTO visualizacoes_comentarios (tenant_id, visualizacao_id, autor_id, texto, mencionados, chave_idempotencia)
    SELECT v.tenant_id, v.id, @usuario_id::uuid, @texto::text, @mencionados::uuid[], sqlc.narg(chave_idempotencia)::uuid
    FROM visualizacoes v
    WHERE v.tenant_id = @tenant_id AND v.id = @visualizacao_id
      AND v.tipo = 'painel' AND (NOT v.privada OR v.criada_por = @usuario_id::uuid)
    ON CONFLICT (tenant_id, visualizacao_id, chave_idempotencia) DO NOTHING
    RETURNING *
)
SELECT n.id, n.visualizacao_id, n.autor_id, a.nome AS autor_nome, n.texto, n.mencionados, n.editado_em, n.criado_em
FROM novo n
LEFT JOIN usuarios a ON a.tenant_id = n.tenant_id AND a.id = n.autor_id;

-- name: ComentarioPainelPorChave :one
SELECT c.id, c.visualizacao_id, c.autor_id, a.nome AS autor_nome, c.texto, c.mencionados, c.editado_em, c.criado_em
FROM visualizacoes_comentarios c
LEFT JOIN usuarios a ON a.tenant_id = c.tenant_id AND a.id = c.autor_id
WHERE c.tenant_id = @tenant_id AND c.visualizacao_id = @visualizacao_id AND c.chave_idempotencia = @chave_idempotencia;

-- name: EditarComentarioPainel :one
-- Troca o texto e grava editado_em. Sem linha: não existe, é de outro tenant ou de outro autor (404).
WITH editado AS (
    UPDATE visualizacoes_comentarios c SET texto = @texto, editado_em = now()
    WHERE c.tenant_id = @tenant_id AND c.id = @id AND c.autor_id = @autor_id
    RETURNING *
)
SELECT e.id, e.visualizacao_id, e.autor_id, a.nome AS autor_nome, e.texto, e.mencionados, e.editado_em, e.criado_em
FROM editado e
LEFT JOIN usuarios a ON a.tenant_id = e.tenant_id AND a.id = e.autor_id;

-- name: ComentarioPainelDoAutor :one
-- O comentário do autor, antes do corpo do PATCH (404 de quem não é o autor) e para refazer o aviso de menção ao
-- apagar. Sem linha: não existe, é de outro tenant ou de outro autor (404).
SELECT visualizacao_id, mencionados FROM visualizacoes_comentarios
WHERE tenant_id = @tenant_id AND id = @id AND autor_id = @autor_id;

-- name: ApagarComentarioPainel :execrows
-- 0: não existe, é de outro tenant ou de outro autor (404).
DELETE FROM visualizacoes_comentarios WHERE tenant_id = @tenant_id AND id = @id AND autor_id = @autor_id;

-- Spec 055-D, consulta das tarefas (decisão 025): os campos pedidos nas colunas ou no cartão de uma página, numa
-- query cada (sem N+1).

-- name: CamposPorIds :many
-- Os campos pedidos fora da lixeira; id de outro tenant não volta.
SELECT id, tipo, config FROM campos WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) AND apagado_em IS NULL;

-- name: CamposEmVigorDasListas :many
-- Os pares (lista, campo) em vigor nas listas dadas, com a regra da CamposEmVigorDaLista (espaço, pasta, a própria
-- lista e os acrescentados; fora da lixeira, e o acrescentado sem dono apagado ou arquivado), só entre os campo_ids
-- pedidos.
WITH no AS (
    SELECT l.id AS lista_id, l.espaco_id, l.pasta_id
    FROM listas l
    WHERE l.tenant_id = @tenant_id AND l.id = ANY(@lista_ids::uuid[])
), em_vigor AS (
    SELECT no.lista_id, c.id AS campo_id FROM campos c JOIN no ON c.espaco_id = no.espaco_id
    WHERE c.tenant_id = @tenant_id AND c.id = ANY(@campo_ids::uuid[]) AND c.apagado_em IS NULL
    UNION
    SELECT no.lista_id, c.id FROM campos c JOIN no ON c.pasta_id = no.pasta_id
    WHERE c.tenant_id = @tenant_id AND c.id = ANY(@campo_ids::uuid[]) AND c.apagado_em IS NULL
    UNION
    SELECT no.lista_id, c.id FROM campos c JOIN no ON c.lista_id = no.lista_id
    WHERE c.tenant_id = @tenant_id AND c.id = ANY(@campo_ids::uuid[]) AND c.apagado_em IS NULL
    UNION
    SELECT cl.lista_id, cl.campo_id
    FROM campos_listas cl
    JOIN campos c ON c.tenant_id = cl.tenant_id AND c.id = cl.campo_id AND c.apagado_em IS NULL
    LEFT JOIN espacos de ON de.tenant_id = c.tenant_id AND de.id = c.espaco_id
    LEFT JOIN pastas dp ON dp.tenant_id = c.tenant_id AND dp.id = c.pasta_id
    LEFT JOIN listas dl ON dl.tenant_id = c.tenant_id AND dl.id = c.lista_id
    WHERE cl.tenant_id = @tenant_id AND cl.lista_id = ANY(@lista_ids::uuid[]) AND cl.campo_id = ANY(@campo_ids::uuid[])
      AND de.apagado_em IS NULL AND dp.apagado_em IS NULL AND dl.apagado_em IS NULL
      AND de.arquivado_em IS NULL AND dp.arquivado_em IS NULL AND dl.arquivado_em IS NULL
)
SELECT em_vigor.lista_id::uuid AS lista_id, em_vigor.campo_id::uuid AS campo_id FROM em_vigor;

-- name: ValoresDasTarefas :many
SELECT tarefa_id, campo_id, valor
FROM tarefas_campos_valores
WHERE tenant_id = @tenant_id AND tarefa_id = ANY(@tarefa_ids::uuid[]) AND campo_id = ANY(@campo_ids::uuid[]);

-- name: VotosDasTarefas :many
-- Por tarefa e campo de votação: quem votou, na ordem do voto.
SELECT tarefa_id, campo_id, array_agg(usuario_id ORDER BY criado_em, usuario_id)::uuid[] AS usuarios
FROM campos_votos
WHERE tenant_id = @tenant_id AND tarefa_id = ANY(@tarefa_ids::uuid[]) AND campo_id = ANY(@campo_ids::uuid[])
GROUP BY tarefa_id, campo_id;

-- Spec 055-K. Importar do ClickUp. Uma importação ativa por tenant (uq_importacoes_ativa) e o job trava a linha a cada
-- lote (TravarImportacao), então as Importar* abaixo nunca correm entre si no mesmo tenant.

-- name: CriarImportacao :one
-- Sem linha: a Idempotency-Key já criou uma (ImportacaoPorChave a devolve). Já há uma ativa: 23505 em
-- uq_importacoes_ativa (409).
INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, token_cifrado, criada_por, chave_idempotencia,
                         espaco_ids, indexar_no_caco)
VALUES (@tenant_id, @fonte, @workspace_id, @workspace_nome, @token_cifrado, sqlc.narg(criada_por), sqlc.narg(chave),
        coalesce(sqlc.narg(espaco_ids)::text[], '{}'), @indexar_no_caco)
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id;

-- name: ImportacaoPorChave :one
SELECT id FROM importacoes WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: ImportacaoAtiva :one
-- A ativa do tenant (na_fila ou rodando), para o 409 dizer qual é.
SELECT id FROM importacoes WHERE tenant_id = @tenant_id AND estado IN ('na_fila', 'rodando');

-- name: BuscarImportacao :one
-- Para a tela: o token nunca sai, só tem_token.
SELECT id, fonte, workspace_id, workspace_nome, (token_cifrado IS NOT NULL)::boolean AS tem_token, estado, motivo,
       progresso, relatorio, criada_por, iniciada_em, concluida_em, criada_em, atualizada_em, espaco_ids,
       sincronizada_ate, previa, (confirmada_em IS NOT NULL)::boolean AS confirmada, indexar_no_caco
FROM importacoes WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarImportacoes :many
-- As do tenant, mais nova primeiro; sem token nem relatório (o relatório vem na BuscarImportacao).
SELECT id, fonte, workspace_id, workspace_nome, (token_cifrado IS NOT NULL)::boolean AS tem_token, estado, motivo,
       progresso, iniciada_em, concluida_em, criada_em, espaco_ids, sincronizada_ate,
       (confirmada_em IS NOT NULL)::boolean AS confirmada, indexar_no_caco
FROM importacoes WHERE tenant_id = @tenant_id
ORDER BY criada_em DESC, id DESC
LIMIT 50;

-- name: TravarImportacao :one
-- O job abre cada lote por aqui: trava a linha até o commit, passa para rodando e devolve o token e o cursor. Sem
-- linha: a importação não está ativa (concluída, falhou ou de outro tenant) e o job para.
UPDATE importacoes SET estado = 'rodando', iniciada_em = coalesce(iniciada_em, now()), atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado IN ('na_fila', 'rodando')
RETURNING id, fonte, workspace_id, token_cifrado, cursor, progresso, relatorio, criada_por, espaco_ids, sincronizada_ate,
          (confirmada_em IS NOT NULL)::boolean AS confirmada, indexar_no_caco;

-- name: MudarEstadoImportacao :execrows
-- Update condicional: só sai de um dos estados em @de. motivo só com falhou (CHECK); concluida grava concluida_em e,
-- com @avancar_marco (sem falha que impeça, spec 102), o marco do incremental vai para o começo desta rodada.
UPDATE importacoes SET
    estado           = @estado,
    motivo           = sqlc.narg(motivo),
    concluida_em     = CASE WHEN @estado = 'concluida' THEN now() END,
    sincronizada_ate = CASE WHEN @estado = 'concluida' AND @avancar_marco::boolean THEN iniciada_em
                            ELSE sincronizada_ate END,
    atualizada_em    = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = ANY(@de::text[]);

-- name: RetomarImportacao :execrows
-- Retomar (concluida, aguardando ou falhou → na_fila), com token novo opcional: a concluida e a que aguarda começam uma
-- prévia do início (cursor, progresso, relatório, prévia e confirmação zerados); a que falhou segue do cursor, na mesma
-- rodada. @completa (não vale para a que falhou) apaga o marco: relê tudo. As listas a ler inteiras seguem no cursor
-- (spec 102). 0 = não está parada ou ficaria sem token. Outra ativa no tenant: 23505 em uq_importacoes_ativa (409).
UPDATE importacoes SET
    estado           = 'na_fila',
    motivo           = NULL,
    token_cifrado    = coalesce(sqlc.narg(token_cifrado), token_cifrado),
    indexar_no_caco  = coalesce(sqlc.narg(indexar_no_caco)::boolean, indexar_no_caco),
    cursor           = CASE WHEN estado = 'falhou' THEN cursor
                            ELSE jsonb_build_object('inteiras', coalesce(cursor->'inteiras', '[]')) END,
    progresso        = CASE WHEN estado = 'falhou' THEN progresso ELSE '{}' END,
    relatorio        = CASE WHEN estado = 'falhou' THEN relatorio END,
    previa           = CASE WHEN estado = 'falhou' THEN previa END,
    confirmada_em    = CASE WHEN estado = 'falhou' THEN confirmada_em END,
    iniciada_em      = CASE WHEN estado = 'falhou' THEN iniciada_em END,
    sincronizada_ate = CASE WHEN estado = 'falhou' OR NOT @completa::boolean THEN sincronizada_ate END,
    concluida_em     = NULL,
    atualizada_em    = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado IN ('concluida', 'falhou', 'aguardando')
  AND coalesce(sqlc.narg(token_cifrado), token_cifrado) IS NOT NULL;

-- name: GravarCursorImportacao :execrows
-- Na mesma transação dos dados do lote; 0 = a importação não está rodando.
UPDATE importacoes SET cursor = @cursor, progresso = @progresso, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'rodando';

-- name: GravarRelatorioImportacao :execrows
UPDATE importacoes SET relatorio = @relatorio, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ApagarTokenImportacao :execrows
UPDATE importacoes SET token_cifrado = NULL, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- name: BuscarConexaoClickUp :one
-- Spec 102, cenário 12. Para a tela: o token nunca sai, só os 4 últimos caracteres.
SELECT c.token_final, c.cadastrada_em, u.nome AS cadastrada_por
FROM clickup_conexoes c
LEFT JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.cadastrada_por
WHERE c.tenant_id = @tenant_id;

-- name: TokenDaConexaoClickUp :one
SELECT token_cifrado, cadastrada_em FROM clickup_conexoes WHERE tenant_id = @tenant_id;

-- name: TravarTokenDaConexaoClickUp :one
-- Para copiar o token para a importação: segura a remoção até o commit, que então vê a importação ativa (409).
SELECT token_cifrado FROM clickup_conexoes WHERE tenant_id = @tenant_id FOR SHARE;

-- name: GravarConexaoClickUp :exec
INSERT INTO clickup_conexoes (tenant_id, token_cifrado, token_final, cadastrada_por)
VALUES (@tenant_id, @token_cifrado, @token_final, @cadastrada_por)
ON CONFLICT (tenant_id) DO UPDATE
    SET token_cifrado = excluded.token_cifrado, token_final = excluded.token_final,
        cadastrada_por = excluded.cadastrada_por, cadastrada_em = now();

-- name: ApagarConexaoClickUp :execrows
DELETE FROM clickup_conexoes WHERE tenant_id = @tenant_id;

-- name: ApagarTokensImportacoes :execrows
UPDATE importacoes SET token_cifrado = NULL, atualizada_em = now()
WHERE tenant_id = @tenant_id AND token_cifrado IS NOT NULL;

-- name: MapaDosExternos :many
-- Os ids internos de uma lista de ids externos do mesmo tipo (um lote); o externo que não volta
-- ainda não foi importado.
SELECT id_externo, id_interno FROM importacoes_mapa
WHERE tenant_id = @tenant_id AND fonte = @fonte AND tipo = @tipo AND id_externo = ANY(@ids_externos::text[]);

-- name: ProximoDoMapa :one
-- Percorre os importados de um tipo pelo cursor do job: o primeiro id externo depois de @depois (vazio = do início),
-- só os gravados por esta importação (o mapa do escritório pode ter os de outro workspace).
SELECT id_externo, id_interno FROM importacoes_mapa
WHERE tenant_id = @tenant_id AND fonte = @fonte AND tipo = @tipo AND importacao_id = @importacao_id
  AND id_externo > @depois::text
ORDER BY id_externo
LIMIT 1;

-- name: TarefasDoMapaNosEspacos :many
-- Como a MapaDosExternos de tarefa, só com as que estão nos espaços do ClickUp escolhidos (spec 102): o mapa do
-- escritório tem as de outras importações.
SELECT m.id_externo, m.id_interno
FROM importacoes_mapa m
JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
JOIN importacoes_mapa e ON e.tenant_id = l.tenant_id AND e.fonte = m.fonte AND e.tipo = 'espaco'
    AND e.id_interno = l.espaco_id AND e.id_externo = ANY(@espaco_ids::text[])
WHERE m.tenant_id = @tenant_id AND m.fonte = @fonte AND m.tipo = 'tarefa' AND m.id_externo = ANY(@ids_externos::text[]);

-- name: TarefasPresasEmOutroEspaco :many
-- Das tarefas dadas, com o espaço de cada uma no ClickUp, as que o NM tem fora dele quando ele é fechado aqui ou ainda não
-- entrou: nada novo pode ir para elas (spec 102, cenário 26).
SELECT m.id_externo, t.descricao AS nome
FROM (SELECT unnest(@ids_externos::text[]) AS id, unnest(@espacos_externos::text[]) AS espaco) AS x
JOIN importacoes_mapa m ON m.tenant_id = @tenant_id AND m.fonte = @fonte AND m.tipo = 'tarefa' AND m.id_externo = x.id
JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN importacoes_mapa d ON d.tenant_id = m.tenant_id AND d.fonte = m.fonte AND d.tipo = 'espaco' AND d.id_externo = x.espaco
LEFT JOIN espacos e ON e.tenant_id = d.tenant_id AND e.id = d.id_interno
WHERE e.id IS NULL OR (e.privado AND l.espaco_id IS DISTINCT FROM e.id);

-- name: ConcluirPrevia :execrows
-- Fim da prévia (spec 102, cenário 11): para em aguardando, sem gravar tarefa nem mexer no marco.
UPDATE importacoes SET estado = 'aguardando', previa = @previa, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'rodando' AND confirmada_em IS NULL;

-- name: ConfirmarImportacao :execrows
-- Só a prévia pronta começa a gravar, do início e com as listas a ler inteiras; iniciada_em (o próximo marco) passa a ser
-- o começo da gravação. token_cifrado (o cadastrado) só entra se a importação está sem. 0 = não está aguardando ou
-- ficaria sem token. Outra ativa no tenant: 23505 (409).
UPDATE importacoes SET
    estado        = 'na_fila',
    confirmada_em = now(),
    token_cifrado = coalesce(token_cifrado, sqlc.narg(token_cifrado)),
    indexar_no_caco = coalesce(sqlc.narg(indexar_no_caco)::boolean, indexar_no_caco),
    cursor        = jsonb_build_object('inteiras', coalesce(cursor->'inteiras', '[]')),
    progresso     = '{}',
    relatorio     = NULL,
    iniciada_em   = NULL,
    atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'aguardando'
  AND coalesce(token_cifrado, sqlc.narg(token_cifrado)) IS NOT NULL;

-- name: LimparBloqueios :exec
-- No começo da prévia e da gravação: cada uma confere tudo de novo.
DELETE FROM importacoes_bloqueios WHERE tenant_id = @tenant_id AND importacao_id = @importacao_id;

-- name: RegistrarBloqueio :exec
-- tarefas soma: as subtarefas da tarefa bloqueada aparecem uma a uma, em páginas diferentes.
INSERT INTO importacoes_bloqueios (tenant_id, importacao_id, tipo, id_externo, motivo, espaco_externo, lista_externa, tarefas)
VALUES (@tenant_id, @importacao_id, @tipo, @id_externo, @motivo, @espaco_externo, sqlc.narg(lista_externa), @tarefas)
ON CONFLICT (tenant_id, importacao_id, tipo, id_externo) DO UPDATE
    SET motivo = excluded.motivo, tarefas = importacoes_bloqueios.tarefas + excluded.tarefas;

-- name: ListarBloqueios :many
-- O nome do espaço vem do NM ou, antes de ele entrar, do que a prévia guardou no cursor; o do espaço bloqueado não sai,
-- nem no item que está dentro dele (o Doc).
SELECT b.tipo, b.id_externo, b.motivo, b.tarefas, i.workspace_id, count(*) OVER () AS total, b.espaco_externo,
       (CASE WHEN EXISTS (SELECT 1 FROM importacoes_bloqueios x WHERE x.tenant_id = b.tenant_id AND x.importacao_id = b.importacao_id
                                                                   AND x.tipo = 'espaco' AND x.id_externo = b.espaco_externo) THEN ''
             ELSE coalesce(e.nome, i.cursor->'nomes'->>b.espaco_externo, '') END)::text AS espaco
FROM importacoes_bloqueios b
JOIN importacoes i ON i.tenant_id = b.tenant_id AND i.id = b.importacao_id
LEFT JOIN importacoes_mapa m ON m.tenant_id = b.tenant_id AND m.fonte = i.fonte AND m.tipo = 'espaco'
    AND m.id_externo = b.espaco_externo
LEFT JOIN espacos e ON e.tenant_id = m.tenant_id AND e.id = m.id_interno
WHERE b.tenant_id = @tenant_id AND b.importacao_id = @importacao_id
ORDER BY b.espaco_externo, b.lista_externa NULLS FIRST, b.tipo, b.id_externo
LIMIT 500;

-- name: CoberturaImportacao :many
-- Por tipo do mapa, só números (spec 102, cenário 19). trazidos: o que já veio em todas as rodadas. fora: na última, o
-- bloqueado, as tarefas que caíram junto dele e a falha de item do mapa, com o mesmo item nos dois contado uma vez, mais o que
-- o relatório conta à parte (Doc retido e campo de tipo sem par). A fórmula que virou texto e o item cujo motivo começa com
-- "entrou" entraram, e o histórico de status não é item. espaco_membro é gente do NM, não veio do ClickUp.
WITH fora AS (
    SELECT b.tipo, b.id_externo FROM importacoes_bloqueios b
    WHERE b.tenant_id = @tenant_id AND b.importacao_id = @importacao_id
    UNION
    SELECT f->>'tipo', f->>'idExterno'
    FROM importacoes i CROSS JOIN jsonb_array_elements(i.relatorio->'falhas') AS f
    WHERE i.tenant_id = @tenant_id AND i.id = @importacao_id
      AND f->>'tipo' IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                         'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo', 'meta_pasta', 'meta',
                         'meta_alvo', 'doc', 'pagina_doc')
      AND f->>'motivo' IS DISTINCT FROM @formula_texto::text AND f->>'motivo' NOT LIKE 'entrou %'
      AND f->>'nome' IS DISTINCT FROM @historico::text
), partes AS (
    SELECT m.tipo, 1 AS trazidos, 0 AS fora FROM importacoes_mapa m
    WHERE m.tenant_id = @tenant_id AND m.importacao_id = @importacao_id AND m.tipo <> 'espaco_membro'
    UNION ALL
    SELECT fora.tipo, 0, 1 FROM fora
    UNION ALL
    SELECT 'tarefa', 0, b.tarefas FROM importacoes_bloqueios b
    WHERE b.tenant_id = @tenant_id AND b.importacao_id = @importacao_id AND b.tarefas > 0
    UNION ALL
    SELECT v.tipo, 0, v.quantos
    FROM importacoes i CROSS JOIN LATERAL (VALUES ('doc', (i.relatorio->'vinculos'->>'docsRetidos')::integer),
        ('campo', jsonb_array_length(i.relatorio->'camposSemPar'))) AS v (tipo, quantos)
    WHERE i.tenant_id = @tenant_id AND i.id = @importacao_id AND v.quantos > 0
)
SELECT tipo::text AS tipo, sum(trazidos)::bigint AS trazidos, sum(fora)::bigint AS fora
FROM partes GROUP BY tipo ORDER BY tipo;

-- name: GestoresAtivos :many
-- Quem vê todo espaço do NM, membro ou não (podeVerPrivado).
SELECT id, nome FROM usuarios
WHERE tenant_id = @tenant_id AND ativo AND papel IN ('gestor', 'admin')
ORDER BY nome, id;

-- name: NomesImportados :many
-- O nome no NM dos espaços, pastas e listas já importados; o apagado no NM não volta, nem a pasta ou lista que está em
-- espaço que não é o @espaco_externo (a importação os recria).
SELECT m.id_externo, coalesce(e.nome, p.nome, l.nome)::text AS nome,
    (coalesce(e.arquivado_em, p.arquivado_em, l.arquivado_em) IS NOT NULL)::boolean AS arquivado
FROM importacoes_mapa m
LEFT JOIN espacos e ON m.tipo = 'espaco' AND e.tenant_id = m.tenant_id AND e.id = m.id_interno
LEFT JOIN pastas p ON m.tipo = 'pasta' AND p.tenant_id = m.tenant_id AND p.id = m.id_interno
LEFT JOIN listas l ON m.tipo = 'lista' AND l.tenant_id = m.tenant_id AND l.id = m.id_interno
WHERE m.tenant_id = @tenant_id AND m.fonte = @fonte AND m.tipo = @tipo AND m.id_externo = ANY(@ids_externos::text[])
  AND coalesce(e.nome, p.nome, l.nome) IS NOT NULL
  AND (m.tipo = 'espaco' OR coalesce(p.espaco_id, l.espaco_id) = (SELECT x.id_interno FROM importacoes_mapa x
      WHERE x.tenant_id = m.tenant_id AND x.fonte = m.fonte AND x.tipo = 'espaco' AND x.id_externo = @espaco_externo::text));

-- name: FecharEspacoImportado :many
-- O espaço já importado que ficou privado no ClickUp e está bloqueado: fecha no NM, sem atualizar mais nada (cenário 6).
UPDATE espacos SET privado = true, atualizado_em = now()
WHERE espacos.tenant_id = @tenant_id AND espacos.id = (SELECT m.id_interno FROM importacoes_mapa m
    WHERE m.tenant_id = @tenant_id AND m.fonte = @fonte AND m.tipo = 'espaco' AND m.id_externo = @id_externo)
RETURNING id;

-- name: GravarMapa :exec
-- Upsert em lote (ids_externos[i] → ids_internos[i]), para os tipos sem Importar* própria: status, opcao, anexo.
INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
SELECT @tenant_id::uuid, @fonte::text, @tipo::text, e, i, @importacao_id::uuid
FROM (SELECT unnest(@ids_externos::text[]) AS e, unnest(@ids_internos::uuid[]) AS i) AS m
ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
    SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now();

-- As Importar* abaixo são um upsert pelo mapa num comando só: o id externo já mapeado atualiza a linha; sem mapa (ou
-- com a linha apagada no NM) cria e grava o mapa. criado separa a nova da atualizada (contagens do relatório). A ordem
-- só entra na criação: a que a pessoa mudou no NM fica.

-- name: ImportarEspaco :one
-- Nasce sempre privado e a importação nunca o abre: atualizar só fecha o que é privado no ClickUp (spec 102). Arquivado
-- segue o ClickUp, como o nome (cenário 27); mudou_arquivo diz que estava ao contrário no NM (ou nem estava).
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'espaco' AND id_externo = @id_externo::text
), antes AS (
    SELECT arquivado_em IS NOT NULL AS arquivado FROM espacos
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa)
), atualizado AS (
    UPDATE espacos SET nome = @nome::text, cor = @cor::text, privado = espacos.privado OR @privado::boolean,
        arquivado_em = CASE WHEN @arquivado::boolean THEN coalesce(espacos.arquivado_em, now()) END,
        atualizado_em = now()
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa)
    RETURNING id
), novo AS (
    INSERT INTO espacos (tenant_id, nome, cor, privado, ordem, criado_por, arquivado_em)
    SELECT @tenant_id::uuid, @nome::text, @cor::text, true, @ordem::text, sqlc.narg(criado_por)::uuid,
        CASE WHEN @arquivado::boolean THEN now() END
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'espaco', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado,
    ((SELECT arquivado FROM antes) IS DISTINCT FROM @arquivado::boolean)::boolean AS mudou_arquivo FROM linha;

-- name: SincronizarMembrosImportados :exec
-- Os membros do espaço seguem o ClickUp sem mexer em quem foi posto à mão no NM (spec 102): o mapa espaco_membro
-- (<espaço do ClickUp>:<usuário do NM>) guarda quem o importador pôs, e só esses saem. Quem já era membro não entra no mapa.
WITH saiu AS (
    DELETE FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'espaco_membro'
      AND starts_with(id_externo, @id_externo::text || ':') AND id_interno <> ALL(@usuario_ids::uuid[])
    RETURNING id_interno
), fora AS (
    DELETE FROM espacos_membros
    WHERE tenant_id = @tenant_id::uuid AND espaco_id = @espaco_id::uuid
      AND usuario_id IN (SELECT id_interno FROM saiu)
), novo AS (
    INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id)
    SELECT @tenant_id::uuid, @espaco_id::uuid, u FROM unnest(@usuario_ids::uuid[]) AS u
    ON CONFLICT DO NOTHING
    RETURNING usuario_id
)
INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
SELECT @tenant_id::uuid, @fonte::text, 'espaco_membro', @id_externo::text || ':' || usuario_id, usuario_id,
       @importacao_id::uuid
FROM novo
ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
    SET importacao_id = excluded.importacao_id, atualizado_em = now();

-- name: ImportarPasta :one
-- Espaço de outro tenant falha na FK composta (23503). A que mudou de espaço nasce de novo no lugar certo, e a antiga fica
-- (mudou; spec 102, cenário 26). Arquivada segue o ClickUp, como no ImportarEspaco.
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'pasta' AND id_externo = @id_externo::text
), antes AS (
    SELECT arquivado_em IS NOT NULL AS arquivado FROM pastas
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa) AND espaco_id = @espaco_id::uuid
), atualizado AS (
    UPDATE pastas SET nome = @nome::text, cor = @cor::text, status_proprios = @status_proprios::boolean,
        arquivado_em = CASE WHEN @arquivada::boolean THEN coalesce(pastas.arquivado_em, now()) END,
        atualizado_em = now()
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa) AND espaco_id = @espaco_id::uuid
    RETURNING id
), novo AS (
    INSERT INTO pastas (tenant_id, espaco_id, nome, cor, status_proprios, ordem, arquivado_em)
    SELECT @tenant_id::uuid, @espaco_id::uuid, @nome::text, @cor::text, @status_proprios::boolean, @ordem::text,
        CASE WHEN @arquivada::boolean THEN now() END
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'pasta', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado, (criado AND EXISTS (SELECT 1 FROM pastas x WHERE x.tenant_id = @tenant_id::uuid
    AND x.id = (SELECT id_interno FROM mapa)))::boolean AS mudou,
    ((SELECT arquivado FROM antes) IS DISTINCT FROM @arquivada::boolean)::boolean AS mudou_arquivo FROM linha;

-- name: ImportarLista :one
-- Pasta de outro espaço ou tenant falha na FK composta (23503). Não move a lista de pasta ao atualizar; a que
-- mudou de espaço é como a pasta, e arquivada também.
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'lista' AND id_externo = @id_externo::text
), antes AS (
    SELECT arquivado_em IS NOT NULL AS arquivado FROM listas
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa) AND espaco_id = @espaco_id::uuid
), atualizado AS (
    UPDATE listas SET nome = @nome::text, cor = @cor::text, status_proprios = @status_proprios::boolean,
        arquivado_em = CASE WHEN @arquivada::boolean THEN coalesce(listas.arquivado_em, now()) END,
        atualizado_em = now()
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa) AND espaco_id = @espaco_id::uuid
    RETURNING id
), novo AS (
    INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, cor, status_proprios, ordem, arquivado_em)
    SELECT @tenant_id::uuid, @espaco_id::uuid, sqlc.narg(pasta_id)::uuid, @nome::text, @cor::text,
        @status_proprios::boolean, @ordem::text, CASE WHEN @arquivada::boolean THEN now() END
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'lista', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado, (criado AND EXISTS (SELECT 1 FROM listas x WHERE x.tenant_id = @tenant_id::uuid
    AND x.id = (SELECT id_interno FROM mapa)))::boolean AS mudou,
    ((SELECT arquivado FROM antes) IS DISTINCT FROM @arquivada::boolean)::boolean AS mudou_arquivo FROM linha;

-- name: ImportarCampo :one
-- O tipo e o dono não mudam ao atualizar. Nome repetido no dono: 23505 em uq_campos_nome (vai para o relatório).
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'campo' AND id_externo = @id_externo::text
), atualizado AS (
    UPDATE campos SET nome = @nome::text, config = @config::jsonb, descricao = sqlc.narg(descricao)::text,
        atualizado_em = now()
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa)
    RETURNING id
), novo AS (
    INSERT INTO campos (tenant_id, nome, tipo, config, descricao, espaco_id, pasta_id, lista_id, ordem, criado_por)
    SELECT @tenant_id::uuid, @nome::text, @tipo::text, @config::jsonb, sqlc.narg(descricao)::text,
        sqlc.narg(espaco_id)::uuid, sqlc.narg(pasta_id)::uuid,
           sqlc.narg(lista_id)::uuid, @ordem::text, sqlc.narg(criado_por)::uuid
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'campo', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- name: ImportarCampoParaEscritorio :execrows
-- O campo do ClickUp visto numa lista de outro espaço passa a ser do escritório (dono nulo) e nunca volta a um
-- espaço; o que já é do escritório ou de outro nível fica como está.
UPDATE campos SET espaco_id = NULL, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND espaco_id IS NOT NULL AND espaco_id <> @espaco_id::uuid;

-- name: LimparAcrescimosHerdadosDaImportacao :execrows
-- No fim da fase campos: tira o acréscimo (campos_listas) do campo importado que ficou no espaço da lista, porque a
-- lista já o herda do espaço.
DELETE FROM campos_listas cl
USING campos c, listas l, importacoes_mapa m
WHERE cl.tenant_id = @tenant_id
  AND c.tenant_id = cl.tenant_id AND c.id = cl.campo_id
  AND l.tenant_id = cl.tenant_id AND l.id = cl.lista_id AND c.espaco_id = l.espaco_id
  AND m.tenant_id = cl.tenant_id AND m.fonte = @fonte::text AND m.tipo = 'campo' AND m.id_interno = c.id;

-- name: ImportarTag :one
-- A tag casa pelo nome no espaço (a que já existe é adotada). Sem linha: o espaço já tem @limite::int tags (relatório).
WITH existente AS (
    SELECT id FROM tags_tarefa WHERE tenant_id = @tenant_id::uuid AND espaco_id = @espaco_id::uuid
        AND lower(nome) = lower(@nome::text)
), atualizado AS (
    UPDATE tags_tarefa SET cor = @cor::text WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id FROM existente)
    RETURNING id
), novo AS (
    INSERT INTO tags_tarefa (tenant_id, espaco_id, nome, cor)
    SELECT @tenant_id::uuid, @espaco_id::uuid, @nome::text, @cor::text
    WHERE NOT EXISTS (SELECT 1 FROM existente)
      AND (SELECT count(*) FROM tags_tarefa WHERE tenant_id = @tenant_id::uuid
          AND espaco_id = @espaco_id::uuid) < @limite::int
    ON CONFLICT DO NOTHING
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'tag', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- name: ImportarTipoTarefa :one
-- O custom item casa pelo nome no tenant (o que já existe é adotado). Sem linha: já há @limite::int tipos (relatório).
WITH existente AS (
    SELECT id FROM tipos_tarefa WHERE tenant_id = @tenant_id::uuid AND lower(nome) = lower(@nome::text)
), atualizado AS (
    UPDATE tipos_tarefa SET icone = sqlc.narg(icone)::text WHERE tenant_id = @tenant_id::uuid
        AND id = (SELECT id FROM existente)
    RETURNING id
), novo AS (
    INSERT INTO tipos_tarefa (tenant_id, nome, icone)
    SELECT @tenant_id::uuid, @nome::text, sqlc.narg(icone)::text
    WHERE NOT EXISTS (SELECT 1 FROM existente)
      AND (SELECT count(*) FROM tipos_tarefa WHERE tenant_id = @tenant_id::uuid) < @limite::int
    ON CONFLICT DO NOTHING
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'tipo_tarefa', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- name: ImportarTarefa :one
-- A tarefa importada tem origem importacao e chave_origem = id do ClickUp: o UNIQUE (tenant_id, origem, chave_origem)
-- da 0075 faz o upsert, e o mapa é gravado junto (as ligações e os comentários buscam por ele). @status é o valor da
-- 045 do grupo do status_id; concluída sem data no ClickUp mantém o concluida_em que já tinha. A ordem só entra na criação. criada_em é a
-- do ClickUp; sem ela, agora na criação e a que já tinha ao atualizar (spec 102).
WITH tarefa AS (
    INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo, criada_por, lista_id, status_id, status,
                         concluida_em, prioridade, responsavel_id, inicio, prazo, prazo_com_hora, estimativa_min,
                         pontos, tipo_id, tarefa_pai_id, descricao_rica, ordem, criada_em, arquivada_em)
    VALUES (@tenant_id::uuid, @descricao::text, 'importacao', @id_externo::text, @motivo::text,
            sqlc.narg(criada_por)::uuid, @lista_id::uuid, @status_id::uuid, @status::text,
            CASE WHEN @status::text = 'concluida' THEN coalesce(sqlc.narg(concluida_em)::timestamptz, now()) END,
            @prioridade::text, sqlc.narg(responsavel_id)::uuid, sqlc.narg(inicio)::timestamptz,
            sqlc.narg(prazo)::timestamptz, coalesce(sqlc.narg(prazo_com_hora)::boolean, true),
            sqlc.narg(estimativa_min)::int, sqlc.narg(pontos)::int, sqlc.narg(tipo_id)::uuid,
            sqlc.narg(tarefa_pai_id)::uuid, sqlc.narg(descricao_rica)::jsonb, @ordem::text,
            coalesce(sqlc.narg(criada_em)::timestamptz, now()), CASE WHEN @arquivada::boolean THEN now() END)
    ON CONFLICT (tenant_id, origem, chave_origem) DO UPDATE SET
        descricao      = excluded.descricao,
        arquivada_em   = CASE WHEN @arquivada::boolean THEN coalesce(tarefas.arquivada_em, now()) END,
        lista_id       = excluded.lista_id,
        status_id      = excluded.status_id,
        status         = excluded.status,
        concluida_em   = CASE WHEN excluded.status = 'concluida'
                              THEN coalesce(sqlc.narg(concluida_em)::timestamptz, tarefas.concluida_em, now()) END,
        concluida_por  = CASE WHEN excluded.status = 'concluida' THEN tarefas.concluida_por END,
        prioridade     = excluded.prioridade,
        responsavel_id = excluded.responsavel_id,
        inicio         = excluded.inicio,
        prazo          = excluded.prazo,
        prazo_com_hora = excluded.prazo_com_hora,
        estimativa_min = excluded.estimativa_min,
        pontos         = excluded.pontos,
        tipo           = CASE WHEN excluded.tipo_id IS NOT NULL THEN 'tarefa' ELSE tarefas.tipo END,
        tipo_id        = excluded.tipo_id,
        tarefa_pai_id  = excluded.tarefa_pai_id,
        descricao_rica = excluded.descricao_rica,
        criada_em      = coalesce(sqlc.narg(criada_em)::timestamptz, tarefas.criada_em),
        atualizada_em  = now()
    RETURNING id, (xmax = 0) AS criado
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'tarefa', @id_externo::text, id, @importacao_id::uuid FROM tarefa
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM tarefa;

-- name: ImportarChecklist :one
-- Tarefa de outro tenant falha na FK composta (23503).
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'checklist'
        AND id_externo = @id_externo::text
), atualizado AS (
    UPDATE checklists SET nome = @nome::text WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa)
    RETURNING id
), novo AS (
    INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem)
    SELECT @tenant_id::uuid, @tarefa_id::uuid, @nome::text, @ordem::text
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'checklist', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- name: ImportarItemChecklist :one
-- feito = true mantém o feito_em que já tinha; false limpa. Pai de outro checklist falha na FK (23503).
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'item_checklist'
        AND id_externo = @id_externo::text
), atualizado AS (
    UPDATE checklist_itens SET
        texto = @texto::text, responsavel_id = sqlc.narg(responsavel_id)::uuid,
        feito_em = CASE WHEN @feito::boolean THEN coalesce(feito_em, now()) END,
        feito_por = CASE WHEN @feito::boolean THEN feito_por END
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa)
    RETURNING id
), novo AS (
    INSERT INTO checklist_itens (tenant_id, checklist_id, pai_id, texto, responsavel_id, feito_em, ordem)
    SELECT @tenant_id::uuid, @checklist_id::uuid, sqlc.narg(pai_id)::uuid, @texto::text,
        sqlc.narg(responsavel_id)::uuid,
           CASE WHEN @feito::boolean THEN now() END, @ordem::text
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'item_checklist', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- Conflito da importação (spec 102, cenário 10). A tarefa apagada no NM segue no mapa: viva = existe e a lista dela não
-- está na lixeira.

-- name: TarefasDoMapaVivas :many
-- Como a MapaDosExternos de tarefa, dizendo quais ainda estão no NM.
SELECT m.id_externo, m.id_interno, (t.id IS NOT NULL AND l.apagado_em IS NULL)::boolean AS viva
FROM importacoes_mapa m
LEFT JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
WHERE m.tenant_id = @tenant_id AND m.fonte = @fonte AND m.tipo = 'tarefa' AND m.id_externo = ANY(@ids_externos::text[]);

-- name: LadosDasTarefas :many
-- A base gravada (nula = importada antes da 0245) e o que está no NM agora, campo a campo com os nomes do contrato; o Go
-- resume cada valor. Datas em epoch, para não depender do fuso da conexão. editados = os campos que alguém mudou no NM
-- depois da importação, só para a que não tem base. Valor de campo só dos importados.
SELECT m.id_externo, m.id_interno, m.atualizado_em AS importada_em, b.origem, b.nm,
    (t.id IS NOT NULL AND l.apagado_em IS NULL)::boolean AS viva,
    EXISTS (SELECT 1 FROM importacoes_conflitos c WHERE c.tenant_id = m.tenant_id AND c.fonte = m.fonte
        AND c.id_externo = m.id_externo AND c.resolvido_em IS NULL)::boolean AS em_conflito,
    ARRAY(SELECT DISTINCT h.campo FROM tarefas_historico h WHERE b.id_externo IS NULL AND h.tenant_id = m.tenant_id
        AND h.tarefa_id = m.id_interno AND h.em > m.atualizado_em AND h.fonte <> 'sistema')::text[] AS editados,
    jsonb_build_object(
        'titulo', t.descricao, 'descricao', t.descricao_rica, 'status', t.status_id, 'prioridade', t.prioridade,
        'responsaveis', (SELECT jsonb_agg(r.usuario_id ORDER BY r.usuario_id <> t.responsavel_id, r.usuario_id)
            FROM tarefas_responsaveis r WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id),
        'observadores', (SELECT jsonb_agg(o.usuario_id ORDER BY o.usuario_id)
            FROM tarefas_observadores o WHERE o.tenant_id = t.tenant_id AND o.tarefa_id = t.id),
        'prazo', CASE WHEN t.prazo IS NOT NULL
            THEN jsonb_build_array(extract(epoch FROM t.prazo), t.prazo_com_hora) END,
        'inicio', extract(epoch FROM t.inicio), 'estimativa', t.estimativa_min, 'pontos', t.pontos,
        'tipo', jsonb_build_array(t.tipo, t.tipo_id), 'lista', t.lista_id, 'pai', t.tarefa_pai_id,
        'tags', (SELECT jsonb_agg(g.tag_id ORDER BY g.tag_id)
            FROM tarefas_tags g WHERE g.tenant_id = t.tenant_id AND g.tarefa_id = t.id),
        'checklists', (SELECT jsonb_agg(jsonb_build_array(k.id, k.nome,
                (SELECT jsonb_agg(jsonb_build_array(i.id, i.texto, i.feito_em IS NOT NULL, i.responsavel_id, i.pai_id)
                    ORDER BY i.id)
                 FROM checklist_itens i WHERE i.tenant_id = k.tenant_id AND i.checklist_id = k.id)) ORDER BY k.id)
            FROM checklists k WHERE k.tenant_id = t.tenant_id AND k.tarefa_id = t.id),
        'camposPersonalizados', (SELECT jsonb_agg(jsonb_build_array(v.campo_id, v.valor) ORDER BY v.campo_id)
            FROM tarefas_campos_valores v WHERE v.tenant_id = t.tenant_id AND v.tarefa_id = t.id
                AND EXISTS (SELECT 1 FROM importacoes_mapa mc WHERE mc.tenant_id = v.tenant_id AND mc.fonte = m.fonte
                    AND mc.tipo = 'campo' AND mc.id_interno = v.campo_id)),
        'concluidaEm', extract(epoch FROM t.concluida_em),
        'arquivada', CASE WHEN t.arquivada_em IS NOT NULL THEN true END)::jsonb AS atual
FROM importacoes_mapa m
LEFT JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN importacoes_bases b ON b.tenant_id = m.tenant_id AND b.fonte = m.fonte AND b.id_externo = m.id_externo
WHERE m.tenant_id = @tenant_id AND m.fonte = @fonte AND m.tipo = 'tarefa' AND m.id_externo = ANY(@ids_externos::text[]);

-- name: MarcarTarefasLidas :exec
-- As tarefas lidas por esta importação são dela (a fase do tempo procura por importacao_id), mesmo as que não mudaram;
-- atualizado_em segue o da última gravação.
UPDATE importacoes_mapa SET importacao_id = @importacao_id
WHERE tenant_id = @tenant_id AND fonte = @fonte AND tipo = 'tarefa' AND id_externo = ANY(@ids_externos::text[])
  AND importacao_id IS DISTINCT FROM @importacao_id;

-- name: GravarBaseImportacao :exec
INSERT INTO importacoes_bases (tenant_id, fonte, id_externo, origem, nm)
VALUES (@tenant_id, @fonte, @id_externo, @origem, @nm)
ON CONFLICT (tenant_id, fonte, id_externo) DO UPDATE
    SET origem = excluded.origem, nm = excluded.nm, atualizada_em = now();

-- name: AbrirConflitoImportacao :exec
-- Um aberto por tarefa: o que já está aberto ganha os valores de agora e mantém desde quando.
INSERT INTO importacoes_conflitos (tenant_id, importacao_id, fonte, id_externo, tarefa_id, campos, origem)
VALUES (@tenant_id, @importacao_id, @fonte, @id_externo, @tarefa_id, @campos, @origem)
ON CONFLICT (tenant_id, fonte, id_externo) WHERE resolvido_em IS NULL DO UPDATE
    SET importacao_id = excluded.importacao_id, tarefa_id = excluded.tarefa_id, campos = excluded.campos,
        origem = excluded.origem;

-- name: FecharConflitoImportacao :exec
-- Fecha sem pessoa: um dos lados voltou ao que era.
UPDATE importacoes_conflitos SET resolvido_em = now()
WHERE tenant_id = @tenant_id AND fonte = @fonte AND id_externo = @id_externo AND resolvido_em IS NULL;

-- name: BuscarConflitoImportacao :one
SELECT id_externo, tarefa_id, resolvido_em FROM importacoes_conflitos WHERE tenant_id = @tenant_id AND id = @id;

-- name: ResolverConflitoImportacao :exec
-- Fecha e grava os dois lados como a nova base; as ligações já feitas (_ligadas) ficam. Já resolvido não faz nada.
WITH c AS (
    UPDATE importacoes_conflitos x SET resolvido_em = now(), resolvido_por = sqlc.narg(resolvido_por)::uuid
    WHERE x.tenant_id = @tenant_id AND x.id = @id AND x.resolvido_em IS NULL
    RETURNING x.tenant_id, x.fonte, x.id_externo, x.origem
)
INSERT INTO importacoes_bases AS b (tenant_id, fonte, id_externo, origem, nm)
SELECT c.tenant_id, c.fonte, c.id_externo, c.origem - '_titulo', @nm::jsonb FROM c
ON CONFLICT (tenant_id, fonte, id_externo) DO UPDATE
    SET origem = (b.origem - '_pendente') || excluded.origem, nm = excluded.nm, atualizada_em = now();

-- name: ListarConflitosImportacao :many
-- O título é o do NM; apagada, o do ClickUp guardado no conflito.
SELECT c.id, c.id_externo, c.tarefa_id, c.campos, c.detectado_em, count(*) OVER () AS total,
    (t.id IS NULL OR l.apagado_em IS NOT NULL)::boolean AS apagada,
    coalesce(CASE WHEN l.apagado_em IS NULL THEN t.descricao END, c.origem->>'_titulo', '')::text AS titulo
FROM importacoes_conflitos c
LEFT JOIN tarefas t ON t.tenant_id = c.tenant_id AND t.id = c.tarefa_id
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
WHERE c.tenant_id = @tenant_id AND c.resolvido_em IS NULL
ORDER BY c.detectado_em DESC, c.id DESC
LIMIT @limite;

-- name: TextosDaTarefaNoNM :one
-- O lado do NM do conflito, com nomes no lugar dos ids.
SELECT t.descricao, t.descricao_rica, t.prioridade, t.prazo, t.prazo_com_hora, t.inicio, t.estimativa_min, t.pontos,
    t.concluida_em, (t.arquivada_em IS NOT NULL)::boolean AS arquivada, coalesce(s.nome, '')::text AS status,
    coalesce(tt.nome, '')::text AS tipo,
    coalesce(l.nome, '')::text AS lista, coalesce(p.descricao, '')::text AS pai,
    ARRAY(SELECT u.nome FROM tarefas_responsaveis r JOIN usuarios u ON u.tenant_id = r.tenant_id AND u.id = r.usuario_id
        WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id ORDER BY u.nome)::text[] AS responsaveis,
    ARRAY(SELECT u.nome FROM tarefas_observadores o JOIN usuarios u ON u.tenant_id = o.tenant_id AND u.id = o.usuario_id
        WHERE o.tenant_id = t.tenant_id AND o.tarefa_id = t.id ORDER BY u.nome)::text[] AS observadores,
    ARRAY(SELECT g.nome FROM tarefas_tags x JOIN tags_tarefa g ON g.tenant_id = x.tenant_id AND g.id = x.tag_id
        WHERE x.tenant_id = t.tenant_id AND x.tarefa_id = t.id ORDER BY lower(g.nome))::text[] AS tags
FROM tarefas t
LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
LEFT JOIN tipos_tarefa tt ON tt.tenant_id = t.tenant_id AND tt.id = t.tipo_id
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN tarefas p ON p.tenant_id = t.tenant_id AND p.id = t.tarefa_pai_id
WHERE t.tenant_id = @tenant_id AND t.id = @id;

-- name: NomesNoNM :many
-- O nome de cada id citado no conflito: pessoa, tarefa, lista, tipo ou anexo do escritório.
SELECT u.id, u.nome FROM usuarios u WHERE u.tenant_id = @tenant_id AND u.id = ANY(@ids::uuid[])
UNION ALL SELECT t.id, t.descricao FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.id = ANY(@ids::uuid[])
UNION ALL SELECT l.id, l.nome FROM listas l WHERE l.tenant_id = @tenant_id AND l.id = ANY(@ids::uuid[])
UNION ALL SELECT p.id, p.nome FROM tipos_tarefa p WHERE p.tenant_id = @tenant_id AND p.id = ANY(@ids::uuid[])
UNION ALL SELECT a.id, a.nome FROM tarefas_anexos a WHERE a.tenant_id = @tenant_id AND a.id = ANY(@ids::uuid[]);

-- name: ImportarComentario :one
-- criado_em vem do ClickUp (a atividade fica na ordem de lá). Autor sem par: autor_id nulo e o texto já leva
-- "(do ClickUp: Nome)". Pai de outra tarefa falha na FK (23503). O editado no NM não é regravado e o apagado não volta
-- (sem linha) (spec 102, cenário 10).
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'comentario'
        AND id_externo = @id_externo::text
), atualizado AS (
    UPDATE tarefas_comentarios SET texto = CASE WHEN editado_em IS NULL THEN @texto::text ELSE texto END
    WHERE tenant_id = @tenant_id::uuid
        AND id = (SELECT id_interno FROM mapa)
    RETURNING id
), novo AS (
    INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, pai_id, autor_id, texto, criado_em)
    SELECT @tenant_id::uuid, @tarefa_id::uuid, sqlc.narg(pai_id)::uuid, sqlc.narg(autor_id)::uuid, @texto::text,
        @criado_em::timestamptz
    WHERE NOT EXISTS (SELECT 1 FROM mapa)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'comentario', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- name: EquipeAtivaComNome :many
-- A equipe ativa do tenant do formulário, por nome (spec 055-F2): as pessoas da pergunta Pessoas na página pública e a
-- conferência do envio. Sem sessão: o tenant vem do token.
SELECT id, nome FROM usuarios WHERE tenant_id = @tenant_id AND ativo ORDER BY nome, id LIMIT 500;

-- name: EquipeComEmail :many
-- A equipe ativa do tenant, para casar as pessoas do ClickUp pelo e-mail (o CHECK da 0030 já guarda em minúsculas).
SELECT id, email FROM usuarios WHERE tenant_id = @tenant_id AND ativo;

-- name: AlvoDaTarefa :one
-- A tarefa como a automação a lê na hora do disparo (spec 055-E1), sem sessão: o lugar, o status e as listas. A tarefa
-- da 045 sem status do ClickNM tem o grupo pelo status antigo; os responsáveis juntam o principal à lista.
SELECT t.id, t.lista_id, l.pasta_id, l.espaco_id, t.tarefa_pai_id, t.status_id,
       COALESCE(s.grupo, CASE t.status WHEN 'pendente' THEN 'nao_iniciado' WHEN 'em_andamento' THEN 'ativo' ELSE 'fechado' END)::text AS grupo,
       t.prioridade, t.descricao, t.tipo, t.tipo_id, t.prazo, t.arquivada_em,
       ARRAY(
           SELECT r.usuario_id FROM tarefas_responsaveis r WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id
           UNION
           SELECT t.responsavel_id WHERE t.responsavel_id IS NOT NULL
       )::uuid[] AS responsaveis,
       ARRAY(SELECT g.tag_id FROM tarefas_tags g WHERE g.tenant_id = t.tenant_id AND g.tarefa_id = t.id)::uuid[] AS tags
FROM tarefas t
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
WHERE t.tenant_id = @tenant_id AND t.id = @id;

-- name: NoDoTenantExiste :one
-- O nó do escopo da regra de automação existe neste escritório (spec 055-E1); tipo desconhecido é falso.
SELECT CASE @no_tipo::text
    WHEN 'espaco' THEN EXISTS (SELECT 1 FROM espacos e WHERE e.tenant_id = @tenant_id AND e.id = @no_id)
    WHEN 'pasta' THEN EXISTS (SELECT 1 FROM pastas p WHERE p.tenant_id = @tenant_id AND p.id = @no_id)
    WHEN 'lista' THEN EXISTS (SELECT 1 FROM listas l WHERE l.tenant_id = @tenant_id AND l.id = @no_id)
    ELSE false
END::boolean AS existe;

-- name: CadastroDoTenantExiste :one
-- O status, a lista ou a tag que a ação de automação aponta existe neste escritório (spec 055-E2); tipo desconhecido é falso.
SELECT CASE @tipo::text
    WHEN 'status' THEN EXISTS (SELECT 1 FROM status_tarefa s WHERE s.tenant_id = @tenant_id AND s.id = @id)
    WHEN 'lista' THEN EXISTS (SELECT 1 FROM listas l WHERE l.tenant_id = @tenant_id AND l.id = @id)
    WHEN 'tag' THEN EXISTS (SELECT 1 FROM tags_tarefa g WHERE g.tenant_id = @tenant_id AND g.id = @id)
    ELSE false
END::boolean AS existe;

-- name: ForaDaEquipe :many
-- Os ids dados que não são de pessoa ativa do tenant (a ação de automação não põe quem saiu da equipe, spec 055-E2).
SELECT u.id::uuid AS usuario_id
FROM unnest(@ids::uuid[]) AS u (id)
WHERE NOT EXISTS (SELECT 1 FROM usuarios p WHERE p.tenant_id = @tenant_id AND p.id = u.id AND p.ativo);

-- Spec 055-G: controle de tempo (0139). Cronômetro ativo = fim e duracao_seg nulos.

-- name: CronometroAtivo :one
-- O cronômetro ativo da pessoa, com o nome da tarefa (a faixa do topo do app). Sem linha: nenhum (204).
SELECT l.*, t.descricao AS tarefa_descricao
FROM tempo_lancamentos l
JOIN tarefas t ON t.tenant_id = l.tenant_id AND t.id = l.tarefa_id
WHERE l.tenant_id = @tenant_id AND l.usuario_id = @usuario_id AND l.fim IS NULL;

-- name: PararCronometro :one
-- Para o ativo da pessoa: fim = agora e a duração em segundos, presa entre 60 e 86400 (o CHECK da 0139). Sem linha:
-- não havia ativo. Na mesma transação do IniciarCronometro, para o anterior antes de criar o novo.
UPDATE tempo_lancamentos SET
    fim           = now(),
    duracao_seg   = least(86400, greatest(60, round(extract(epoch FROM now() - inicio))))::int,
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND usuario_id = @usuario_id AND fim IS NULL
RETURNING *;

-- name: IniciarCronometro :one
-- Chamar depois do PararCronometro, na mesma transação. Outro ativo da pessoa (corrida): 23505 em
-- uq_tempo_lancamentos_ativo. Tarefa ou pessoa de outro tenant falha na FK composta (23503).
INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, faturavel, criado_por)
VALUES (@tenant_id, @tarefa_id, @usuario_id, now(), @faturavel, sqlc.narg(criado_por))
RETURNING *;

-- name: LancarTempo :one
-- Lançamento manual, já com fim e duração (o Go interpreta o texto). Sem linha: a Idempotency-Key já lançou nesta
-- tarefa (TempoPorChave o devolve).
INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg, faturavel, notas, tags,
                               criado_por, chave_idempotencia)
VALUES (@tenant_id, @tarefa_id, @usuario_id, @inicio, @fim::timestamptz, @duracao_seg::int, @faturavel,
        sqlc.narg(notas), @tags::text[], sqlc.narg(criado_por), sqlc.narg(chave_idempotencia))
ON CONFLICT (tenant_id, tarefa_id, chave_idempotencia) DO NOTHING
RETURNING *;

-- name: TempoPorChave :one
SELECT * FROM tempo_lancamentos
WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND chave_idempotencia = @chave_idempotencia;

-- name: BuscarTempo :one
-- Para conferir o dono (editar e apagar) e o acesso à tarefa.
SELECT * FROM tempo_lancamentos WHERE tenant_id = @tenant_id AND id = @id;

-- name: EditarTempo :one
-- Nulo mantém. O cronômetro ativo não se edita (sem linha). inicio, fim e duracao_seg vêm juntos do Go.
UPDATE tempo_lancamentos SET
    inicio        = coalesce(sqlc.narg(inicio), inicio),
    fim           = coalesce(sqlc.narg(fim), fim),
    duracao_seg   = coalesce(sqlc.narg(duracao_seg), duracao_seg),
    faturavel     = coalesce(sqlc.narg(faturavel), faturavel),
    notas         = coalesce(sqlc.narg(notas), notas),
    tags          = coalesce(sqlc.narg(tags)::text[], tags),
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND fim IS NOT NULL
RETURNING *;

-- name: ApagarTempo :one
-- O cronômetro ativo não se apaga, só se para (sem linha).
DELETE FROM tempo_lancamentos
WHERE tenant_id = @tenant_id AND id = @id AND fim IS NOT NULL
RETURNING id, tarefa_id, usuario_id;

-- name: ListarTempoDaTarefa :many
-- Os lançamentos da tarefa (o ativo incluído), mais novo primeiro.
SELECT l.*, u.nome AS usuario_nome
FROM tempo_lancamentos l
JOIN usuarios u ON u.tenant_id = l.tenant_id AND u.id = l.usuario_id
WHERE l.tenant_id = @tenant_id AND l.tarefa_id = @tarefa_id
ORDER BY l.inicio DESC, l.id DESC;

-- name: TotaisDeTempo :one
-- Lançado da tarefa e com as subtarefas (recursivo, até os 7 níveis da B), mais a estimativa geral (estimativa_min).
-- O ativo não conta. estimativa_com_subtarefas_min = 0: nenhuma da árvore tem estimativa. Sem linha: não existe.
WITH RECURSIVE arvore AS (
    SELECT t.id, t.estimativa_min, 1 AS nivel FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.id = @tarefa_id
    UNION ALL
    SELECT f.id, f.estimativa_min, a.nivel + 1
    FROM tarefas f JOIN arvore a ON f.tenant_id = @tenant_id AND f.tarefa_pai_id = a.id
    WHERE a.nivel < 8
), lancado AS (
    SELECT l.tarefa_id, sum(l.duracao_seg) AS seg
    FROM tempo_lancamentos l
    WHERE l.tenant_id = @tenant_id AND l.tarefa_id IN (SELECT id FROM arvore) AND l.duracao_seg IS NOT NULL
    GROUP BY l.tarefa_id
)
SELECT
    coalesce((SELECT seg FROM lancado WHERE tarefa_id = @tarefa_id), 0)::bigint AS lancado_seg,
    coalesce((SELECT sum(seg) FROM lancado), 0)::bigint AS lancado_com_subtarefas_seg,
    t.estimativa_min,
    coalesce((SELECT sum(estimativa_min) FROM arvore), 0)::bigint AS estimativa_com_subtarefas_min
FROM tarefas t
WHERE t.tenant_id = @tenant_id AND t.id = @tarefa_id;

-- name: TempoPorPessoa :many
-- Por pessoa na tarefa (sem subtarefas): o lançado (sem o ativo) e a estimativa dela; estimativa_min 0 = sem.
SELECT p.usuario_id,
       coalesce((SELECT sum(l.duracao_seg) FROM tempo_lancamentos l
                 WHERE l.tenant_id = @tenant_id AND l.tarefa_id = @tarefa_id AND l.usuario_id = p.usuario_id), 0)::bigint
           AS lancado_seg,
       coalesce((SELECT e.minutos FROM tarefas_estimativas e
                 WHERE e.tenant_id = @tenant_id AND e.tarefa_id = @tarefa_id AND e.usuario_id = p.usuario_id), 0)::int
           AS estimativa_min
FROM (SELECT usuario_id FROM tempo_lancamentos
      WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND duracao_seg IS NOT NULL
      UNION
      SELECT usuario_id FROM tarefas_estimativas WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id) AS p
ORDER BY p.usuario_id;

-- name: TrocarEstimativas :execrows
-- A lista passa a ser exatamente a dada (usuario_ids[i] → minutos[i], sem repetir pessoa). Só grava quem é
-- responsável da tarefa: linhas afetadas < len(itens) = algum não é (o Go devolve 422 e desfaz a transação).
WITH fora AS (
    DELETE FROM tarefas_estimativas
    WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id AND usuario_id <> ALL(@usuario_ids::uuid[])
)
INSERT INTO tarefas_estimativas (tenant_id, tarefa_id, usuario_id, minutos)
SELECT @tenant_id, @tarefa_id, i.u, i.m
FROM (SELECT unnest(@usuario_ids::uuid[]) AS u, unnest(@minutos::int[]) AS m) AS i
WHERE EXISTS (SELECT 1 FROM tarefas_responsaveis r
              WHERE r.tenant_id = @tenant_id AND r.tarefa_id = @tarefa_id AND r.usuario_id = i.u)
ON CONFLICT (tenant_id, tarefa_id, usuario_id) DO UPDATE SET minutos = excluded.minutos;

-- name: ListarEstimativas :many
SELECT usuario_id, minutos FROM tarefas_estimativas
WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id
ORDER BY usuario_id;

-- name: FolhaDaSemana :many
-- Folha de @usuario_id na semana (segunda a domingo, no fuso de São Paulo) que contém @semana: segundos por tarefa e
-- por dia (o dia do início do lançamento), mais os faturáveis. O ativo não conta. Só as tarefas que @leitor_id vê: a
-- regra do espaço privado da ListarTarefas (ve_privado = admin ou gestor, decidido no Go).
WITH semana AS (
    SELECT (date_trunc('week', @semana::date)::timestamp AT TIME ZONE 'America/Sao_Paulo') AS de,
           ((date_trunc('week', @semana::date) + interval '7 days')::timestamp AT TIME ZONE 'America/Sao_Paulo') AS ate
)
SELECT t.id AS tarefa_id, t.descricao AS tarefa_descricao,
       (l.inicio AT TIME ZONE 'America/Sao_Paulo')::date AS dia,
       sum(l.duracao_seg)::bigint AS segundos,
       coalesce(sum(l.duracao_seg) FILTER (WHERE l.faturavel), 0)::bigint AS faturavel_seg
FROM tempo_lancamentos l
CROSS JOIN semana s
JOIN tarefas t ON t.tenant_id = l.tenant_id AND t.id = l.tarefa_id
WHERE l.tenant_id = @tenant_id AND l.usuario_id = @usuario_id
  AND l.inicio >= s.de AND l.inicio < s.ate AND l.duracao_seg IS NOT NULL
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas li
                      JOIN espacos e ON e.tenant_id = li.tenant_id AND e.id = li.espaco_id
                      WHERE li.tenant_id = t.tenant_id AND li.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @leitor_id::uuid)))
GROUP BY t.id, t.descricao, dia
ORDER BY t.descricao, t.id, dia;

-- name: ImportarTempo :one
-- Upsert pelo mapa (tipo tempo), como as Importar* da 055-K; só lançamento parado (fim e duração vêm do ClickUp).
-- Tarefa ou pessoa de outro tenant falha na FK composta (23503); duração fora de 60 a 86400 falha no CHECK (23514).
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'tempo' AND id_externo = @id_externo::text
), atualizado AS (
    UPDATE tempo_lancamentos SET inicio = @inicio::timestamptz, fim = @fim::timestamptz,
        duracao_seg = @duracao_seg::int, faturavel = @faturavel::boolean, notas = sqlc.narg(notas)::text,
        tags = @tags::text[], atualizado_em = now()
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa) AND fim IS NOT NULL
    RETURNING id
), novo AS (
    INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg, faturavel, notas, tags,
                                   origem)
    SELECT @tenant_id::uuid, @tarefa_id::uuid, @usuario_id::uuid, @inicio::timestamptz, @fim::timestamptz,
        @duracao_seg::int, @faturavel::boolean, sqlc.narg(notas)::text, @tags::text[], 'importacao'
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'tempo', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- Spec 055-F (ClickNM, formulários). Lista ou pessoa de outro tenant falha na FK composta (23503); token repetido,
-- 23505 em uq_formularios_token (o Go gera outro). O apagado (apagado_em) não volta em nenhuma.

-- name: CriarFormulario :one
-- Nasce despublicado (publicado_em nulo). Sem linha: a Idempotency-Key já criou um (FormularioPorChave o devolve).
INSERT INTO formularios (tenant_id, lista_id, nome, descricao, perguntas, config, token, criado_por, chave_idempotencia)
VALUES (@tenant_id, @lista_id, @nome, @descricao, @perguntas, @config, @token, sqlc.narg(criado_por), sqlc.narg(chave))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING *;

-- name: FormularioPorChave :one
SELECT * FROM formularios WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave AND apagado_em IS NULL;

-- name: BuscarFormulario :one
-- Com o nome de quem criou (vazio se a pessoa foi apagada).
SELECT f.*, coalesce(u.nome, '')::text AS criado_por_nome
FROM formularios f
LEFT JOIN usuarios u ON u.tenant_id = f.tenant_id AND u.id = f.criado_por
WHERE f.tenant_id = @tenant_id AND f.id = @id AND f.apagado_em IS NULL;

-- name: ListarFormularios :many
-- Os da lista, mais antigo primeiro, até 200, com o nome de quem criou.
SELECT f.*, coalesce(u.nome, '')::text AS criado_por_nome
FROM formularios f
LEFT JOIN usuarios u ON u.tenant_id = f.tenant_id AND u.id = f.criado_por
WHERE f.tenant_id = @tenant_id AND f.lista_id = @lista_id AND f.apagado_em IS NULL
ORDER BY f.criado_em, f.id
LIMIT 200;

-- name: EditarFormulario :one
-- Campo nulo = não muda. A lista e o token não mudam aqui. Sem linha: não existe ou foi apagado.
UPDATE formularios SET
    nome          = coalesce(sqlc.narg(nome), nome),
    descricao     = coalesce(sqlc.narg(descricao), descricao),
    perguntas     = coalesce(sqlc.narg(perguntas), perguntas),
    -- a config nova não traz a imagem da capa (spec 055-F2): a gravada fica, sem ler e decidir no Go
    config        = CASE
        WHEN sqlc.narg(config)::jsonb IS NULL THEN config
        WHEN config #> '{capa,imagemId}' IS NULL THEN sqlc.narg(config)::jsonb
        ELSE jsonb_set(sqlc.narg(config)::jsonb, '{capa}',
            coalesce(sqlc.narg(config)::jsonb -> 'capa', '{}'::jsonb) || jsonb_build_object('imagemId', config #> '{capa,imagemId}'))
    END,
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL
RETURNING *;

-- name: GravarImagemCapaFormulario :one
-- Spec 055-F2: põe o imagemId em config.capa e devolve o anterior (a mídia velha sai na mesma transação). Sem linha: não
-- existe ou foi apagado.
WITH antes AS (
    SELECT a.id AS formulario_id, (a.config #>> '{capa,imagemId}')::text AS velha FROM formularios a
    WHERE a.tenant_id = @tenant_id AND a.id = @id AND a.apagado_em IS NULL
    FOR UPDATE
)
UPDATE formularios f SET
    config        = jsonb_set(f.config, '{capa}', coalesce(f.config -> 'capa', '{}'::jsonb) || jsonb_build_object('imagemId', @imagem_id::text)),
    atualizado_em = now()
FROM antes
WHERE f.tenant_id = @tenant_id AND f.id = antes.formulario_id
RETURNING antes.velha::uuid AS velha;

-- name: TirarImagemCapaFormulario :one
-- Spec 055-F2: tira o imagemId de config.capa e devolve o que havia (nulo = já estava sem imagem).
WITH antes AS (
    SELECT a.id AS formulario_id, (a.config #>> '{capa,imagemId}')::text AS velha FROM formularios a
    WHERE a.tenant_id = @tenant_id AND a.id = @id AND a.apagado_em IS NULL
    FOR UPDATE
)
UPDATE formularios f SET config = f.config #- '{capa,imagemId}', atualizado_em = now()
FROM antes
WHERE f.tenant_id = @tenant_id AND f.id = antes.formulario_id
RETURNING antes.velha::uuid AS velha;

-- name: ApagarFormulario :execrows
-- 0 = não existe ou já foi apagado. O token do apagado para de abrir na hora (FormularioPublicadoPorToken).
UPDATE formularios SET apagado_em = now(), atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL;

-- name: PublicarFormulario :one
-- Já publicado mantém o publicado_em (repetir não muda nada). Sem linha: não existe ou foi apagado.
UPDATE formularios SET publicado_em = coalesce(publicado_em, now()), atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL
RETURNING *;

-- name: DespublicarFormulario :one
UPDATE formularios SET publicado_em = NULL, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL
RETURNING *;

-- name: TrocarTokenFormulario :one
-- O token antigo para na hora (não fica guardado). Token repetido: 23505 (o Go gera outro).
UPDATE formularios SET token = @token, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL
RETURNING *;

-- name: FormularioPublicadoPorToken :one
-- Exceção ao filtro de tenant: a rota pública só tem o token, e o tenant sai daqui para as queries seguintes. Só o
-- publicado e não apagado, de uma lista (e pasta/espaço) que também não está na lixeira (055-A2); os outros são
-- iguais a token inexistente (404). Não devolve o token nem quem criou.
SELECT f.tenant_id, f.id, f.lista_id, f.nome, f.descricao, f.perguntas, f.config
FROM formularios f
JOIN listas l ON l.tenant_id = f.tenant_id AND l.id = f.lista_id
LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
WHERE f.token = @token AND f.publicado_em IS NOT NULL AND f.apagado_em IS NULL
  AND l.apagado_em IS NULL AND p.apagado_em IS NULL AND e.apagado_em IS NULL;

-- name: CriarEnvioFormulario :one
-- Na transação da tarefa criada pelo envio. Formulário ou tarefa de outro tenant: 23503.
INSERT INTO formularios_envios (tenant_id, formulario_id, tarefa_id, ip_hash)
VALUES (@tenant_id, @formulario_id, @tarefa_id, @ip_hash)
RETURNING id;

-- name: ExpurgarEnviosFormulario :exec
-- No próprio envio, antes de contar: os envios do formulário com mais de 24 h saem (o ip_hash só serve à janela do
-- limite, de 10 min). Usa o idx_formularios_envios_ip pelo prefixo (tenant_id, formulario_id).
DELETE FROM formularios_envios
WHERE tenant_id = @tenant_id AND formulario_id = @formulario_id AND criado_em < @antes;

-- name: ContarEnviosRecentes :one
-- Envios do mesmo ip_hash no formulário desde @desde (o limite de 10 em 10 min). Conta e depois grava: dois envios
-- simultâneos podem passar do limite por um; aceitável para um limite de abuso.
SELECT count(*) FROM formularios_envios
WHERE tenant_id = @tenant_id AND formulario_id = @formulario_id AND ip_hash = @ip_hash AND criado_em > @desde;

-- Spec 055-J: sprints. Uma sprint é uma lista da pasta de sprints (a que tem sprints_config). A medida da previsão e
-- do concluído é a da config: estimativa (estimativa_min, em minutos) ou pontos; arquivada não conta.

-- name: CriarSprintsConfig :one
-- Ativar Sprints: sem linha, o espaço já tem a config (ativação repetida ou concorrente); o Go desfaz a pasta que criou
-- e lê a que ficou (SprintsConfigDoEspaco). Pasta de outro espaço ou tenant: 23503.
INSERT INTO sprints_config (tenant_id, pasta_id, espaco_id, duracao_semanas, dia_inicio, modelo_nome, medida,
                            pular_nao_uteis, ao_fechar, painel_por_sprint)
VALUES (@tenant_id, @pasta_id, @espaco_id, @duracao_semanas, @dia_inicio, @modelo_nome, @medida, @pular_nao_uteis,
        @ao_fechar, @painel_por_sprint)
ON CONFLICT (tenant_id, espaco_id) DO NOTHING
RETURNING *;

-- name: SprintsConfigDoEspaco :one
SELECT * FROM sprints_config WHERE tenant_id = @tenant_id AND espaco_id = @espaco_id;

-- name: SprintsConfigDaPasta :one
-- Sem linha: a pasta não é de sprints (ou é de outro tenant).
SELECT * FROM sprints_config WHERE tenant_id = @tenant_id AND pasta_id = @pasta_id;

-- name: EditarSprintsConfig :one
-- PATCH da config e o "lembrar" do mover-abertas (ao_fechar); nulo mantém. Sem linha: não é pasta de sprints.
UPDATE sprints_config c SET
    duracao_semanas   = coalesce(sqlc.narg(duracao_semanas), c.duracao_semanas),
    dia_inicio        = coalesce(sqlc.narg(dia_inicio), c.dia_inicio),
    modelo_nome       = coalesce(sqlc.narg(modelo_nome), c.modelo_nome),
    medida            = coalesce(sqlc.narg(medida), c.medida),
    pular_nao_uteis   = coalesce(sqlc.narg(pular_nao_uteis), c.pular_nao_uteis),
    ao_fechar         = coalesce(sqlc.narg(ao_fechar), c.ao_fechar),
    painel_por_sprint = coalesce(sqlc.narg(painel_por_sprint), c.painel_por_sprint),
    atualizado_em     = now()
WHERE c.tenant_id = @tenant_id AND c.pasta_id = @pasta_id
RETURNING c.*;

-- name: UltimaSprintDaPasta :one
-- A de maior número: o Go tira dela o número e o início da próxima. Sem linha: a pasta ainda não tem sprint.
SELECT id, sprint_numero::int AS numero, sprint_inicio::date AS inicio, sprint_fim::date AS fim,
       sprint_estado::text AS estado
FROM listas
WHERE tenant_id = @tenant_id AND pasta_id = @pasta_id AND sprint_numero IS NOT NULL
ORDER BY sprint_numero DESC
LIMIT 1;

-- name: CriarSprint :one
-- Lista de sprint com as datas calculadas no Go. Sem linha: o número já existe na pasta (job repetido ou "próxima"
-- concorrente; o Go lê de novo e não duplica). Uma segunda 'atual' na pasta: 23505 (uq_listas_sprint_atual).
INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, ordem, sprint_numero, sprint_inicio, sprint_fim, sprint_estado)
VALUES (@tenant_id, @espaco_id, @pasta_id, @nome, @ordem, @numero::int, @inicio::date, @fim::date, @estado::text)
ON CONFLICT (tenant_id, pasta_id, sprint_numero) WHERE sprint_numero IS NOT NULL DO NOTHING
RETURNING id;

-- name: SprintDaChave :one
-- A sprint que o "Criar próxima" já gravou com esta Idempotency-Key. Sem linha: a chave é nova.
SELECT id FROM listas
WHERE tenant_id = @tenant_id AND pasta_id = @pasta_id AND sprint_chave = @sprint_chave;

-- name: GravarChaveDaSprint :exec
-- Não troca a chave de outra (o número repetido devolve a sprint já criada). Mesma chave em outra sprint: 23505.
UPDATE listas SET sprint_chave = @sprint_chave
WHERE tenant_id = @tenant_id AND id = @id AND sprint_numero IS NOT NULL AND sprint_chave IS NULL;

-- name: ListarSprintsDaPasta :many
-- As sprints da pasta (mais nova primeiro) com o total e o concluído na medida da config.
SELECT l.id, l.nome, l.sprint_numero::int AS numero, l.sprint_inicio::date AS inicio, l.sprint_fim::date AS fim,
       l.sprint_estado::text AS estado, l.previsao_travada, l.previsao_travada_em,
       coalesce(sum(CASE c.medida WHEN 'pontos' THEN t.pontos ELSE t.estimativa_min END), 0)::bigint AS total,
       coalesce(sum(CASE c.medida WHEN 'pontos' THEN t.pontos ELSE t.estimativa_min END)
                FILTER (WHERE t.status = 'concluida'), 0)::bigint AS concluido
FROM listas l
JOIN sprints_config c ON c.tenant_id = l.tenant_id AND c.pasta_id = l.pasta_id
LEFT JOIN tarefas t ON t.tenant_id = l.tenant_id AND t.lista_id = l.id AND t.arquivada_em IS NULL
WHERE l.tenant_id = @tenant_id AND l.pasta_id = @pasta_id AND l.sprint_numero IS NOT NULL
GROUP BY l.id, l.nome, l.sprint_numero, l.sprint_inicio, l.sprint_fim, l.sprint_estado, l.previsao_travada,
         l.previsao_travada_em
ORDER BY l.sprint_numero DESC;

-- name: VelocidadeDaPasta :one
-- Média do concluído (na medida da config) nas 3 últimas fechadas; 0 sem nenhuma fechada.
WITH ultimas AS (
    SELECT l.id FROM listas l
    WHERE l.tenant_id = @tenant_id AND l.pasta_id = @pasta_id AND l.sprint_estado = 'fechada'
    ORDER BY l.sprint_numero DESC
    LIMIT 3
), concluido AS (
    SELECT u.id,
           coalesce(sum(CASE c.medida WHEN 'pontos' THEN t.pontos ELSE t.estimativa_min END), 0) AS valor
    FROM ultimas u
    JOIN sprints_config c ON c.tenant_id = @tenant_id AND c.pasta_id = @pasta_id
    LEFT JOIN tarefas t ON t.tenant_id = @tenant_id AND t.lista_id = u.id AND t.status = 'concluida'
                       AND t.arquivada_em IS NULL
    GROUP BY u.id
)
SELECT coalesce(avg(valor), 0)::float8 AS velocidade FROM concluido;

-- name: TravarPrevisaoSprint :one
-- "Travar previsão": grava a soma da medida do momento (trava de novo por cima). Sem linha: não é sprint, está
-- fechada ou é de outro tenant.
UPDATE listas l SET
    previsao_travada    = (SELECT coalesce(sum(CASE c.medida WHEN 'pontos' THEN t.pontos ELSE t.estimativa_min END), 0)
                           FROM tarefas t
                           WHERE t.tenant_id = l.tenant_id AND t.lista_id = l.id AND t.arquivada_em IS NULL),
    previsao_travada_em = now(),
    atualizado_em       = now()
FROM sprints_config c
WHERE l.tenant_id = @tenant_id AND l.id = @lista_id AND l.sprint_estado IN ('futura', 'atual')
  AND c.tenant_id = l.tenant_id AND c.pasta_id = l.pasta_id
RETURNING l.id, l.pasta_id, l.previsao_travada, l.previsao_travada_em;

-- name: SprintsVencidas :many
-- Exceção ao filtro de tenant: o job diário varre todos os tenants atrás das 'atual' com o fim antes de @hoje (a data
-- de São Paulo, dada pelo Go). Devolve só ids, para as queries seguintes, que filtram o tenant. Usa o
-- uq_listas_sprint_atual (parcial, só as atuais).
SELECT tenant_id, id, pasta_id FROM listas
WHERE sprint_estado = 'atual' AND sprint_fim < @hoje::date
ORDER BY tenant_id, pasta_id;

-- name: FecharSprintAtual :one
-- Passo 1 do fechamento (na transação do job; decisão 003, update condicional): só fecha se ainda é a atual e venceu.
-- A linha fica travada até o fim da transação; o job concorrente espera e recebe sem linha (já fechada): para ali.
UPDATE listas SET sprint_estado = 'fechada', atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @lista_id AND sprint_estado = 'atual' AND sprint_fim < @hoje::date
RETURNING id, pasta_id, espaco_id, sprint_numero::int AS numero, sprint_fim::date AS fim;

-- name: PromoverProximaSprint :one
-- Passo 2, na mesma transação, depois de FecharSprintAtual: a futura de menor número vira atual e, sem trava, a
-- previsão trava sozinha com a soma da medida. Sem linha: a pasta não tem futura (o Go cria com CriarSprint e chama
-- de novo). Ainda há atual na pasta: 23505 (uq_listas_sprint_atual).
UPDATE listas l SET
    sprint_estado       = 'atual',
    previsao_travada    = coalesce(l.previsao_travada,
                          (SELECT coalesce(sum(CASE c.medida WHEN 'pontos' THEN t.pontos ELSE t.estimativa_min END), 0)
                           FROM tarefas t
                           WHERE t.tenant_id = l.tenant_id AND t.lista_id = l.id AND t.arquivada_em IS NULL)),
    previsao_travada_em = coalesce(l.previsao_travada_em, now()),
    atualizado_em       = now()
FROM sprints_config c
WHERE l.tenant_id = @tenant_id
  AND l.id = (SELECT f.id FROM listas f
              WHERE f.tenant_id = @tenant_id AND f.pasta_id = @pasta_id AND f.sprint_estado = 'futura'
              ORDER BY f.sprint_numero
              LIMIT 1
              FOR UPDATE)
  AND l.sprint_estado = 'futura'
  AND c.tenant_id = l.tenant_id AND c.pasta_id = l.pasta_id
RETURNING l.id, l.nome, l.sprint_numero::int AS numero, l.sprint_inicio::date AS inicio, l.sprint_fim::date AS fim;

-- name: SprintAtualDaPasta :one
-- Sem linha: a pasta não tem sprint atual (a ação mandar_para_sprint_atual fica 'pulada' com sem_sprint_atual).
SELECT id, espaco_id, nome, sprint_numero::int AS numero, sprint_inicio::date AS inicio, sprint_fim::date AS fim,
       previsao_travada, previsao_travada_em
FROM listas
WHERE tenant_id = @tenant_id AND pasta_id = @pasta_id AND sprint_estado = 'atual';

-- name: TarefasAbertasDaSprint :many
-- As abertas (não concluídas, não arquivadas) da sprint: o mover-abertas e o número do aviso sprint_fechou.
SELECT id, status_id, ordem
FROM tarefas
WHERE tenant_id = @tenant_id AND lista_id = @lista_id AND status <> 'concluida' AND arquivada_em IS NULL
ORDER BY ordem ASC NULLS LAST, id;

-- name: TravarSprintsConfig :one
-- Na transação do job, antes de fechar: trava a config da pasta (o job concorrente e o PATCH esperam) e devolve o que
-- decide o fechamento. Sem linha: a pasta não é de sprints.
SELECT ao_fechar, painel_por_sprint, medida FROM sprints_config
WHERE tenant_id = @tenant_id AND pasta_id = @pasta_id
FOR UPDATE;

-- name: SprintDaLista :one
-- Sem linha: a lista não é de sprint (ou é de outro tenant).
SELECT id, pasta_id::uuid AS pasta_id, espaco_id, sprint_numero::int AS numero, sprint_estado::text AS estado,
       sprint_inicio::date AS inicio, sprint_fim::date AS fim, previsao_travada, previsao_travada_em
FROM listas
WHERE tenant_id = @tenant_id AND id = @lista_id AND sprint_numero IS NOT NULL;

-- name: ContarAbertasDaSprint :one
-- O número do aviso sprint_fechou: as abertas (não concluídas, não arquivadas) da sprint.
SELECT count(*) FROM tarefas
WHERE tenant_id = @tenant_id AND lista_id = @lista_id AND status <> 'concluida' AND arquivada_em IS NULL;

-- Spec 055-H (ClickNM, metas; 0144). Meta privada: só os donos, quem criou e quem vê todas (admin, decidido no Go em
-- @ve_metas_privadas); fora disso volta como se não existisse (404). do_usuario = dono ou quem criou, para o Go decidir
-- quem edita (com o gestor e o admin). Pessoa, pasta, lista ou tarefa de outro tenant falha na FK composta (23503).

-- name: CriarMetaPasta :one
-- Sem linha: a Idempotency-Key já criou uma (MetaPastaPorChave).
INSERT INTO metas_pastas (tenant_id, nome, ordem, chave_idempotencia)
VALUES (@tenant_id, @nome, @ordem, sqlc.narg(chave))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING *;

-- name: MetaPastaPorChave :one
SELECT * FROM metas_pastas WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: ProximaOrdemMetaPasta :one
-- A ordem para criar no fim (0 sem nenhuma).
SELECT coalesce(max(ordem) + 1, 0)::int AS ordem FROM metas_pastas WHERE tenant_id = @tenant_id;

-- name: ListarMetasPastas :many
SELECT * FROM metas_pastas WHERE tenant_id = @tenant_id ORDER BY ordem, criado_em, id LIMIT @limite;

-- name: BuscarMetaPasta :one
SELECT * FROM metas_pastas WHERE tenant_id = @tenant_id AND id = @id;

-- name: EditarMetaPasta :one
UPDATE metas_pastas SET nome = coalesce(sqlc.narg(nome), nome), ordem = coalesce(sqlc.narg(ordem), ordem)
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: ApagarMetaPasta :execrows
-- As metas da pasta ficam sem pasta (ON DELETE SET NULL).
DELETE FROM metas_pastas WHERE tenant_id = @tenant_id AND id = @id;

-- name: CriarMeta :one
-- O número sai do metas_contador (upsert com trava na linha do tenant, decisão 003), no mesmo comando da meta: a que
-- falha desfaz o incremento. A chave repetida não gasta número; sem linha = a Idempotency-Key já criou uma
-- (MetaPorChave). Duas com a mesma chave ao mesmo tempo podem pular um número (uma só entra).
WITH numero AS (
    INSERT INTO metas_contador (tenant_id, ultimo)
    SELECT @tenant_id::uuid, 1
    WHERE sqlc.narg(chave)::uuid IS NULL
       OR NOT EXISTS (SELECT 1 FROM metas m
                      WHERE m.tenant_id = @tenant_id::uuid AND m.chave_idempotencia = sqlc.narg(chave))
    ON CONFLICT (tenant_id) DO UPDATE SET ultimo = metas_contador.ultimo + 1
    RETURNING ultimo
)
INSERT INTO metas (tenant_id, numero, pasta_id, nome, descricao, cor, prazo, privada, criado_por, chave_idempotencia)
SELECT @tenant_id::uuid, n.ultimo, sqlc.narg(pasta_id)::uuid, @nome::text, @descricao::text,
    sqlc.narg(cor)::text, sqlc.narg(prazo)::date, @privada::boolean, sqlc.narg(criado_por)::uuid,
    sqlc.narg(chave)::uuid
FROM numero n
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING *;

-- name: MetaPorChave :one
-- criado_por para o Go não devolver a meta criada por outra pessoa com a mesma chave.
SELECT id, criado_por FROM metas WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: BuscarMeta :one
SELECT sqlc.embed(m),
       (m.criado_por = @usuario_id::uuid
        OR EXISTS (SELECT 1 FROM metas_donos d
                   WHERE d.tenant_id = m.tenant_id AND d.meta_id = m.id AND d.usuario_id = @usuario_id::uuid))::boolean
           AS do_usuario
FROM metas m
WHERE m.tenant_id = @tenant_id AND m.id = @id
  AND (NOT m.privada OR @ve_metas_privadas::boolean OR m.criado_por = @usuario_id::uuid
       OR EXISTS (SELECT 1 FROM metas_donos d
                  WHERE d.tenant_id = m.tenant_id AND d.meta_id = m.id AND d.usuario_id = @usuario_id::uuid));

-- name: ListarMetas :many
-- Filtro por pasta (nula = todas; sem_pasta = só as sem pasta) e por arquivada (nulo = todas; true só as arquivadas;
-- false só as ativas). Os alvos vêm da AlvosDasMetas e os donos da DonosDasMetas, com os ids desta página.
SELECT sqlc.embed(m),
       (m.criado_por = @usuario_id::uuid
        OR EXISTS (SELECT 1 FROM metas_donos d
                   WHERE d.tenant_id = m.tenant_id AND d.meta_id = m.id AND d.usuario_id = @usuario_id::uuid))::boolean
           AS do_usuario
FROM metas m
WHERE m.tenant_id = @tenant_id
  AND (sqlc.narg(pasta_id)::uuid IS NULL OR m.pasta_id = sqlc.narg(pasta_id))
  AND (NOT @sem_pasta::boolean OR m.pasta_id IS NULL)
  AND (sqlc.narg(arquivadas)::boolean IS NULL OR (m.arquivada_em IS NOT NULL) = sqlc.narg(arquivadas))
  AND (NOT m.privada OR @ve_metas_privadas::boolean OR m.criado_por = @usuario_id::uuid
       OR EXISTS (SELECT 1 FROM metas_donos d
                  WHERE d.tenant_id = m.tenant_id AND d.meta_id = m.id AND d.usuario_id = @usuario_id::uuid))
ORDER BY m.numero DESC
LIMIT @limite;

-- name: MetasPorIds :many
-- 055-I2: as metas do card metas, numa consulta (sem query dentro de for); a privada fora de alcance some do
-- resultado, nunca erro — o Go decide a ordem (metaIds) e ignora o que não voltou.
SELECT sqlc.embed(m),
       (m.criado_por = @usuario_id::uuid
        OR EXISTS (SELECT 1 FROM metas_donos d
                   WHERE d.tenant_id = m.tenant_id AND d.meta_id = m.id AND d.usuario_id = @usuario_id::uuid))::boolean
           AS do_usuario
FROM metas m
WHERE m.tenant_id = @tenant_id AND m.id = ANY(@ids::uuid[])
  AND (NOT m.privada OR @ve_metas_privadas::boolean OR m.criado_por = @usuario_id::uuid
       OR EXISTS (SELECT 1 FROM metas_donos d
                  WHERE d.tenant_id = m.tenant_id AND d.meta_id = m.id AND d.usuario_id = @usuario_id::uuid));

-- name: EditarMeta :one
-- Campo nulo = não muda; mudar_* grava o valor, mesmo nulo (cor, prazo e pasta). arquivar: true arquiva (mantém a data
-- se já estava), false desarquiva, nulo não muda.
UPDATE metas SET
    nome          = coalesce(sqlc.narg(nome), nome),
    descricao     = coalesce(sqlc.narg(descricao), descricao),
    cor           = CASE WHEN @mudar_cor::boolean THEN sqlc.narg(cor) ELSE cor END,
    privada       = coalesce(sqlc.narg(privada), privada),
    prazo         = CASE WHEN @mudar_prazo::boolean THEN sqlc.narg(prazo) ELSE prazo END,
    pasta_id      = CASE WHEN @mudar_pasta::boolean THEN sqlc.narg(pasta_id) ELSE pasta_id END,
    arquivada_em  = CASE sqlc.narg(arquivar)::boolean WHEN true THEN coalesce(arquivada_em, now())
                                                      WHEN false THEN NULL ELSE arquivada_em END,
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: ApagarMeta :execrows
-- Donos, alvos, tarefas escolhidas e histórico saem em cascata.
DELETE FROM metas WHERE tenant_id = @tenant_id AND id = @id;

-- name: TrocarDonosMeta :exec
-- Os donos passam a ser exatamente os dados.
WITH fora AS (
    DELETE FROM metas_donos
    WHERE tenant_id = @tenant_id AND meta_id = @meta_id AND usuario_id <> ALL(@usuario_ids::uuid[])
)
INSERT INTO metas_donos (tenant_id, meta_id, usuario_id)
SELECT @tenant_id, @meta_id, u FROM unnest(@usuario_ids::uuid[]) AS u
ON CONFLICT DO NOTHING;

-- name: DonosDasMetas :many
SELECT d.meta_id, d.usuario_id, u.nome
FROM metas_donos d
JOIN usuarios u ON u.tenant_id = d.tenant_id AND u.id = d.usuario_id
WHERE d.tenant_id = @tenant_id AND d.meta_id = ANY(@meta_ids::uuid[])
ORDER BY d.meta_id, d.criado_em, d.usuario_id;

-- name: CriarAlvo :one
-- Os padrões por tipo: início nulo é 0 e atual nulo começa no início (número e moeda), a moeda sem unidade é BRL e o
-- sim/não nasce não feito. Forma errada para o tipo falha no metas_alvos_forma_check (23514). Sem linha: a Idempotency-Key já criou
-- um (AlvoPorChave).
INSERT INTO metas_alvos (tenant_id, meta_id, nome, tipo, ordem, inicio, alvo, atual, unidade, feito, lista_id,
                         chave_idempotencia)
VALUES (@tenant_id, @meta_id, @nome, @tipo, @ordem,
        CASE WHEN @tipo IN ('numero', 'moeda') THEN coalesce(sqlc.narg(inicio)::numeric, 0) END, sqlc.narg(alvo),
        CASE WHEN @tipo IN ('numero', 'moeda')
             THEN coalesce(sqlc.narg(atual)::numeric, sqlc.narg(inicio)::numeric, 0) END,
        coalesce(sqlc.narg(unidade)::text, CASE WHEN @tipo = 'moeda' THEN 'BRL' END),
        coalesce(sqlc.narg(feito)::boolean, CASE WHEN @tipo = 'sim_nao' THEN false END),
        sqlc.narg(lista_id), sqlc.narg(chave))
ON CONFLICT (tenant_id, meta_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING *;

-- name: AlvoPorChave :one
SELECT * FROM metas_alvos WHERE tenant_id = @tenant_id AND meta_id = @meta_id AND chave_idempotencia = @chave;

-- name: TravarMeta :one
-- Na transação de criar o alvo: o limite de alvos por meta conta com a meta travada.
SELECT id FROM metas WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: ProximaOrdemAlvo :one
-- A ordem para criar no fim (0 sem nenhum) e quantos a meta já tem.
SELECT coalesce(max(ordem) + 1, 0)::int AS ordem, count(*)::int AS total
FROM metas_alvos WHERE tenant_id = @tenant_id AND meta_id = @meta_id;

-- name: BuscarAlvo :one
-- O alvo com a regra da meta privada; do_usuario é o da meta.
SELECT sqlc.embed(a),
       (m.criado_por = @usuario_id::uuid
        OR EXISTS (SELECT 1 FROM metas_donos d
                   WHERE d.tenant_id = m.tenant_id AND d.meta_id = m.id AND d.usuario_id = @usuario_id::uuid))::boolean
           AS do_usuario
FROM metas_alvos a
JOIN metas m ON m.tenant_id = a.tenant_id AND m.id = a.meta_id
WHERE a.tenant_id = @tenant_id AND a.id = @id
  AND (NOT m.privada OR @ve_metas_privadas::boolean OR m.criado_por = @usuario_id::uuid
       OR EXISTS (SELECT 1 FROM metas_donos d
                  WHERE d.tenant_id = m.tenant_id AND d.meta_id = m.id AND d.usuario_id = @usuario_id::uuid));

-- name: AlvosDasMetas :many
-- Os ids vêm da ListarMetas ou da BuscarMeta, que já aplicaram a regra da meta privada.
SELECT * FROM metas_alvos
WHERE tenant_id = @tenant_id AND meta_id = ANY(@meta_ids::uuid[])
ORDER BY meta_id, ordem, id;

-- name: EditarAlvo :one
-- Campo nulo = não muda; o tipo não muda. mudar_lista grava lista_id (nula = as tarefas escolhidas) e, com lista,
-- tira as escolhidas no mesmo comando. Forma errada para o tipo falha no metas_alvos_forma_check (23514).
WITH limpa AS (
    DELETE FROM metas_alvos_tarefas x
    WHERE x.tenant_id = @tenant_id::uuid AND x.alvo_id = @id::uuid AND @mudar_lista::boolean
      AND sqlc.narg(lista_id)::uuid IS NOT NULL
)
UPDATE metas_alvos SET
    nome          = coalesce(sqlc.narg(nome), nome),
    ordem         = coalesce(sqlc.narg(ordem), ordem),
    inicio        = coalesce(sqlc.narg(inicio), inicio),
    alvo          = coalesce(sqlc.narg(alvo), alvo),
    unidade       = coalesce(sqlc.narg(unidade), unidade),
    lista_id      = CASE WHEN @mudar_lista::boolean THEN sqlc.narg(lista_id) ELSE lista_id END,
    atualizado_em = now()
WHERE metas_alvos.tenant_id = @tenant_id::uuid AND metas_alvos.id = @id::uuid
RETURNING *;

-- name: ApagarAlvo :execrows
DELETE FROM metas_alvos WHERE tenant_id = @tenant_id AND id = @id;

-- name: TrocarTarefasDoAlvo :exec
-- As escolhidas passam a ser exatamente as dadas, só no alvo Tarefas sem lista (nos outros não grava nada; o Go
-- confere a forma antes, pela BuscarAlvo).
WITH fora AS (
    DELETE FROM metas_alvos_tarefas x
    WHERE x.tenant_id = @tenant_id::uuid AND x.alvo_id = @alvo_id::uuid AND x.tarefa_id <> ALL(@tarefa_ids::uuid[])
)
INSERT INTO metas_alvos_tarefas (tenant_id, alvo_id, tarefa_id)
SELECT @tenant_id::uuid, @alvo_id::uuid, t FROM unnest(@tarefa_ids::uuid[]) AS t
WHERE EXISTS (SELECT 1 FROM metas_alvos a
              WHERE a.tenant_id = @tenant_id::uuid AND a.id = @alvo_id::uuid AND a.tipo = 'tarefas' AND a.lista_id IS NULL)
ON CONFLICT DO NOTHING;

-- name: TarefasDosAlvos :many
SELECT alvo_id, tarefa_id FROM metas_alvos_tarefas
WHERE tenant_id = @tenant_id AND alvo_id = ANY(@alvo_ids::uuid[])
ORDER BY alvo_id, criado_em, tarefa_id;

-- name: AtualizarAlvo :one
-- POST /metas/alvos/{id}/atualizar: grava atual (número e moeda) ou feito (sim/não) e o histórico no mesmo comando.
-- Sem linha: o valor não é o do tipo (o Go devolve 422) ou a Idempotency-Key já gravou (AtualizacaoPorChave).
WITH alvo AS (
    UPDATE metas_alvos SET atual = sqlc.narg(atual)::numeric, feito = sqlc.narg(feito)::boolean, atualizado_em = now()
    WHERE tenant_id = @tenant_id::uuid AND id = @alvo_id::uuid
      AND ((tipo IN ('numero', 'moeda') AND sqlc.narg(atual)::numeric IS NOT NULL AND sqlc.narg(feito)::boolean IS NULL)
           OR (tipo = 'sim_nao' AND sqlc.narg(feito)::boolean IS NOT NULL AND sqlc.narg(atual)::numeric IS NULL))
      AND (sqlc.narg(chave)::uuid IS NULL
           OR NOT EXISTS (SELECT 1 FROM metas_alvos_historico h
                          WHERE h.tenant_id = @tenant_id::uuid AND h.alvo_id = @alvo_id::uuid
                            AND h.chave_idempotencia = sqlc.narg(chave)::uuid))
    RETURNING id, atual, feito
)
INSERT INTO metas_alvos_historico (tenant_id, alvo_id, atual, feito, nota, usuario_id, chave_idempotencia)
SELECT @tenant_id::uuid, a.id, a.atual, a.feito, sqlc.narg(nota)::text, sqlc.narg(usuario_id)::uuid,
    sqlc.narg(chave)::uuid
FROM alvo a
ON CONFLICT (tenant_id, alvo_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING *;

-- name: AtualizacaoPorChave :one
SELECT * FROM metas_alvos_historico WHERE tenant_id = @tenant_id AND alvo_id = @alvo_id AND chave_idempotencia = @chave;

-- name: HistoricoDosAlvos :many
-- As @por_alvo mais recentes de cada alvo dado, da mais nova para a mais antiga; usuario_nome nulo = a pessoa saiu.
SELECT h.id, h.alvo_id, h.atual, h.feito, h.nota, h.usuario_id, h.criado_em, u.nome AS usuario_nome
FROM (SELECT x.*, row_number() OVER (PARTITION BY x.alvo_id ORDER BY x.criado_em DESC, x.id DESC) AS n
      FROM metas_alvos_historico x
      WHERE x.tenant_id = @tenant_id AND x.alvo_id = ANY(@alvo_ids::uuid[])) h
LEFT JOIN usuarios u ON u.tenant_id = h.tenant_id AND u.id = h.usuario_id
WHERE h.n <= @por_alvo::int
ORDER BY h.alvo_id, h.criado_em DESC, h.id DESC;

-- name: ProgressoDosAlvosTarefas :many
-- Concluídas e total de cada alvo Tarefas dado: as da lista (lista_id) ou as escolhidas, sem as arquivadas e só as que
-- a pessoa vê (a regra de espaço privado da ListarTarefas; @ve_espacos_privados é o admin e o gestor, no Go). O alvo
-- sem nenhuma tarefa visível não volta (0 de 0).
WITH escopo AS (
    SELECT a.id AS alvo_id, t.status, t.lista_id
    FROM metas_alvos a
    JOIN tarefas t ON t.tenant_id = a.tenant_id AND t.lista_id = a.lista_id
    WHERE a.tenant_id = @tenant_id::uuid AND a.id = ANY(@alvo_ids::uuid[]) AND a.tipo = 'tarefas'
      AND t.arquivada_em IS NULL
    UNION ALL
    SELECT a.id, t.status, t.lista_id
    FROM metas_alvos a
    JOIN metas_alvos_tarefas x ON x.tenant_id = a.tenant_id AND x.alvo_id = a.id
    JOIN tarefas t ON t.tenant_id = x.tenant_id AND t.id = x.tarefa_id
    WHERE a.tenant_id = @tenant_id::uuid AND a.id = ANY(@alvo_ids::uuid[]) AND a.tipo = 'tarefas'
      AND a.lista_id IS NULL AND t.arquivada_em IS NULL
)
SELECT s.alvo_id::uuid AS alvo_id, count(*) AS total, count(*) FILTER (WHERE s.status = 'concluida') AS concluidas
FROM escopo s
WHERE s.lista_id IS NULL OR @ve_espacos_privados::boolean
   OR NOT EXISTS (SELECT 1 FROM listas l
                  JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                  WHERE l.tenant_id = @tenant_id::uuid AND l.id = s.lista_id AND e.privado
                    AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                    WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                      AND m.usuario_id = @usuario_id::uuid))
GROUP BY s.alvo_id;

-- Importação das metas do ClickUp (fase metas): upsert pelo mapa, como as Importar* da 055-K. Os donos entram pela
-- TrocarDonosMeta e as tarefas escolhidas pela TrocarTarefasDoAlvo.

-- name: ImportarMetaPasta :one
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'meta_pasta'
      AND id_externo = @id_externo::text
), atualizado AS (
    UPDATE metas_pastas SET nome = @nome::text
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa)
    RETURNING id
), novo AS (
    INSERT INTO metas_pastas (tenant_id, nome, ordem)
    SELECT @tenant_id::uuid, @nome::text, @ordem::int
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'meta_pasta', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- name: ImportarMeta :one
-- Só a nova gasta número do metas_contador; a atualizada mantém o seu.
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'meta' AND id_externo = @id_externo::text
), atualizado AS (
    UPDATE metas SET pasta_id = sqlc.narg(pasta_id)::uuid, nome = @nome::text, descricao = @descricao::text,
        cor = sqlc.narg(cor)::text, prazo = sqlc.narg(prazo)::date, privada = @privada::boolean,
        arquivada_em = CASE WHEN @arquivada::boolean THEN coalesce(arquivada_em, now()) END, atualizado_em = now()
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa)
    RETURNING id
), numero AS (
    INSERT INTO metas_contador (tenant_id, ultimo)
    SELECT @tenant_id::uuid, 1
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    ON CONFLICT (tenant_id) DO UPDATE SET ultimo = metas_contador.ultimo + 1
    RETURNING ultimo
), novo AS (
    INSERT INTO metas (tenant_id, numero, pasta_id, nome, descricao, cor, prazo, privada, criado_por, arquivada_em)
    SELECT @tenant_id::uuid, n.ultimo, sqlc.narg(pasta_id)::uuid, @nome::text, @descricao::text, sqlc.narg(cor)::text,
        sqlc.narg(prazo)::date, @privada::boolean, sqlc.narg(criado_por)::uuid, CASE WHEN @arquivada::boolean THEN now() END
    FROM numero n
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'meta', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- name: ImportarMetaAlvo :one
-- O alvo atualizado troca a forma inteira (o tipo pode ter mudado no ClickUp); forma errada para o tipo falha no
-- metas_alvos_forma_check (23514).
WITH mapa AS (
    SELECT id_interno FROM importacoes_mapa
    WHERE tenant_id = @tenant_id::uuid AND fonte = @fonte::text AND tipo = 'meta_alvo' AND id_externo = @id_externo::text
), atualizado AS (
    UPDATE metas_alvos SET nome = @nome::text, tipo = @tipo::text, inicio = sqlc.narg(inicio)::numeric,
        alvo = sqlc.narg(alvo)::numeric, atual = sqlc.narg(atual)::numeric, unidade = sqlc.narg(unidade)::text,
        feito = sqlc.narg(feito)::boolean, lista_id = sqlc.narg(lista_id)::uuid, atualizado_em = now()
    WHERE tenant_id = @tenant_id::uuid AND id = (SELECT id_interno FROM mapa) AND meta_id = @meta_id::uuid
    RETURNING id
), novo AS (
    INSERT INTO metas_alvos (tenant_id, meta_id, nome, tipo, ordem, inicio, alvo, atual, unidade, feito, lista_id)
    SELECT @tenant_id::uuid, @meta_id::uuid, @nome::text, @tipo::text, @ordem::int, sqlc.narg(inicio)::numeric,
        sqlc.narg(alvo)::numeric, sqlc.narg(atual)::numeric, sqlc.narg(unidade)::text, sqlc.narg(feito)::boolean,
        sqlc.narg(lista_id)::uuid
    WHERE NOT EXISTS (SELECT 1 FROM atualizado)
    RETURNING id
), linha AS (
    SELECT id, false AS criado FROM atualizado UNION ALL SELECT id, true FROM novo
), gravado AS (
    INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
    SELECT @tenant_id::uuid, @fonte::text, 'meta_alvo', @id_externo::text, id, @importacao_id::uuid FROM linha
    ON CONFLICT (tenant_id, fonte, tipo, id_externo) DO UPDATE
        SET id_interno = excluded.id_interno, importacao_id = excluded.importacao_id, atualizado_em = now()
)
SELECT id, criado::boolean AS criado FROM linha;

-- name: CargaAbertaDasPessoas :many
-- Spec 055-L1 (triar, menos_carga): quantas tarefas abertas (não concluídas nem arquivadas) cada pessoa tem, como
-- principal ou na lista de responsáveis. Quem não tem nenhuma volta com 0.
SELECT p.id::uuid AS usuario_id, count(t.id) AS abertas
FROM unnest(@ids::uuid[]) AS p(id)
LEFT JOIN tarefas t ON t.tenant_id = @tenant_id AND t.status <> 'concluida' AND t.arquivada_em IS NULL
     AND (t.responsavel_id = p.id
          OR EXISTS (SELECT 1 FROM tarefas_responsaveis r
                     WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id AND r.usuario_id = p.id))
GROUP BY p.id;

-- Spec 055-A2: funções ligáveis, arquivar, lixeira e templates de estrutura.

-- name: FuncoesLigadasDosDonos :many
-- As linhas próprias dos nós dados (um, ou a linhagem lista → pasta → espaço numa leitura só); a herança e o catálogo
-- resolvem no Go. Dono nulo não casa com nada.
SELECT espaco_id, pasta_id, lista_id, chave, ligada
FROM funcoes_ligadas
WHERE tenant_id = @tenant_id
  AND (espaco_id = sqlc.narg(espaco_id) OR pasta_id = sqlc.narg(pasta_id) OR lista_id = sqlc.narg(lista_id));

-- name: FuncoesLigadasDosDonosEmLote :many
-- As funções próprias de vários donos numa consulta (055-A2: capturarEstrutura, sem query dentro de for); mesma
-- forma da CamposDosDonos.
SELECT espaco_id, pasta_id, lista_id, chave, ligada
FROM funcoes_ligadas
WHERE tenant_id = @tenant_id
  AND (espaco_id = ANY(@espaco_ids::uuid[]) OR pasta_id = ANY(@pasta_ids::uuid[]) OR lista_id = ANY(@lista_ids::uuid[]));

-- name: GravarFuncoesDoDono :exec
-- Um dono só (os outros dois nulos; dois ou nenhum = 23514); grava cada chave dada (chaves e ligadas, mesmo índice).
-- A linha que já existe troca o valor. Nó de outro tenant falha na FK composta (23503); chave fora do catálogo, 23514.
INSERT INTO funcoes_ligadas (tenant_id, espaco_id, pasta_id, lista_id, chave, ligada)
SELECT @tenant_id, sqlc.narg(espaco_id)::uuid, sqlc.narg(pasta_id)::uuid, sqlc.narg(lista_id)::uuid, f.chave, f.ligada
FROM (SELECT unnest(@chaves::text[]) AS chave, unnest(@ligadas::boolean[]) AS ligada) AS f
ON CONFLICT (tenant_id, espaco_id, pasta_id, lista_id, chave) DO UPDATE SET ligada = excluded.ligada
WHERE funcoes_ligadas.ligada IS DISTINCT FROM excluded.ligada;

-- name: CriarModeloEstrutura :one
-- Sem linha: a Idempotency-Key já salvou um (ModeloEstruturaPorChave o devolve). Nome repetido no escritório, sem
-- diferenciar maiúscula: 23505 em uq_modelos_estrutura_nome.
INSERT INTO modelos_estrutura (tenant_id, nome, tipo, estrutura, criado_por, chave_idempotencia)
VALUES (@tenant_id, @nome, @tipo, @estrutura, sqlc.narg(criado_por), sqlc.narg(chave))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id, nome, tipo, criado_em;

-- name: ModeloEstruturaPorChave :one
SELECT id, nome, tipo, criado_em FROM modelos_estrutura WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: ListarModelosEstrutura :many
-- tipo nulo = todos.
SELECT id, nome, tipo, criado_em
FROM modelos_estrutura
WHERE tenant_id = @tenant_id AND (sqlc.narg(tipo)::text IS NULL OR tipo = sqlc.narg(tipo))
ORDER BY lower(nome), id
LIMIT 500;

-- name: BuscarModeloEstrutura :one
SELECT id, nome, tipo, estrutura, criado_em FROM modelos_estrutura WHERE tenant_id = @tenant_id AND id = @id;

-- Arquivar só esconde da árvore. arquivar = true grava, false tira. 0 = não existe, está na lixeira ou já estava
-- assim (o PUT repetido dá o mesmo resultado).

-- name: ArquivarEspaco :execrows
UPDATE espacos SET arquivado_em = CASE WHEN @arquivar::boolean THEN now() END, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL AND (arquivado_em IS NULL) = @arquivar::boolean;

-- name: ArquivarPasta :execrows
UPDATE pastas SET arquivado_em = CASE WHEN @arquivar::boolean THEN now() END, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL AND (arquivado_em IS NULL) = @arquivar::boolean;

-- name: ArquivarLista :execrows
UPDATE listas SET arquivado_em = CASE WHEN @arquivar::boolean THEN now() END, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NULL AND (arquivado_em IS NULL) = @arquivar::boolean;

-- name: ContarConteudoDoNo :one
-- O 409 do apagar sem confirmar: um dono só. Espaço conta as pastas e listas dele; pasta, as listas dela; lista, 0 e 0.
-- tarefas = as das listas contadas (na lista, as dela). O que já está na lixeira não conta.
WITH ls AS (
    SELECT l.id FROM listas l
    WHERE l.tenant_id = @tenant_id AND l.apagado_em IS NULL
      AND (l.espaco_id = sqlc.narg(espaco_id) OR l.pasta_id = sqlc.narg(pasta_id) OR l.id = sqlc.narg(lista_id))
)
SELECT (SELECT count(*) FROM pastas p
        WHERE p.tenant_id = @tenant_id AND p.espaco_id = sqlc.narg(espaco_id) AND p.apagado_em IS NULL) AS pastas,
       (SELECT count(*) FROM ls WHERE ls.id IS DISTINCT FROM sqlc.narg(lista_id)::uuid) AS listas,
       (SELECT count(*) FROM tarefas t JOIN ls ON t.lista_id = ls.id WHERE t.tenant_id = @tenant_id) AS tarefas;

-- Apagar põe na lixeira o nó e o que está dentro (fora da lixeira) com o mesmo apagado_em, para o Restaurar devolver
-- junto. Sem confirmar, só apaga o vazio (update condicional). Sem linha: não existe, já está na lixeira, tem conteúdo
-- sem confirmar (o 409 conta pela ContarConteudoDoNo) ou, no espaço, é o padrão (422).

-- name: ApagarEspaco :one
WITH no AS (
    UPDATE espacos e SET apagado_em = now(), atualizado_em = now()
    WHERE e.tenant_id = @tenant_id AND e.id = @id AND e.apagado_em IS NULL AND NOT e.padrao
      AND (@confirmar::boolean
           OR (NOT EXISTS (SELECT 1 FROM pastas p
                           WHERE p.tenant_id = e.tenant_id AND p.espaco_id = e.id AND p.apagado_em IS NULL)
               AND NOT EXISTS (SELECT 1 FROM listas l
                               WHERE l.tenant_id = e.tenant_id AND l.espaco_id = e.id AND l.apagado_em IS NULL)))
    RETURNING e.id, e.apagado_em
), dentro_pastas AS (
    UPDATE pastas p SET apagado_em = no.apagado_em, atualizado_em = now()
    FROM no WHERE p.tenant_id = @tenant_id AND p.espaco_id = no.id AND p.apagado_em IS NULL
), dentro_listas AS (
    UPDATE listas l SET apagado_em = no.apagado_em, atualizado_em = now()
    FROM no WHERE l.tenant_id = @tenant_id AND l.espaco_id = no.id AND l.apagado_em IS NULL
)
SELECT apagado_em FROM no;

-- name: PastaTemEntrada :one
-- Antes de apagar: a pasta não pode conter a lista Entrada movida para dentro dela (055-A1 deixa mover; 055-A2 não
-- deixa apagar essa pasta enquanto ela estiver lá — mesma regra do espaço padrão).
SELECT EXISTS (SELECT 1 FROM listas l
               WHERE l.tenant_id = @tenant_id AND l.pasta_id = @pasta_id AND l.entrada AND l.apagado_em IS NULL)::bool;

-- name: ApagarPasta :one
WITH no AS (
    UPDATE pastas p SET apagado_em = now(), atualizado_em = now()
    WHERE p.tenant_id = @tenant_id AND p.id = @id AND p.apagado_em IS NULL
      AND NOT EXISTS (SELECT 1 FROM listas le
                      WHERE le.tenant_id = p.tenant_id AND le.pasta_id = p.id AND le.entrada AND le.apagado_em IS NULL)
      AND (@confirmar::boolean
           OR NOT EXISTS (SELECT 1 FROM listas l
                          WHERE l.tenant_id = p.tenant_id AND l.pasta_id = p.id AND l.apagado_em IS NULL))
    RETURNING p.id, p.apagado_em
), dentro_listas AS (
    UPDATE listas l SET apagado_em = no.apagado_em, atualizado_em = now()
    FROM no WHERE l.tenant_id = @tenant_id AND l.pasta_id = no.id AND l.apagado_em IS NULL
)
SELECT apagado_em FROM no;

-- name: ApagarLista :one
UPDATE listas l SET apagado_em = now(), atualizado_em = now()
WHERE l.tenant_id = @tenant_id AND l.id = @id AND l.apagado_em IS NULL
  AND (@confirmar::boolean
       OR NOT EXISTS (SELECT 1 FROM tarefas t WHERE t.tenant_id = l.tenant_id AND t.lista_id = l.id))
RETURNING apagado_em;

-- Restaurar tira da lixeira o nó e o que foi apagado junto (mesmo apagado_em); o que já estava na lixeira antes fica.
-- A linha travada guarda o apagado_em de antes. Sem linha: não existe ou não está na lixeira (o job já purgou = 404).

-- name: RestaurarEspaco :one
WITH antes AS (
    SELECT x.id, x.apagado_em FROM espacos x
    WHERE x.tenant_id = @tenant_id AND x.id = @id AND x.apagado_em IS NOT NULL FOR UPDATE
), no AS (
    UPDATE espacos e SET apagado_em = NULL, atualizado_em = now()
    FROM antes WHERE e.tenant_id = @tenant_id AND e.id = antes.id
    RETURNING e.id
), dentro_pastas AS (
    UPDATE pastas p SET apagado_em = NULL, atualizado_em = now()
    FROM antes WHERE p.tenant_id = @tenant_id AND p.espaco_id = antes.id AND p.apagado_em = antes.apagado_em
), dentro_listas AS (
    UPDATE listas l SET apagado_em = NULL, atualizado_em = now()
    FROM antes WHERE l.tenant_id = @tenant_id AND l.espaco_id = antes.id AND l.apagado_em = antes.apagado_em
)
SELECT id FROM no;

-- name: RestaurarPasta :one
WITH antes AS (
    SELECT x.id, x.apagado_em FROM pastas x
    WHERE x.tenant_id = @tenant_id AND x.id = @id AND x.apagado_em IS NOT NULL FOR UPDATE
), no AS (
    UPDATE pastas p SET apagado_em = NULL, atualizado_em = now()
    FROM antes WHERE p.tenant_id = @tenant_id AND p.id = antes.id
    RETURNING p.id
), dentro_listas AS (
    UPDATE listas l SET apagado_em = NULL, atualizado_em = now()
    FROM antes WHERE l.tenant_id = @tenant_id AND l.pasta_id = antes.id AND l.apagado_em = antes.apagado_em
)
SELECT id FROM no;

-- name: RestaurarLista :one
UPDATE listas SET apagado_em = NULL, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND apagado_em IS NOT NULL
RETURNING id;

-- name: ListarLixeira :many
-- Espaços, pastas, listas e campos apagados desde @desde (o Go passa agora − 30 dias). Só o que se restaura sozinho:
-- o que está dentro de um nó também na lixeira volta com ele e não aparece à parte.
SELECT x.tipo, x.id, x.nome, x.apagado_em FROM (
    SELECT 'espaco'::text AS tipo, e.id, e.nome, e.apagado_em
    FROM espacos e
    WHERE e.tenant_id = @tenant_id AND e.apagado_em >= @desde
    UNION ALL
    SELECT 'pasta', p.id, p.nome, p.apagado_em
    FROM pastas p
    JOIN espacos e ON e.tenant_id = p.tenant_id AND e.id = p.espaco_id
    WHERE p.tenant_id = @tenant_id AND p.apagado_em >= @desde AND e.apagado_em IS NULL
    UNION ALL
    SELECT 'lista', l.id, l.nome, l.apagado_em
    FROM listas l
    JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
    LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
    WHERE l.tenant_id = @tenant_id AND l.apagado_em >= @desde AND e.apagado_em IS NULL AND p.apagado_em IS NULL
    UNION ALL
    SELECT 'campo', c.id, c.nome, c.apagado_em
    FROM campos c
    LEFT JOIN espacos e ON e.tenant_id = c.tenant_id AND e.id = c.espaco_id
    LEFT JOIN pastas p ON p.tenant_id = c.tenant_id AND p.id = c.pasta_id
    LEFT JOIN listas l ON l.tenant_id = c.tenant_id AND l.id = c.lista_id
    WHERE c.tenant_id = @tenant_id AND c.apagado_em >= @desde
      AND e.apagado_em IS NULL AND p.apagado_em IS NULL AND l.apagado_em IS NULL
) AS x
ORDER BY x.apagado_em DESC, x.id
LIMIT 1000;

-- Job tarefa.purgar_lixeira (exceção ao filtro de tenant: varre todos os escritórios e devolve só ids). Na mesma
-- transação: ItensParaPurgar, PurgarTarefasDaLixeira e PurgarLixeira com os ids devolvidos. As duas de apagar conferem
-- de novo o apagado_em (o restaurado no meio do caminho fica); rodar de novo não acha mais nada.

-- name: ItensParaPurgar :many
-- Apagados antes de @antes_de (o Go passa agora − 30 dias), até @limite por rodada.
SELECT e.tenant_id, 'espaco'::text AS tipo, e.id FROM espacos e WHERE e.apagado_em < @antes_de::timestamptz
UNION ALL
SELECT p.tenant_id, 'pasta', p.id FROM pastas p WHERE p.apagado_em < @antes_de::timestamptz
UNION ALL
SELECT l.tenant_id, 'lista', l.id FROM listas l WHERE l.apagado_em < @antes_de::timestamptz
UNION ALL
SELECT c.tenant_id, 'campo', c.id FROM campos c WHERE c.apagado_em < @antes_de::timestamptz
LIMIT @limite::int;

-- name: PurgarTarefasDaLixeira :execrows
-- Antes da PurgarLixeira: as tarefas das listas que vão sumir (a lista, a pasta dela ou o espaço dela no lote). Sem
-- isso o cascade dos status do nó esbarra no RESTRICT de tarefas.status_id.
WITH alvo AS (
    SELECT unnest(@tenant_ids::uuid[]) AS tenant_id, unnest(@tipos::text[]) AS tipo, unnest(@ids::uuid[]) AS id
)
DELETE FROM tarefas t
USING listas l
JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
WHERE t.tenant_id = l.tenant_id AND t.lista_id = l.id
  AND EXISTS (SELECT 1 FROM alvo a
              WHERE a.tenant_id = l.tenant_id
                AND ((a.tipo = 'lista' AND a.id = l.id AND l.apagado_em < @antes_de)
                     OR (a.tipo = 'pasta' AND a.id = l.pasta_id AND p.apagado_em < @antes_de)
                     OR (a.tipo = 'espaco' AND a.id = l.espaco_id AND e.apagado_em < @antes_de)));

-- name: PurgarLixeira :exec
-- Hard DELETE dos ids do lote ainda apagados antes de @antes_de; o resto (pastas, listas, status, campos, funções,
-- visualizações) vai no cascade das FKs.
WITH alvo AS (
    SELECT unnest(@tenant_ids::uuid[]) AS tenant_id, unnest(@tipos::text[]) AS tipo, unnest(@ids::uuid[]) AS id
), fora_espacos AS (
    DELETE FROM espacos x USING alvo a
    WHERE a.tipo = 'espaco' AND x.tenant_id = a.tenant_id AND x.id = a.id AND x.apagado_em < @antes_de
), fora_pastas AS (
    DELETE FROM pastas x USING alvo a
    WHERE a.tipo = 'pasta' AND x.tenant_id = a.tenant_id AND x.id = a.id AND x.apagado_em < @antes_de
), fora_listas AS (
    DELETE FROM listas x USING alvo a
    WHERE a.tipo = 'lista' AND x.tenant_id = a.tenant_id AND x.id = a.id AND x.apagado_em < @antes_de
)
DELETE FROM campos x USING alvo a
WHERE a.tipo = 'campo' AND x.tenant_id = a.tenant_id AND x.id = a.id AND x.apagado_em < @antes_de;

-- name: CamposDosDonos :many
-- Duplicar e salvar como template (055-A2): os campos próprios dos nós dados, fora da lixeira, na ordem do dono.
SELECT id, nome, tipo, config, descricao, obrigatorio, espaco_id, pasta_id, lista_id, ordem
FROM campos
WHERE tenant_id = @tenant_id AND apagado_em IS NULL
  AND (espaco_id = ANY(@espaco_ids::uuid[]) OR pasta_id = ANY(@pasta_ids::uuid[]) OR lista_id = ANY(@lista_ids::uuid[]))
ORDER BY ordem NULLS LAST, criado_em, id
LIMIT 2000;

-- name: TarefasRaizDaLista :many
-- Duplicar com tarefas (055-A2): as de primeiro nível da lista, fora do arquivo; as filhas vão pelo copiarSubtarefas.
SELECT id FROM tarefas
WHERE tenant_id = @tenant_id AND lista_id = @lista_id AND tarefa_pai_id IS NULL AND arquivada_em IS NULL
ORDER BY ordem ASC NULLS LAST, criada_em, id
LIMIT 1000;

-- name: ReagendarPrazo :exec
-- Reagendar dependentes (055-A2): prazo e início juntos; o histórico e o evento saem pelo registrarEscrita.
UPDATE tarefas SET prazo = @prazo, inicio = @inicio, atualizada_em = now() WHERE tenant_id = @tenant_id AND id = @id;

-- Spec 094 (consulta estruturada do Caco): o que o módulo historico lê das tarefas importadas do ClickUp.

-- name: TarefasDoMapaClickUp :many
-- Cada ID do ClickUp com par no mapa e tarefa que ainda existe (apagar é DELETE) -> a tarefa, o espaço onde está hoje
-- (pela lista; nulo sem lista) e o cliente (nulo sem cliente). ID sem par ou tarefa apagada não volta.
SELECT m.id_externo, t.id AS tarefa_id, l.espaco_id, t.cliente_id
FROM importacoes_mapa m
JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
WHERE m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo = ANY(@ids::text[]);

-- name: IDsClickUpDosClientes :many
-- Os IDs do ClickUp das tarefas desses clientes, pelos dois caminhos que as gravam (TarefasImportadasPorID): o mapa da
-- importação do ClickNM e a chave_origem da importação na pasta do cliente.
SELECT m.id_externo FROM importacoes_mapa m
JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
WHERE m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND t.cliente_id = ANY(@clientes::uuid[])
UNION
SELECT regexp_replace(t.chave_origem, '^clickup:', '') FROM tarefas t
WHERE t.tenant_id = @tenant_id AND t.cliente_id = ANY(@clientes::uuid[]) AND t.origem = 'importacao' AND t.chave_origem LIKE 'clickup:%';

-- name: EspacosVisiveisDoUsuario :many
-- Os espaços que a pessoa vê agora: não privados, ou de que é membro; ve_privados (admin e gestor, decidido no Go)
-- recebe todos. Só os da lixeira ficam de fora: o arquivado segue visível para o histórico.
SELECT e.id
FROM espacos e
WHERE e.tenant_id = @tenant_id AND e.apagado_em IS NULL
  AND (NOT e.privado OR @ve_privados::boolean
       OR EXISTS (SELECT 1 FROM espacos_membros m
                  WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id))
ORDER BY e.id;

-- name: TarefasAtuaisDoClickUp :many
-- As tarefas de hoje vindas do ClickUp (pelo mapa) que a pessoa vê: não arquivadas, fora da lixeira e de espaço,
-- pasta e lista não arquivados; espaço privado só para membro ou ve_privados. Status pelo status_tarefa, senão o
-- simples; pasta vazia quando a lista está direto no espaço. cliente_id vai para o historico tirar o cliente travado
-- de quem não é admin (spec 094, Fase 2), com o mesmo escopo do hash do cursor.
SELECT m.id_externo, t.descricao AS titulo, e.nome AS espaco, coalesce(p.nome, '')::text AS pasta, l.nome AS lista,
       coalesce(s.nome, t.status)::text AS status, t.prioridade, t.prazo, t.atualizada_em, t.id AS tarefa_id,
       e.id AS espaco_id, e.privado, t.cliente_id,
       coalesce((SELECT array_agg(u.nome ORDER BY u.nome) FROM tarefas_responsaveis r
                 JOIN usuarios u ON u.tenant_id = r.tenant_id AND u.id = r.usuario_id
                 WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id), '{}')::text[] AS responsaveis
FROM importacoes_mapa m
JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
WHERE m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa'
  AND t.arquivada_em IS NULL
  AND l.apagado_em IS NULL AND l.arquivado_em IS NULL AND e.apagado_em IS NULL AND e.arquivado_em IS NULL
  AND (p.id IS NULL OR (p.apagado_em IS NULL AND p.arquivado_em IS NULL))
  AND (NOT e.privado OR @ve_privados::boolean
       OR EXISTS (SELECT 1 FROM espacos_membros em
                  WHERE em.tenant_id = e.tenant_id AND em.espaco_id = e.id AND em.usuario_id = @usuario_id))
ORDER BY m.id_externo;

-- name: SituacaoNaImportacao :many
-- Reconciliação (admin): para cada ID (ids nulo: todos os do mapa tipo tarefa e os que falharam no relatório), se está
-- no mapa, se a tarefa existe, se está arquivada, o título, o status e a lista de hoje, e o motivo da falha desse ID
-- (tipo tarefa) na importação mais recente que o registrou (importacoes.relatorio.falhas[].{tipo,idExterno,motivo},
-- só as 1000 primeiras de cada importação; vazio se não houver).
WITH falhas AS (
    SELECT f ->> 'idExterno' AS id_externo, f ->> 'motivo' AS motivo, i.criada_em
    FROM importacoes i
    CROSS JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(i.relatorio -> 'falhas') = 'array'
                                                 THEN i.relatorio -> 'falhas' ELSE '[]'::jsonb END) AS f
    WHERE i.tenant_id = @tenant_id AND i.fonte = 'clickup' AND f ->> 'tipo' = 'tarefa'
), alvo AS (
    SELECT unnest(sqlc.narg(ids)::text[]) AS id_externo WHERE sqlc.narg(ids)::text[] IS NOT NULL
    UNION
    SELECT mm.id_externo FROM importacoes_mapa mm
    WHERE sqlc.narg(ids)::text[] IS NULL AND mm.tenant_id = @tenant_id AND mm.fonte = 'clickup' AND mm.tipo = 'tarefa'
    UNION
    SELECT fs.id_externo FROM falhas fs WHERE sqlc.narg(ids)::text[] IS NULL AND fs.id_externo IS NOT NULL
)
SELECT x.id_externo::text AS id_externo, (m.id_interno IS NOT NULL)::boolean AS no_mapa,
       (t.id IS NOT NULL)::boolean AS tarefa_existe, (t.arquivada_em IS NOT NULL)::boolean AS arquivada,
       coalesce(t.descricao, '')::text AS titulo, coalesce(s.nome, t.status, '')::text AS status,
       coalesce(l.nome, '')::text AS lista, coalesce(fa.motivo, '')::text AS falha_registrada
FROM alvo x
LEFT JOIN importacoes_mapa m ON m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa'
    AND m.id_externo = x.id_externo
LEFT JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
LEFT JOIN LATERAL (
    SELECT fs.motivo FROM falhas fs WHERE fs.id_externo = x.id_externo ORDER BY fs.criada_em DESC LIMIT 1
) fa ON true
ORDER BY x.id_externo;

-- name: NomesDeEspacos :many
-- Spec 094 (Fase 2 complementar): o nome de cada espaço pedido, só do tenant; o da lixeira não volta.
SELECT id, nome FROM espacos
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) AND apagado_em IS NULL;

-- name: TarefasAbertasComResponsaveis :many
-- Spec 096: as não concluídas e não arquivadas, com todos os responsáveis (o principal e os da tarefas_responsaveis)
-- e a pasta do cliente. usuario nulo traz todas (admin); senão só as em que a pessoa é responsável. movida_em (specs 115 e
-- 116, item 23) é a última coisa feita na tarefa ou embaixo dela, em qualquer nível: comentário, mudança, anexo, item de
-- checklist marcado e subtarefa nova. O que a importação e o sistema gravam sozinhos (fonte sistema, anexo e item sem quem
-- fez) não é movimento. A subtarefa que a pessoa não vê também conta, porque daqui só sai a data. O UNION elimina o par
-- repetido, então a volta na árvore termina. As filhas vêm numa cópia só e o movimento, já somado por tarefa: sem isso o
-- custo estimado da recursão liga o JIT, que com 8 mil tarefas leva a leitura de 50 para 350 ms.
WITH RECURSIVE abertas AS (
    SELECT t.id, t.descricao, t.prazo, t.criada_em, t.cliente_id, t.prioridade, t.responsavel_id
    FROM tarefas t
    WHERE t.tenant_id = @tenant_id AND t.status <> 'concluida' AND t.arquivada_em IS NULL
      AND (sqlc.narg(usuario_id)::uuid IS NULL OR t.responsavel_id = sqlc.narg(usuario_id)::uuid
           OR EXISTS (SELECT 1 FROM tarefas_responsaveis r WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id
                      AND r.usuario_id = sqlc.narg(usuario_id)::uuid))
), filhas AS MATERIALIZED (
    SELECT t.id, t.tarefa_pai_id AS pai FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.tarefa_pai_id IS NOT NULL
), arvore AS (
    SELECT a.id AS raiz, a.id FROM abertas a
    UNION
    SELECT r.raiz, f.id FROM arvore r JOIN filhas f ON f.pai = r.id
), movimentos AS (
    SELECT m.tarefa_id, max(m.em) AS em
    FROM (SELECT h.tarefa_id, h.em FROM tarefas_historico h WHERE h.tenant_id = @tenant_id AND h.fonte <> 'sistema'
          UNION ALL
          SELECT k.tarefa_id, k.criado_em FROM tarefas_comentarios k WHERE k.tenant_id = @tenant_id
          UNION ALL
          SELECT x.tarefa_id, x.criado_em FROM tarefas_anexos x WHERE x.tenant_id = @tenant_id AND x.enviado_por IS NOT NULL
          UNION ALL
          SELECT l.tarefa_id, i.feito_em FROM checklists l
          JOIN checklist_itens i ON i.tenant_id = l.tenant_id AND i.checklist_id = l.id
          WHERE l.tenant_id = @tenant_id AND i.feito_por IS NOT NULL
          UNION ALL
          SELECT n.id, n.criada_em FROM tarefas n WHERE n.tenant_id = @tenant_id AND n.origem <> 'importacao') m
    GROUP BY m.tarefa_id
), movidas AS (
    SELECT r.raiz, max(m.em) AS em FROM arvore r JOIN movimentos m ON m.tarefa_id = r.id GROUP BY r.raiz
)
SELECT a.id, a.descricao, a.prazo, a.criada_em, a.cliente_id, c.nome AS cliente_nome, a.prioridade,
       GREATEST(a.criada_em, m.em)::timestamptz AS movida_em,
       ARRAY(SELECT x.u FROM (SELECT a.responsavel_id AS u
                              UNION SELECT r.usuario_id FROM tarefas_responsaveis r
                                    WHERE r.tenant_id = @tenant_id AND r.tarefa_id = a.id) x
             WHERE x.u IS NOT NULL ORDER BY x.u)::uuid[] AS responsaveis
FROM abertas a
LEFT JOIN movidas m ON m.raiz = a.id
LEFT JOIN clientes c ON c.tenant_id = @tenant_id AND c.id = a.cliente_id
ORDER BY a.criada_em, a.id;

-- Spec 100. Fase vinculos: liga as tarefas importadas do ClickUp à pasta do cliente.

-- name: TarefasForaDaRodada :many
-- As que a fase vinculos não toca (spec 100, item 1): a bloqueada nesta rodada (importacoes_bloqueios), por ela mesma, pela
-- lista, pela pasta ou pelo espaço, com tudo que está abaixo dela; e a de espaço que não foi escolhido (vazio = todos).
WITH RECURSIVE bloqueados AS (
    SELECT m.id_interno AS id
    FROM importacoes_bloqueios b
    JOIN importacoes_mapa m ON m.tenant_id = b.tenant_id AND m.fonte = 'clickup' AND m.tipo = b.tipo
        AND m.id_externo = b.id_externo
    WHERE b.tenant_id = @tenant_id AND b.importacao_id = @importacao_id
), fora AS (
    SELECT t.id
    FROM tarefas t
    LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
    WHERE t.tenant_id = @tenant_id
      AND (t.id IN (SELECT id FROM bloqueados) OR l.id IN (SELECT id FROM bloqueados)
           OR l.pasta_id IN (SELECT id FROM bloqueados) OR l.espaco_id IN (SELECT id FROM bloqueados))
    UNION
    SELECT s.id FROM tarefas s JOIN fora ON s.tarefa_pai_id = fora.id WHERE s.tenant_id = @tenant_id
)
SELECT id FROM fora
UNION
SELECT t.id
FROM tarefas t
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
WHERE t.tenant_id = @tenant_id AND cardinality(@espaco_ids::text[]) > 0
  AND NOT EXISTS (SELECT 1 FROM importacoes_mapa m
                  WHERE m.tenant_id = t.tenant_id AND m.fonte = 'clickup' AND m.tipo = 'espaco'
                    AND m.id_interno = l.espaco_id AND m.id_externo = ANY(@espaco_ids::text[]));

-- name: TarefasParaVincular :many
-- As tarefas do mapa do escritório (todas as importações, não só esta), menos as de TarefasForaDaRodada, na ordem do id
-- externo depois do cursor, com o que a porta usa para achar o cliente: nome, lista, tipo, descrição em texto e os campos de
-- texto preenchidos. privada: de espaço privado (055-A1), não cria pasta com o nome dela nem vai à memória.
SELECT m.id_externo, t.id, t.cliente_id, t.tarefa_pai_id, t.descricao AS nome, t.status, t.prazo, t.criada_em,
       t.concluida_em, coalesce(l.nome, '')::text AS lista, coalesce(tt.nome, '')::text AS tipo_nome,
       coalesce(e.privado, false)::boolean AS privada,
       coalesce((SELECT string_agg(b ->> 'texto', E'\n')
                 FROM jsonb_array_elements(CASE WHEN jsonb_typeof(t.descricao_rica -> 'blocos') = 'array'
                                                THEN t.descricao_rica -> 'blocos' ELSE '[]'::jsonb END) AS b), '')::text AS texto,
       coalesce((SELECT array_agg(v.valor #>> '{}')
                 FROM tarefas_campos_valores v
                 JOIN campos c ON c.tenant_id = v.tenant_id AND c.id = v.campo_id
                 WHERE v.tenant_id = t.tenant_id AND v.tarefa_id = t.id AND c.tipo IN ('texto', 'texto_longo')
                   AND jsonb_typeof(v.valor) = 'string'), '{}')::text[] AS campos
FROM importacoes_mapa m
JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
LEFT JOIN tipos_tarefa tt ON tt.tenant_id = t.tenant_id AND tt.id = t.tipo_id
WHERE m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo > @depois::text
  AND (t.id = ANY(@fora::uuid[])) IS NOT TRUE
ORDER BY m.id_externo
LIMIT @limite;

-- name: ContarAnexosRetidos :one
-- Os anexos das tarefas da rodada já ligadas a um cliente que não foram à pasta dele porque o espaço da tarefa é fechado no
-- NM (spec 100, parte E).
SELECT count(*)
FROM importacoes_mapa m
JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno AND t.cliente_id IS NOT NULL
JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id AND e.privado
JOIN tarefas_anexos a ON a.tenant_id = t.tenant_id AND a.tarefa_id = t.id
WHERE m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND (t.id = ANY(@fora::uuid[])) IS NOT TRUE;

-- name: ClienteDaTarefa :one
SELECT cliente_id FROM tarefas WHERE tenant_id = @tenant_id AND id = @id;

-- name: LigarTarefaAoCliente :execrows
-- Nunca sobrescreve: só a tarefa ainda sem cliente (spec 100, item 4).
UPDATE tarefas SET cliente_id = @cliente_id, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND cliente_id IS NULL;

-- name: LigarSubtarefasAoCliente :many
-- As subtarefas (em qualquer nível) ainda sem cliente herdam o cliente da tarefa pai (spec 100, itens 1.4 e 15), menos
-- a de espaço privado que quem liga não vê. A importação liga todas (ve_privado), menos as de TarefasForaDaRodada.
WITH RECURSIVE sub AS (
    SELECT s.id FROM tarefas s WHERE s.tenant_id = @tenant_id AND s.tarefa_pai_id = @tarefa_id
    UNION
    SELECT x.id FROM tarefas x JOIN sub ON x.tarefa_pai_id = sub.id WHERE x.tenant_id = @tenant_id
)
UPDATE tarefas AS t SET cliente_id = @cliente_id, atualizada_em = now()
FROM sub
WHERE t.tenant_id = @tenant_id AND t.id = sub.id AND t.cliente_id IS NULL
  AND (t.id = ANY(@fora::uuid[])) IS NOT TRUE
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
RETURNING t.id;

-- name: DesligarTarefasDoCliente :execrows
-- Desfazer da ferramenta vincular_tarefa_a_pasta: a tarefa e as subtarefas (em qualquer nível) voltam a nulo, só as
-- que ainda estão no cliente ligado e que quem desfaz vê (espaço privado, 055-A1).
WITH RECURSIVE arvore AS (
    SELECT r.id FROM tarefas r WHERE r.tenant_id = @tenant_id AND r.id = @tarefa_id
    UNION
    SELECT x.id FROM tarefas x JOIN arvore ON x.tarefa_pai_id = arvore.id WHERE x.tenant_id = @tenant_id
)
UPDATE tarefas AS t SET cliente_id = NULL, atualizada_em = now()
FROM arvore
WHERE t.tenant_id = @tenant_id AND t.id = arvore.id AND t.cliente_id = @cliente_id
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)));

-- name: AnexosDasTarefas :many
-- Os anexos das tarefas (inclusive os de comentário), com o nome original, para a pasta do cliente. privada: a tarefa
-- é de espaço privado, e a pasta, que toda a equipe abre, não recebe o anexo.
SELECT a.midia_id, a.nome,
       EXISTS (SELECT 1 FROM tarefas t
               JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
               JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
               WHERE t.tenant_id = a.tenant_id AND t.id = a.tarefa_id AND e.privado)::boolean AS privada
FROM tarefas_anexos a
WHERE a.tenant_id = @tenant_id AND a.tarefa_id = ANY(@tarefa_ids::uuid[])
ORDER BY a.criado_em, a.id;

-- name: ComentariosParaMemoria :many
-- Os comentários da tarefa com autor e data, para o texto da memória do Caco (spec 100, item 7).
SELECT c.texto, c.criado_em, coalesce(u.nome, '')::text AS autor
FROM tarefas_comentarios c
LEFT JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.autor_id
WHERE c.tenant_id = @tenant_id AND c.tarefa_id = @tarefa_id
ORDER BY c.criado_em, c.id
LIMIT 500;

-- name: MapaDatadoDosExternos :many
-- O mapa de um lote de ids externos com a hora da última gravação (spec 100, item 12): a página de Doc que o ClickUp
-- não mudou desde então não é gravada de novo.
SELECT id_externo, id_interno, atualizado_em FROM importacoes_mapa
WHERE tenant_id = @tenant_id AND fonte = @fonte AND tipo = @tipo AND id_externo = ANY(@ids_externos::text[]);

-- name: ClientesDoLugarImportado :many
-- Os clientes distintos ligados às tarefas de um lugar já importado (spec 100, item 11): a própria tarefa (com as_de_cima,
-- também as que estão acima dela), as da lista, as das listas da pasta ou as do espaço. Mais de um é dúvida e o Doc não vai
-- para pasta nenhuma; a trava da memória (spec 102, cenário 25) olha todos, com cliente nulo para a tarefa de travadas.
WITH RECURSIVE acima (id, pai) AS (
    SELECT s.id, s.tarefa_pai_id FROM tarefas s WHERE s.tenant_id = @tenant_id AND s.id = sqlc.narg(tarefa_id)::uuid
    UNION
    SELECT s.id, s.tarefa_pai_id FROM tarefas s JOIN acima a ON s.id = a.pai
    WHERE s.tenant_id = @tenant_id AND @as_de_cima::boolean
)
SELECT DISTINCT (CASE WHEN t.id = ANY(@travadas::uuid[]) THEN NULL ELSE t.cliente_id END)::uuid AS cliente_id
FROM tarefas t
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
WHERE t.tenant_id = @tenant_id AND (t.cliente_id IS NOT NULL OR t.id = ANY(@travadas::uuid[]))
  AND (t.id IN (SELECT a.id FROM acima a) OR t.lista_id = sqlc.narg(lista_id)::uuid
       OR l.pasta_id = sqlc.narg(pasta_id)::uuid OR l.espaco_id = sqlc.narg(espaco_id)::uuid);

-- name: TitulosDeEspacoPrivado :many
-- Memória do Caco (078): o título de toda tarefa, aberta ou não, em espaço privado de que a pessoa não é membro. Sem
-- usuário, os de todos os espaços privados. Admin e gestor veem tudo e não chamam (decidido no Go). O espaço ou a lista sem
-- tarefa vem com título vazio: o nome deles também é restrito (spec 116, item 29).
SELECT coalesce(t.descricao, '')::text AS descricao
FROM espacos e
LEFT JOIN listas l ON l.tenant_id = e.tenant_id AND l.espaco_id = e.id
LEFT JOIN tarefas t ON t.tenant_id = l.tenant_id AND t.lista_id = l.id
WHERE e.tenant_id = @tenant_id AND e.privado
  AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                  WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id);

-- name: TarefasImportadasPorID :many
-- A tarefa pelo ID do ClickUp, pelos dois caminhos que a gravam (spec 091): o mapa da importação do ClickNM (0138:44) e a
-- importação do Markdown na pasta do cliente, que grava chave_origem 'clickup:<id>' sem mapa; ou pelo ID dela no NM (spec
-- 115, item 14c), que vale também para a que nasceu aqui.
WITH alvo AS (
    SELECT m.id_interno AS id, 1 AS caminho FROM importacoes_mapa m
    WHERE m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo = @id_externo::text
    UNION ALL
    SELECT t.id, 2 FROM tarefas t
    WHERE t.tenant_id = @tenant_id AND t.origem = 'importacao' AND t.chave_origem = 'clickup:' || @id_externo::text
    UNION ALL
    SELECT t.id, 3 FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.id = sqlc.narg(id_no_nm)::uuid)
SELECT t.id, a.caminho::integer AS caminho, t.descricao AS titulo, coalesce(s.nome, t.status)::text AS status, t.prioridade,
       t.prazo, coalesce(e.nome, '')::text AS espaco, coalesce(p.nome, '')::text AS pasta, coalesce(l.nome, '')::text AS lista,
       t.descricao_rica, t.cliente_id,
       ARRAY(SELECT u.nome FROM tarefas_responsaveis r JOIN usuarios u ON u.tenant_id = r.tenant_id AND u.id = r.usuario_id
             WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id ORDER BY u.nome)::text[] AS responsaveis
FROM alvo a
JOIN tarefas t ON t.tenant_id = @tenant_id AND t.id = a.id
LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
LEFT JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
ORDER BY a.caminho;

-- name: ComentariosRecentes :many
-- Os da tarefa e os das subtarefas dadas, do mais recente para o mais antigo, até @limite de cada lado: os das subtarefas não
-- tiram o lugar dos dela. n é a posição na ordem de todos e total conta o lado inteiro. titulo é o da tarefa que tem o comentário.
WITH c AS (
    SELECT id, tarefa_id, pai_id, autor_id, texto, criado_em, tarefa_id = @tarefa_id AS dela,
           row_number() OVER (ORDER BY criado_em, id) AS n,
           row_number() OVER (PARTITION BY tarefa_id = @tarefa_id ORDER BY criado_em DESC, id DESC) <= @limite::integer AS recente,
           count(*) OVER (PARTITION BY tarefa_id = @tarefa_id) AS total
    FROM tarefas_comentarios
    WHERE tenant_id = @tenant_id AND (tarefa_id = @tarefa_id OR tarefa_id = ANY(@subtarefas::uuid[])))
SELECT c.n::integer AS n, coalesce(p.n, 0)::integer AS resposta_de, coalesce(u.nome, '')::text AS autor, c.criado_em, c.texto,
       c.total::integer AS total, c.dela::boolean AS dela, t.descricao AS titulo
FROM c LEFT JOIN c p ON p.id = c.pai_id
JOIN tarefas t ON t.tenant_id = @tenant_id AND t.id = c.tarefa_id
LEFT JOIN usuarios u ON u.tenant_id = @tenant_id AND u.id = c.autor_id
WHERE c.recente
ORDER BY c.n DESC;

-- name: AnexosRecentes :many
SELECT nome, criado_em, (count(*) OVER ())::integer AS total FROM tarefas_anexos
WHERE tenant_id = @tenant_id AND tarefa_id = @tarefa_id ORDER BY criado_em DESC, id DESC LIMIT @limite;

-- name: HistoricoRecente :many
-- A mudança de pessoa sem autor é a passagem de status importada (ImportarPassagens): a fonte dela sai como clickup, que não diz quem.
SELECT h.campo, coalesce(h.antes::text, '')::text AS antes, coalesce(h.depois::text, '')::text AS depois, coalesce(u.nome, '')::text AS autor,
       (CASE WHEN h.fonte = 'pessoa' AND h.autor_id IS NULL THEN 'clickup' ELSE h.fonte END)::text AS fonte, h.em, (count(*) OVER ())::integer AS total
FROM tarefas_historico h LEFT JOIN usuarios u ON u.tenant_id = h.tenant_id AND u.id = h.autor_id
WHERE h.tenant_id = @tenant_id AND h.tarefa_id = @tarefa_id ORDER BY h.em DESC, h.id DESC LIMIT @limite;

-- name: TrechosDaTarefa :many
-- Trechos da versão ativa de fonte não arquivada, pela fonte e posição, com o arquivo do Drive mais recente da fonte
-- (drive_arquivos não é único por fonte); só as fontes que quem pede vê (spec 092, regra 1). Tabelas do conhecimento e
-- do drive, só leitura.
SELECT f.id::text AS fonte_id, f.nome, coalesce(d.arquivo_id, '')::text AS arquivo, coalesce(d.caminho, '')::text AS caminho,
       t.conteudo
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
LEFT JOIN LATERAL (SELECT a.arquivo_id, a.caminho FROM drive_arquivos a
                   WHERE a.tenant_id = f.tenant_id AND a.fonte_id = f.id ORDER BY a.modificado_em DESC LIMIT 1) d ON true
WHERE t.tenant_id = @tenant_id AND t.tarefa_id = @id_externo::text AND f.estado <> 'arquivada'
  AND (@direcao::boolean OR NOT f.restrita_direcao)
  AND (@direcao::boolean OR cardinality(f.areas) = 0 OR f.areas && @areas::text[])
  AND NOT coalesce(f.cliente_id = ANY(@clientes_travados::uuid[]), false)
ORDER BY f.nome, f.id, t.posicao;

-- name: TarefaTemTrecho :one
-- Diz se o acervo tem a tarefa em alguma fonte, sem o filtro de quem vê: separa a escondida da que não existe.
SELECT EXISTS (SELECT 1 FROM trechos_conhecimento t
               JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
               WHERE t.tenant_id = @tenant_id AND t.tarefa_id = @id_externo::text AND f.estado <> 'arquivada')::boolean AS existe;

-- name: TitulosImportados :many
-- A tarefa importada que ainda existe, por ID do ClickUp.
SELECT m.id_externo, t.id::text AS id, t.descricao AS titulo FROM importacoes_mapa m
JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
WHERE m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo = ANY(@ids_externos::text[]);

-- name: CabecalhosDasTarefas :many
-- Por tarefa e fonte, cada primeira linha distinta dos trechos ativos, com a primeira parte em que aparece e o título da
-- tarefa importada (nulo sem tarefa no NM).
SELECT t.tarefa_id::text AS tarefa, f.nome AS fonte, split_part(t.conteudo, E'\n', 1)::text AS linha,
       (min(t.posicao)::integer + 1)::integer AS parte, ta.descricao AS importado
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
LEFT JOIN importacoes_mapa m ON m.tenant_id = t.tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa'
    AND m.id_externo = t.tarefa_id
LEFT JOIN tarefas ta ON ta.tenant_id = m.tenant_id AND ta.id = m.id_interno
WHERE t.tenant_id = @tenant_id AND t.tarefa_id IS NOT NULL AND f.estado <> 'arquivada'
GROUP BY t.tarefa_id, f.nome, split_part(t.conteudo, E'\n', 1), ta.descricao
ORDER BY t.tarefa_id, f.nome, 4;

-- name: ContarTarefasDoAcervo :one
-- As tarefas distintas dos trechos ativos que batem (ou não) com uma tarefa importada no NM.
WITH ids AS (
    SELECT DISTINCT t.tarefa_id FROM trechos_conhecimento t
    JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
    WHERE t.tenant_id = @tenant_id AND t.tarefa_id IS NOT NULL AND f.estado <> 'arquivada')
SELECT (count(*) FILTER (WHERE ta.id IS NOT NULL))::integer AS ligadas, (count(*) FILTER (WHERE ta.id IS NULL))::integer AS soltas
FROM ids
LEFT JOIN importacoes_mapa m ON m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo = ids.tarefa_id
LEFT JOIN tarefas ta ON ta.tenant_id = m.tenant_id AND ta.id = m.id_interno;

-- name: ImportarPassagens :many
-- O histórico de status do ClickUp (spec 102, cenário 14): uma linha por passagem, com a data original, sem autor. depois é
-- o id do status no NM ou, se a lista não o tem mais, o nome dele; antes é a passagem anterior da tarefa. O id vem do
-- conteúdo e a mesma passagem lida com outros milissegundos é pulada: rodar de novo não duplica. Só entra na tarefa que o
-- importador gravou (tem base) e sem conflito aberto (cenário 10). Devolve os ids que entraram.
WITH novas AS (
    SELECT p.id, m.id_interno AS tarefa_id, to_jsonb(p.depois) AS depois, p.em
    FROM (SELECT unnest(@ids::uuid[]) AS id, unnest(@externos::text[]) AS externo, unnest(@depois::text[]) AS depois,
                 unnest(@ems::timestamptz[]) AS em) AS p
    JOIN importacoes_mapa m ON m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo = p.externo
    JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
    JOIN importacoes_bases b ON b.tenant_id = m.tenant_id AND b.fonte = m.fonte AND b.id_externo = m.id_externo
    WHERE NOT EXISTS (SELECT 1 FROM importacoes_conflitos c WHERE c.tenant_id = m.tenant_id AND c.fonte = m.fonte
        AND c.id_externo = m.id_externo AND c.resolvido_em IS NULL)
), todas AS (
    SELECT id, tarefa_id, depois, em, true AS nova FROM novas
    UNION ALL
    SELECT h.id, h.tarefa_id, h.depois, h.em, false FROM tarefas_historico h
    WHERE h.tenant_id = @tenant_id AND h.tarefa_id IN (SELECT tarefa_id FROM novas) AND h.campo = 'statusId'
      AND h.fonte = 'pessoa' AND h.autor_id IS NULL
), vizinhas AS (
    SELECT id, tarefa_id, depois, em, nova, lag(depois) OVER ordem AS antes, lead(depois) OVER ordem AS seguinte,
           lead(nova) OVER ordem AS seguinte_nova
    FROM todas WINDOW ordem AS (PARTITION BY tarefa_id ORDER BY em, nova, id)
)
INSERT INTO tarefas_historico (tenant_id, id, tarefa_id, campo, antes, depois, fonte, em)
SELECT @tenant_id, id, tarefa_id, 'statusId', antes, depois, 'pessoa', em FROM vizinhas
WHERE nova AND antes IS DISTINCT FROM depois AND (seguinte IS DISTINCT FROM depois OR seguinte_nova)
ON CONFLICT (tenant_id, id) DO NOTHING
RETURNING id;

-- name: TemPassagemImportada :one
-- Diz se alguma das tarefas tem passagem de status vinda do ClickUp: só a ImportarPassagens grava pessoa sem autor.
SELECT EXISTS (SELECT 1 FROM tarefas_historico
               WHERE tenant_id = @tenant_id AND tarefa_id = ANY(@tarefas::uuid[]) AND campo = 'statusId'
                 AND fonte = 'pessoa' AND autor_id IS NULL)::boolean AS tem;

-- Spec 115, item 14b: as tarefas no histórico de um cliente (tarefa/docliente).

-- name: FeitosDoCliente :many
-- A tarefa concluída, o comentário, o anexo e, do que pessoa, agente ou automação fez (spec 116, item 24), a mudança de status e o
-- item de checklist marcado, nas tarefas de um cliente. A de espaço privado que a pessoa não vê (055-A1) não entra na linha nem
-- no total. da_importacao é o que a importação gravou com a hora dela, sem a data de verdade: a do Markdown é a da criação;
-- a direta tem um histórico do sistema na mesma hora. A conclusão e a passagem de status com a data do ClickUp têm a fonte
-- clickup. providencia é o que pessoa, agente ou automação fez, no NM ou no ClickUp; até @teto de cada lado, para o último não
-- sumir atrás da importação. total conta todos. No empate de hora vale a ordem em que foi gravado: a tarefa que se repete
-- fecha e reabre na mesma transação.
WITH visiveis AS (
    SELECT t.id, t.descricao, t.status, t.criada_em, t.concluida_em, t.concluida_por,
           CASE WHEN t.origem = 'importacao' THEN regexp_replace(t.chave_origem, '^clickup:', '') ELSE '' END AS id_clickup,
           (t.origem = 'importacao' AND t.chave_origem LIKE 'clickup:%') AS do_markdown,
           (t.origem = 'importacao' AND t.chave_origem NOT LIKE 'clickup:%') AS direta
    FROM tarefas t
    WHERE t.tenant_id = @tenant_id AND t.cliente_id = @cliente_id
      AND (t.lista_id IS NULL OR @ve_privado::boolean
           OR NOT EXISTS (SELECT 1 FROM listas l
                          JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                          WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                            AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                            WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                              AND m.usuario_id = @usuario_id::uuid)))
), fatos AS (
    SELECT 'conclusao' AS tipo, v.id AS fato_id, v.id, v.id_clickup, v.descricao, ''::text AS texto, v.concluida_em AS em,
           coalesce(v.concluida_por, h.autor_id) AS autor_id,
           CASE WHEN v.concluida_por IS NOT NULL THEN 'pessoa' WHEN v.direta AND h.fonte = 'sistema' THEN 'clickup'
                ELSE coalesce(h.fonte, 'sistema') END AS fonte,
           (v.do_markdown AND v.concluida_em = v.criada_em
            OR v.direta AND EXISTS (SELECT 1 FROM tarefas_historico x WHERE x.tenant_id = @tenant_id AND x.tarefa_id = v.id
                                      AND x.em = v.concluida_em AND x.fonte = 'sistema')) AS da_importacao
    FROM visiveis v
    LEFT JOIN LATERAL (SELECT x.autor_id, x.fonte FROM tarefas_historico x
                       WHERE x.tenant_id = @tenant_id AND x.tarefa_id = v.id AND x.campo IN ('status', 'statusId')
                       ORDER BY x.em DESC, x.id DESC LIMIT 1) h ON true
    WHERE v.status = 'concluida' AND v.concluida_em IS NOT NULL
    UNION ALL
    SELECT 'comentario', c.id, v.id, v.id_clickup, v.descricao, c.texto, c.criado_em, c.autor_id, 'pessoa',
           (v.do_markdown AND c.criado_em = v.criada_em)
    FROM visiveis v
    JOIN tarefas_comentarios c ON c.tenant_id = @tenant_id AND c.tarefa_id = v.id
    UNION ALL
    -- a troca grava status e statusId na mesma hora: fica o statusId, que tem o nome; a que concluiu já é o fato de cima. Pessoa
    -- sem autor é a passagem do ClickUp (ImportarPassagens): traz o nome que a lista não tem mais, e a primeira é só a criação
    SELECT 'status', h.id, v.id, v.id_clickup, v.descricao,
           CASE WHEN h.campo = 'status' THEN h.depois #>> '{}' WHEN s.nome IS NOT NULL THEN s.nome
                WHEN h.fonte = 'pessoa' AND h.autor_id IS NULL THEN h.depois #>> '{}' ELSE 'status removido' END,
           h.em, h.autor_id, CASE WHEN h.fonte = 'pessoa' AND h.autor_id IS NULL THEN 'clickup' ELSE h.fonte END, false
    FROM visiveis v
    JOIN tarefas_historico h ON h.tenant_id = @tenant_id AND h.tarefa_id = v.id
    LEFT JOIN status_tarefa s ON s.tenant_id = @tenant_id AND s.id::text = h.depois #>> '{}'
    WHERE h.campo IN ('status', 'statusId') AND h.fonte <> 'sistema' AND h.depois IS NOT NULL
      AND h.em IS DISTINCT FROM v.concluida_em
      AND (h.fonte <> 'pessoa' OR h.autor_id IS NOT NULL OR h.antes IS NOT NULL)
      AND (h.campo = 'statusId'
           OR NOT EXISTS (SELECT 1 FROM tarefas_historico g
                          WHERE g.tenant_id = @tenant_id AND g.tarefa_id = v.id AND g.em = h.em AND g.fonte = h.fonte
                            AND g.campo = 'statusId' AND g.depois IS NOT NULL))
    UNION ALL
    SELECT 'item', i.id, v.id, v.id_clickup, v.descricao, concat_ws(': ', k.nome, p.texto, i.texto), i.feito_em, i.feito_por, 'pessoa', false
    FROM visiveis v
    JOIN checklists k ON k.tenant_id = @tenant_id AND k.tarefa_id = v.id
    JOIN checklist_itens i ON i.tenant_id = @tenant_id AND i.checklist_id = k.id
    LEFT JOIN checklist_itens p ON p.tenant_id = @tenant_id AND p.id = i.pai_id
    WHERE i.feito_em IS NOT NULL AND i.feito_por IS NOT NULL
    UNION ALL
    -- sem quem enviou, quem gravou foi a importação ou o formulário (a regra da TarefasAbertasComResponsaveis)
    SELECT 'anexo', a.id, v.id, v.id_clickup, v.descricao, a.nome, a.criado_em, a.enviado_por,
           CASE WHEN a.enviado_por IS NULL THEN 'sistema' ELSE 'pessoa' END, (a.enviado_por IS NULL AND v.id_clickup <> '')
    FROM visiveis v
    JOIN tarefas_anexos a ON a.tenant_id = @tenant_id AND a.tarefa_id = v.id
), marcados AS (
    SELECT f.*, (f.fonte <> 'sistema' AND NOT f.da_importacao)::boolean AS providencia FROM fatos f
)
SELECT x.tipo::text AS tipo, x.id, x.id_clickup::text AS id_clickup, x.descricao, x.texto::text AS texto,
       x.em::timestamptz AS em, x.fonte::text AS fonte, x.da_importacao::boolean AS da_importacao, x.providencia,
       coalesce(u.nome, '')::text AS quem, x.total
FROM (SELECT m.*, count(*) OVER ()::integer AS total,
             row_number() OVER (PARTITION BY m.providencia ORDER BY m.em DESC, m.fato_id DESC) AS ordem
      FROM marcados m) x
LEFT JOIN usuarios u ON u.tenant_id = @tenant_id AND u.id = x.autor_id
WHERE x.ordem <= @teto::integer
ORDER BY x.em DESC, x.fato_id DESC;

-- name: MidiasDosAnexosDoCliente :many
-- Spec 116, item 36: os arquivos que a FeitosDoCliente conta como anexo, para a pasta, que recebe os mesmos, não os contar de novo.
SELECT a.midia_id
FROM tarefas t
JOIN tarefas_anexos a ON a.tenant_id = t.tenant_id AND a.tarefa_id = t.id
WHERE t.tenant_id = @tenant_id AND t.cliente_id = @cliente_id
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)));

-- name: TarefasSemClienteQueCitam :many
-- Spec 116, item 25: as tarefas sem cliente ligado que trazem o nome no título ou na descrição, a mais nova primeiro, com o
-- total. padrao é a expressão do nome completo (docliente.padraoDoNome). A de espaço privado que a pessoa não vê (055-A1)
-- não entra na linha nem no total.
SELECT t.id, t.descricao AS titulo,
       (coalesce(s.nome, t.status) || CASE WHEN t.arquivada_em IS NULL THEN '' ELSE ' (arquivada)' END)::text AS status,
       ARRAY(SELECT u.nome || CASE WHEN u.ativo THEN '' ELSE ' (saiu do escritório)' END FROM usuarios u
             WHERE u.tenant_id = t.tenant_id
               AND (u.id = t.responsavel_id OR u.id IN (SELECT r.usuario_id FROM tarefas_responsaveis r
                                                        WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id))
             ORDER BY u.nome)::text[] AS responsaveis,
       count(*) OVER ()::integer AS total
FROM tarefas t
LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
WHERE t.tenant_id = @tenant_id AND t.cliente_id IS NULL
  AND (t.descricao || E'\n' || coalesce(
           (SELECT string_agg(b ->> 'texto', E'\n')
            FROM jsonb_array_elements(CASE WHEN jsonb_typeof(t.descricao_rica -> 'blocos') = 'array'
                                           THEN t.descricao_rica -> 'blocos' ELSE '[]'::jsonb END) AS b), '')) ~* @padrao::text
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
ORDER BY t.criada_em DESC, t.id DESC
LIMIT @teto;

-- name: ComplementoDasAbertas :many
-- O ID do ClickUp e o nome dos responsáveis (o principal e os outros) das tarefas pedidas; quem saiu do escritório vem marcado, como
-- na pasta (controladoria, PastaDoDossie; spec 116, item 34).
SELECT t.id,
       (CASE WHEN t.origem = 'importacao' THEN regexp_replace(t.chave_origem, '^clickup:', '') ELSE '' END)::text AS id_clickup,
       ARRAY(SELECT u.nome || CASE WHEN u.ativo THEN '' ELSE ' (saiu do escritório)' END FROM usuarios u
             WHERE u.tenant_id = t.tenant_id
               AND (u.id = t.responsavel_id OR u.id IN (SELECT r.usuario_id FROM tarefas_responsaveis r
                                                        WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id))
             ORDER BY u.nome)::text[] AS responsaveis
FROM tarefas t
WHERE t.tenant_id = @tenant_id AND t.id = ANY(@ids::uuid[]);

-- name: IDClickUpDaTarefa :one
-- O ID do ClickUp da tarefa do NM, pelos dois caminhos da TarefasImportadasPorID; vazio na que nasceu no NM.
SELECT coalesce(
    (SELECT min(m.id_externo) FROM importacoes_mapa m
     WHERE m.tenant_id = @tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_interno = @id),
    (SELECT substr(t.chave_origem, length('clickup:') + 1) FROM tarefas t
     WHERE t.tenant_id = @tenant_id AND t.id = @id AND t.origem = 'importacao' AND t.chave_origem LIKE 'clickup:%'),
    '')::text AS id_externo;

-- name: NomesDoHistorico :many
-- Spec 115, item 14c: o nome do que o histórico da tarefa guarda só pelo id (status, lista, tipo, tag, anexo, tarefa e
-- campo personalizado), numa ida só. O que não volta foi apagado ou é de outro tenant. tipo e config só vêm no campo.
SELECT s.id, s.nome, ''::text AS tipo, '{}'::jsonb AS config
FROM status_tarefa s WHERE s.tenant_id = @tenant_id AND s.id = ANY(@ids::uuid[])
UNION ALL
SELECT l.id, l.nome, '', '{}' FROM listas l WHERE l.tenant_id = @tenant_id AND l.id = ANY(@ids::uuid[]) AND l.apagado_em IS NULL
UNION ALL
SELECT p.id, p.nome, '', '{}' FROM tipos_tarefa p WHERE p.tenant_id = @tenant_id AND p.id = ANY(@ids::uuid[])
UNION ALL
SELECT g.id, g.nome, '', '{}' FROM tags_tarefa g WHERE g.tenant_id = @tenant_id AND g.id = ANY(@ids::uuid[])
UNION ALL
SELECT a.id, a.nome, '', '{}' FROM tarefas_anexos a WHERE a.tenant_id = @tenant_id AND a.id = ANY(@ids::uuid[])
UNION ALL
SELECT t.id, t.descricao, '', '{}' FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.id = ANY(@ids::uuid[])
UNION ALL
SELECT c.id, c.nome, c.tipo, c.config FROM campos c
WHERE c.tenant_id = @tenant_id AND c.id = ANY(@ids::uuid[]) AND c.apagado_em IS NULL;

-- name: TarefasConcluidasComResponsaveis :many
-- Spec 115, seção C: as concluídas do escritório, a mais nova primeiro, com a pasta do cliente, quem concluiu (nulo na
-- importada) e todos os responsáveis. A arquivada vem, porque foi feita; a de espaço privado, só para membros ou quem vê
-- todos (055-A1).
SELECT t.id, t.descricao, t.concluida_em, t.concluida_por, t.cliente_id, c.nome AS cliente_nome,
       ARRAY(SELECT x.u FROM (SELECT t.responsavel_id AS u
                              UNION SELECT r.usuario_id FROM tarefas_responsaveis r
                                    WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id) x
             WHERE x.u IS NOT NULL ORDER BY x.u)::uuid[] AS responsaveis
FROM tarefas t
LEFT JOIN clientes c ON c.tenant_id = t.tenant_id AND c.id = t.cliente_id
WHERE t.tenant_id = @tenant_id AND t.status = 'concluida'
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
ORDER BY t.concluida_em DESC, t.id;

-- Spec 116, itens 10 a 12: a demanda inteira (tarefa/importada) e o que falta fazer nas de um cliente (tarefa/docliente).

-- name: SubtarefasDaTarefa :many
-- As subtarefas de todos os níveis, em ordem de árvore, as irmãs na ordem da tela. A que a pessoa não vê (de espaço privado,
-- 055-A1, ou de cliente em travados) sai com tudo o que está embaixo dela: o buraco no meio da árvore a denunciaria. O caminho
-- corta o ciclo. A conclusão com a hora da importação não é a do fato e sai nula.
WITH RECURSIVE arvore AS (
    SELECT t.id, 0 AS nivel, ARRAY[t.id] AS caminho, ARRAY[ROW(t.ordem, t.criada_em, t.id)] AS posicao
    FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.id = @tarefa_id
    UNION ALL
    SELECT t.id, a.nivel + 1, a.caminho || t.id, a.posicao || ROW(t.ordem, t.criada_em, t.id)
    FROM arvore a JOIN tarefas t ON t.tarefa_pai_id = a.id
    WHERE t.tenant_id = @tenant_id AND t.id <> ALL(a.caminho) AND (t.cliente_id = ANY(@travados::uuid[])) IS NOT TRUE
      AND (t.lista_id IS NULL OR @ve_privado::boolean
           OR NOT EXISTS (SELECT 1 FROM listas l
                          JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                          WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                            AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                            WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                              AND m.usuario_id = @usuario_id::uuid)))
)
SELECT t.id, a.nivel::integer AS nivel, t.descricao AS titulo, coalesce(s.nome, t.status)::text AS status, t.prazo,
       (t.status = 'concluida')::boolean AS concluida, (t.arquivada_em IS NOT NULL)::boolean AS arquivada,
       (CASE WHEN t.origem = 'importacao' AND t.concluida_em = t.criada_em THEN NULL ELSE t.concluida_em END)::timestamptz AS concluida_em,
       ARRAY(SELECT u.nome || CASE WHEN u.ativo THEN '' ELSE ' (saiu do escritório)' END FROM usuarios u
             WHERE u.tenant_id = t.tenant_id
               AND (u.id = t.responsavel_id OR u.id IN (SELECT r.usuario_id FROM tarefas_responsaveis r
                                                        WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id))
             ORDER BY u.nome)::text[] AS responsaveis
FROM arvore a
JOIN tarefas t ON t.tenant_id = @tenant_id AND t.id = a.id
LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
WHERE a.nivel > 0
ORDER BY a.posicao;

-- name: LigadasDaTarefa :many
-- A tarefa de cima (acima) e as dependências e relações, só as que a pessoa vê (a mesma regra das subtarefas).
SELECT x.relacao::text AS relacao, t.id, t.descricao AS titulo, coalesce(s.nome, t.status)::text AS status
FROM (SELECT 'acima' AS relacao, f.tarefa_pai_id AS id FROM tarefas f WHERE f.tenant_id = @tenant_id AND f.id = @tarefa_id
      UNION ALL
      SELECT 'espera por', d.espera_por_id FROM tarefas_dependencias d WHERE d.tenant_id = @tenant_id AND d.tarefa_id = @tarefa_id
      UNION ALL
      SELECT 'bloqueia', d.tarefa_id FROM tarefas_dependencias d WHERE d.tenant_id = @tenant_id AND d.espera_por_id = @tarefa_id
      UNION ALL
      SELECT 'ligada a', CASE WHEN r.tarefa_a_id = @tarefa_id THEN r.tarefa_b_id ELSE r.tarefa_a_id END
      FROM tarefas_relacoes r WHERE r.tenant_id = @tenant_id AND (r.tarefa_a_id = @tarefa_id OR r.tarefa_b_id = @tarefa_id)) x
JOIN tarefas t ON t.tenant_id = @tenant_id AND t.id = x.id
LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
WHERE (t.cliente_id = ANY(@travados::uuid[])) IS NOT TRUE
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
ORDER BY x.relacao, t.prazo ASC NULLS LAST, t.id;

-- name: DatasDaTarefa :one
-- da_importacao é a tarefa em que criada_em é a hora em que ela entrou no NM: a importação do Markdown nunca teve a data do
-- ClickUp, e a do ClickNM grava o histórico (fonte sistema) na mesma hora quando não a teve.
SELECT t.criada_em, t.inicio, t.concluida_em,
       (t.origem = 'importacao'
        AND (t.chave_origem LIKE 'clickup:%'
             OR EXISTS (SELECT 1 FROM tarefas_historico h WHERE h.tenant_id = t.tenant_id AND h.tarefa_id = t.id
                        AND h.fonte = 'sistema' AND h.em = t.criada_em)))::boolean AS da_importacao
FROM tarefas t WHERE t.tenant_id = @tenant_id AND t.id = @id;

-- name: TarefasDosClientes :many
-- Das tarefas dadas, as que são de um dos clientes.
SELECT id FROM tarefas WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) AND cliente_id = ANY(@clientes::uuid[]);

-- name: ItensAbertosDoCliente :many
-- Os itens de checklist por fazer das tarefas abertas (a regra da TarefasAbertasComResponsaveis) de um cliente ou, com cliente_id
-- nulo, de todas, também as sem cliente (spec 116, item 21); a tarefa mais antiga primeiro e o item de dentro logo abaixo do de
-- cima. A tarefa de espaço privado que a pessoa não vê (055-A1) e a de cliente em travados não entram nem no total.
SELECT t.id AS tarefa_id, t.descricao AS tarefa, c.nome AS checklist, coalesce(p.texto, '')::text AS dentro_de, i.texto,
       coalesce(u.nome || CASE WHEN u.ativo THEN '' ELSE ' (saiu do escritório)' END, '')::text AS responsavel,
       (count(*) OVER ())::integer AS total,
       t.criada_em, t.cliente_id, coalesce(cl.nome, '')::text AS cliente_nome,
       ARRAY(SELECT x.u FROM (SELECT t.responsavel_id AS u
                              UNION SELECT r.usuario_id FROM tarefas_responsaveis r
                                    WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id) x
             WHERE x.u IS NOT NULL)::uuid[] AS responsaveis
FROM tarefas t
JOIN checklists c ON c.tenant_id = t.tenant_id AND c.tarefa_id = t.id
JOIN checklist_itens i ON i.tenant_id = c.tenant_id AND i.checklist_id = c.id AND i.feito_em IS NULL
LEFT JOIN checklist_itens p ON p.tenant_id = i.tenant_id AND p.id = i.pai_id
LEFT JOIN usuarios u ON u.tenant_id = i.tenant_id AND u.id = i.responsavel_id
LEFT JOIN clientes cl ON cl.tenant_id = t.tenant_id AND cl.id = t.cliente_id
WHERE t.tenant_id = @tenant_id AND (sqlc.narg(cliente_id)::uuid IS NULL OR t.cliente_id = sqlc.narg(cliente_id)::uuid)
  AND t.status <> 'concluida' AND t.arquivada_em IS NULL AND (t.cliente_id = ANY(@travados::uuid[])) IS NOT TRUE
  AND (t.lista_id IS NULL OR @ve_privado::boolean
       OR NOT EXISTS (SELECT 1 FROM listas l
                      JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
                      WHERE l.tenant_id = t.tenant_id AND l.id = t.lista_id AND e.privado
                        AND NOT EXISTS (SELECT 1 FROM espacos_membros m
                                        WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id
                                          AND m.usuario_id = @usuario_id::uuid)))
ORDER BY t.criada_em, t.id, c.ordem, c.id, coalesce(p.ordem, i.ordem), coalesce(p.id, i.id), p.id NULLS FIRST, i.ordem, i.id
LIMIT @teto;
