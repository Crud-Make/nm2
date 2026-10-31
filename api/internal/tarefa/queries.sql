-- Spec 045-A. Todas filtram tenant_id. fatal (cenário 3): não concluída e prazo até 48 h à frente ou vencido; prazo é
-- timestamptz, então a comparação com now() vale em qualquer fuso, inclusive São Paulo.

-- name: CriarTarefa :one
-- Cenários 6 e 17: a mesma (origem, chave_origem) devolve a tarefa existente. O DO UPDATE sem mudança existe só para o
-- RETURNING trazer a linha; criada (xmax = 0) separa a nova da repetição (só a nova publica tarefa.criada.v1).
INSERT INTO tarefas (tenant_id, descricao, responsavel_id, prioridade, prazo, precisa_ajuda, cliente_id, processo_id,
                     audiencia_id, movimentacao_id, origem, motivo, chave_origem, criada_por)
VALUES (@tenant_id, @descricao, sqlc.narg(responsavel_id), @prioridade, sqlc.narg(prazo), @precisa_ajuda,
        sqlc.narg(cliente_id), sqlc.narg(processo_id), sqlc.narg(audiencia_id), sqlc.narg(movimentacao_id), @origem,
        sqlc.narg(motivo), sqlc.narg(chave_origem), sqlc.narg(criada_por))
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
       OR sqlc.narg(fatal) = (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours'));

-- name: EditarTarefa :one
-- Campo nulo = não muda. Responsável e prazo aceitam null explícito: mudar_* = true grava o valor, mesmo nulo.
-- responsavel_anterior vem da linha travada (FOR UPDATE) para o caso de uso decidir o tarefa.atribuida.v1.
UPDATE tarefas t SET
    descricao      = coalesce(sqlc.narg(descricao), t.descricao),
    prioridade     = coalesce(sqlc.narg(prioridade), t.prioridade),
    precisa_ajuda  = coalesce(sqlc.narg(precisa_ajuda), t.precisa_ajuda),
    responsavel_id = CASE WHEN @mudar_responsavel::boolean THEN sqlc.narg(responsavel_id) ELSE t.responsavel_id END,
    prazo          = CASE WHEN @mudar_prazo::boolean THEN sqlc.narg(prazo) ELSE t.prazo END,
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
