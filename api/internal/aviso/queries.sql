-- name: AbrirAviso :execrows
-- Aviso igual já aberto (mesmo tenant, tipo e ref_id) não duplica: 0 linhas.
INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id)
VALUES (@tenant_id, @tipo, @gravidade, @titulo, @corpo, sqlc.narg(ref_tipo), sqlc.narg(ref_id))
ON CONFLICT (tenant_id, tipo, ref_id) WHERE status = 'aberto' DO NOTHING;

-- name: ResolverAvisoPorRef :many
-- Resolução automática pelo produtor: sem usuário.
UPDATE avisos SET status = 'resolvido', resolvido_em = now()
WHERE tenant_id = @tenant_id AND tipo = @tipo AND ref_id IS NOT DISTINCT FROM sqlc.narg(ref_id) AND status = 'aberto'
RETURNING tenant_id, id, resolvido_em;

-- name: ResolverOutroPorRef :many
-- Troca: resolve o aberto de mesmo tipo e ref com outro título, para o índice único não engolir o novo.
UPDATE avisos SET status = 'resolvido', resolvido_em = now()
WHERE tenant_id = @tenant_id AND tipo = @tipo AND ref_id IS NOT DISTINCT FROM sqlc.narg(ref_id) AND status = 'aberto'
  AND titulo <> @titulo
RETURNING tenant_id, id, resolvido_em;

-- name: ListarAbertosPorGravidade :many
SELECT * FROM avisos
WHERE tenant_id = @tenant_id AND gravidade = @gravidade AND status = 'aberto'
ORDER BY criado_em DESC
LIMIT @limite::bigint;

-- name: ListarResolvidos :many
SELECT * FROM avisos
WHERE tenant_id = @tenant_id AND status = 'resolvido'
ORDER BY resolvido_em DESC, criado_em DESC
LIMIT @limite::bigint;

-- name: ContarAbertos :one
SELECT count(*) FROM avisos WHERE tenant_id = @tenant_id AND status = 'aberto';

-- name: MudarStatus :one
-- Resolver grava quando e quem; reabrir limpa. Mesmo status: 0 linhas, nada regravado (decisão 003). Reabrir com outro igual aberto viola uq_avisos_aberto (23505).
UPDATE avisos SET
    status        = @status,
    resolvido_em  = CASE WHEN @status = 'resolvido' THEN now() END,
    resolvido_por = CASE WHEN @status = 'resolvido' THEN sqlc.narg(usuario_id)::uuid END
WHERE tenant_id = @tenant_id AND id = @id AND status <> @status
RETURNING *;

-- name: ResolverTodos :many
UPDATE avisos SET status = 'resolvido', resolvido_em = now(), resolvido_por = @usuario_id
WHERE tenant_id = @tenant_id AND status = 'aberto'
RETURNING tenant_id, id, resolvido_em;

-- name: BuscarAviso :one
SELECT * FROM avisos WHERE tenant_id = @tenant_id AND id = @id;

-- name: AbrirAvisos :execrows
-- Lote do produtor numa ida ao banco; repetido (no lote ou já aberto) não duplica.
INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id)
SELECT unnest(@tenant_ids::uuid[]), unnest(@tipos::text[]), unnest(@gravidades::text[]), unnest(@titulos::text[]),
    unnest(@corpos::text[]), nullif(unnest(@ref_tipos::text[]), ''), unnest(@ref_ids::uuid[])
ON CONFLICT (tenant_id, tipo, ref_id) WHERE status = 'aberto' DO NOTHING;

-- name: ResolverAvisosPorRefs :many
-- Resolução automática em lote pelo produtor: sem usuário.
UPDATE avisos SET status = 'resolvido', resolvido_em = now()
WHERE tenant_id = @tenant_id AND tipo = @tipo AND ref_id = ANY(@ref_ids::uuid[]) AND status = 'aberto'
RETURNING tenant_id, id, resolvido_em;

-- name: AbrirAvisoEspacado :execrows
-- Como AbrirAviso, mas só se nenhum igual (aberto ou resolvido) nasceu dentro do intervalo.
INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id)
SELECT @tenant_id, @tipo, @gravidade, @titulo, @corpo, sqlc.narg(ref_tipo), sqlc.narg(ref_id)
WHERE NOT EXISTS (SELECT 1 FROM avisos a
                  WHERE a.tenant_id = @tenant_id AND a.tipo = @tipo AND a.ref_id IS NOT DISTINCT FROM sqlc.narg(ref_id)
                    AND a.criado_em > now() - @intervalo::interval)
ON CONFLICT (tenant_id, tipo, ref_id) WHERE status = 'aberto' DO NOTHING;

-- name: ResolverOutrosPorRefs :many
-- Troca em lote: resolve o aberto de mesmo (tenant, tipo, ref) com outro título, para o índice único não engolir o novo.
UPDATE avisos a SET status = 'resolvido', resolvido_em = now()
FROM (SELECT unnest(@tenant_ids::uuid[]) AS tenant_id, unnest(@ref_ids::uuid[]) AS ref_id, unnest(@titulos::text[]) AS titulo) n
WHERE a.tenant_id = n.tenant_id AND a.ref_id = n.ref_id AND a.tipo = @tipo AND a.status = 'aberto' AND a.titulo <> n.titulo
RETURNING a.tenant_id, a.id, a.resolvido_em;

-- name: TarefasVisiveis :many
-- Espaço privado (055-A1): das tarefas dadas, as que existem e a pessoa vê (sem lista, de espaço aberto ou de que ela é
-- membro); gestor e admin nem perguntam (decidido no Go).
SELECT t.id FROM tarefas t
LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
LEFT JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
WHERE t.tenant_id = @tenant_id AND t.id = ANY(@ids::uuid[])
  AND (e.privado IS NOT TRUE OR EXISTS (SELECT 1 FROM espacos_membros m
      WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = @usuario_id));
