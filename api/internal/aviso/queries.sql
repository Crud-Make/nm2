-- name: AbrirAviso :execrows
-- Aviso igual já aberto (mesmo tenant, tipo e ref_id) não duplica: 0 linhas.
INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id)
VALUES (@tenant_id, @tipo, @gravidade, @titulo, @corpo, sqlc.narg(ref_tipo), sqlc.narg(ref_id))
ON CONFLICT (tenant_id, tipo, ref_id) WHERE status = 'aberto' DO NOTHING;

-- name: ResolverAvisoPorRef :execrows
-- Resolução automática pelo produtor: sem usuário.
UPDATE avisos SET status = 'resolvido', resolvido_em = now()
WHERE tenant_id = @tenant_id AND tipo = @tipo AND ref_id IS NOT DISTINCT FROM sqlc.narg(ref_id) AND status = 'aberto';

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

-- name: ResolverTodos :execrows
UPDATE avisos SET status = 'resolvido', resolvido_em = now(), resolvido_por = @usuario_id
WHERE tenant_id = @tenant_id AND status = 'aberto';

-- name: BuscarAviso :one
SELECT * FROM avisos WHERE tenant_id = @tenant_id AND id = @id;

-- name: AbrirAvisos :execrows
-- Lote do produtor numa ida ao banco; repetido (no lote ou já aberto) não duplica.
INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id)
SELECT unnest(@tenant_ids::uuid[]), unnest(@tipos::text[]), unnest(@gravidades::text[]), unnest(@titulos::text[]),
    unnest(@corpos::text[]), nullif(unnest(@ref_tipos::text[]), ''), unnest(@ref_ids::uuid[])
ON CONFLICT (tenant_id, tipo, ref_id) WHERE status = 'aberto' DO NOTHING;

-- name: ResolverAvisosPorRefs :execrows
-- Resolução automática em lote pelo produtor: sem usuário.
UPDATE avisos SET status = 'resolvido', resolvido_em = now()
WHERE tenant_id = @tenant_id AND tipo = @tipo AND ref_id = ANY(@ref_ids::uuid[]) AND status = 'aberto';
