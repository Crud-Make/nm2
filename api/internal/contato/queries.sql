-- name: Garantir :one
INSERT INTO contatos (tenant_id, canal, id_externo, nome)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id, canal, id_externo)
    DO UPDATE SET nome = CASE WHEN EXCLUDED.nome <> '' THEN EXCLUDED.nome ELSE contatos.nome END
RETURNING id;
