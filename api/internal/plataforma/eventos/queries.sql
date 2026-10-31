-- name: PublicarEvento :one
-- Sem linha (pgx.ErrNoRows) = evento repetido: o UNIQUE (tenant_id, nome, chave) já tem o fato.
INSERT INTO eventos (tenant_id, nome, chave, dados)
VALUES (@tenant_id, @nome, @chave, @dados)
ON CONFLICT (tenant_id, nome, chave) DO NOTHING
RETURNING id, criado_em;

-- name: BuscarEvento :one
SELECT tenant_id, id, nome, chave, dados, criado_em, distribuido_em
FROM eventos
WHERE tenant_id = @tenant_id AND id = @id;

-- name: MarcarDistribuido :execrows
UPDATE eventos SET distribuido_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND distribuido_em IS NULL;

-- name: ApagarDistribuidosAntes :execrows
-- Exceção ao filtro de tenant: limpeza do job eventos.limpar, para todos os tenants; não devolve dado.
DELETE FROM eventos
WHERE (tenant_id, id) IN (
    SELECT v.tenant_id, v.id FROM eventos v
    WHERE v.criado_em < @corte AND v.distribuido_em IS NOT NULL
    ORDER BY v.criado_em
    LIMIT @limite
);
