-- name: Garantir :one
INSERT INTO contatos (tenant_id, canal, id_externo, nome)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id, canal, id_externo)
    DO UPDATE SET nome = CASE WHEN EXCLUDED.nome <> '' THEN EXCLUDED.nome ELSE contatos.nome END
RETURNING id;

-- name: BuscarPorNome :many
-- O texto chega com % e _ já escapados pelo chamador.
SELECT id, nome, canal FROM contatos
WHERE tenant_id = sqlc.arg(tenant_id) AND nome ILIKE '%' || sqlc.arg(busca)::text || '%'
ORDER BY nome, id
LIMIT 10;

-- name: NomesPorIds :many
SELECT id, nome FROM contatos WHERE tenant_id = sqlc.arg(tenant_id) AND id = ANY(sqlc.arg(ids)::uuid[]);
