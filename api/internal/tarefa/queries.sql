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
-- Espaço privado só para membros ou quem vê todos (admin e gestor, decidido no Go).
SELECT e.id, e.nome, e.cor, e.icone, e.privado, e.padrao, e.ordem,
       coalesce((SELECT array_agg(m.usuario_id ORDER BY m.usuario_id) FROM espacos_membros m
                 WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id), '{}')::uuid[] AS membros
FROM espacos e
WHERE e.tenant_id = @tenant_id
  AND (NOT e.privado OR @ve_todos::boolean
       OR EXISTS (SELECT 1 FROM espacos_membros m
                  WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id))
ORDER BY e.ordem, e.id;

-- name: ListarPastasDosEspacos :many
SELECT id, espaco_id, nome, cor, ordem, status_proprios
FROM pastas
WHERE tenant_id = @tenant_id AND espaco_id = ANY(@espaco_ids::uuid[])
ORDER BY espaco_id, ordem, id;

-- name: ListarListasDosEspacos :many
-- abertas: tarefas não concluídas da lista.
SELECT l.id, l.espaco_id, l.pasta_id, l.nome, l.cor, l.ordem, l.status_proprios, l.entrada,
       coalesce(a.abertas, 0)::bigint AS abertas
FROM listas l
LEFT JOIN (SELECT t.lista_id, count(*) AS abertas FROM tarefas t
           WHERE t.tenant_id = @tenant_id AND t.status <> 'concluida' AND t.lista_id IS NOT NULL
           GROUP BY t.lista_id) a ON a.lista_id = l.id
WHERE l.tenant_id = @tenant_id AND l.espaco_id = ANY(@espaco_ids::uuid[])
ORDER BY l.espaco_id, l.pasta_id NULLS FIRST, l.ordem, l.id;

-- name: BuscarEspaco :one
-- membro: o usuário dado é membro (para o 404 do espaço privado).
SELECT e.id, e.nome, e.cor, e.icone, e.privado, e.padrao, e.ordem,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id)::boolean AS membro
FROM espacos e
WHERE e.tenant_id = @tenant_id AND e.id = @id;

-- name: BuscarPasta :one
SELECT p.id, p.espaco_id, p.nome, p.cor, p.ordem, p.status_proprios, e.privado AS espaco_privado,
       EXISTS (SELECT 1 FROM espacos_membros m
               WHERE m.tenant_id = p.tenant_id AND m.espaco_id = p.espaco_id AND m.usuario_id = @usuario_id)::boolean AS membro
FROM pastas p
JOIN espacos e ON e.tenant_id = p.tenant_id AND e.id = p.espaco_id
WHERE p.tenant_id = @tenant_id AND p.id = @id;

-- name: BuscarLista :one
-- pasta_propria: a pasta da lista tem status próprios (falso sem pasta).
SELECT l.id, l.espaco_id, l.pasta_id, l.nome, l.cor, l.ordem, l.status_proprios, l.entrada,
       coalesce(p.status_proprios, false)::boolean AS pasta_propria, e.privado AS espaco_privado,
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
SELECT id, nome, cor, grupo, ordem
FROM status_tarefa
WHERE tenant_id = @tenant_id AND dono = @dono
ORDER BY ordem, id;

-- name: StatusEmVigorDaLista :many
SELECT s.id, s.nome, s.cor, s.grupo, s.ordem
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
INSERT INTO status_tarefa (tenant_id, id, espaco_id, pasta_id, lista_id, modelo_id, nome, cor, grupo, ordem)
SELECT @tenant_id, coalesce(s.id, uuidv7()), sqlc.narg(espaco_id), sqlc.narg(pasta_id), sqlc.narg(lista_id),
       sqlc.narg(modelo_id), s.nome, s.cor, s.grupo, s.ordem
FROM (SELECT unnest(@ids::uuid[]) AS id, unnest(@nomes::text[]) AS nome, unnest(@cores::text[]) AS cor,
             unnest(@grupos::text[]) AS grupo, unnest(@ordens::int[]) AS ordem) AS s
ON CONFLICT (tenant_id, id) DO UPDATE SET
    nome = EXCLUDED.nome, cor = EXCLUDED.cor, grupo = EXCLUDED.grupo, ordem = EXCLUDED.ordem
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
SELECT m.id AS modelo_id, m.nome AS modelo_nome, m.de_fabrica, s.id, s.nome, s.cor, s.grupo, s.ordem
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
-- Página de 200 (limite do Go) da lista: só os status dados, na ordem em que vêm (a dos status em vigor).
SELECT t.*, r.nome AS responsavel_nome, c.nome AS concluida_por_nome,
       (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')::boolean AS fatal
FROM tarefas t
LEFT JOIN usuarios r ON r.tenant_id = t.tenant_id AND r.id = t.responsavel_id
LEFT JOIN usuarios c ON c.tenant_id = t.tenant_id AND c.id = t.concluida_por
WHERE t.tenant_id = @tenant_id AND t.lista_id = @lista_id AND t.status_id = ANY(@status_ids::uuid[])
ORDER BY array_position(@status_ids::uuid[], t.status_id), t.prazo ASC NULLS LAST, t.criada_em DESC, t.id
LIMIT @limite OFFSET @deslocamento;

-- name: ContarTarefasDaLista :many
-- Total por status da lista (o cabeçalho de cada grupo).
SELECT status_id::uuid AS status_id, count(*) AS total
FROM tarefas
WHERE tenant_id = @tenant_id AND lista_id = @lista_id AND status_id IS NOT NULL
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
