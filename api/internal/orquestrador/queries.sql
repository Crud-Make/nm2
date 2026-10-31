-- name: CriarProposta :one
-- Mesmo fato já aberto, aprovado ou recusado para a regra (uq_propostas_fato): nenhuma linha (pgx.ErrNoRows), cenários 6 e 11.
INSERT INTO propostas (tenant_id, regra, fato_id, cliente_id, conversa_id, ferramenta, motivo)
VALUES (@tenant_id, @regra, @fato_id, @cliente_id, sqlc.narg(conversa_id), @ferramenta, @motivo)
ON CONFLICT DO NOTHING
RETURNING *;

-- name: ListarPropostas :many
-- decidida_por_nome alimenta o Responsavel do contrato; vazio quando ninguém decidiu ou o usuário foi apagado.
SELECT sqlc.embed(p), coalesce(u.nome, '')::text AS decidida_por_nome
FROM propostas p
LEFT JOIN usuarios u ON u.tenant_id = p.tenant_id AND u.id = p.decidida_por
WHERE p.tenant_id = @tenant_id AND p.status = @status
  AND (sqlc.narg(conversa_id)::uuid IS NULL OR p.conversa_id = sqlc.narg(conversa_id))
ORDER BY p.criada_em DESC, p.id DESC
LIMIT 50;

-- name: BuscarProposta :one
SELECT sqlc.embed(p), coalesce(u.nome, '')::text AS decidida_por_nome
FROM propostas p
LEFT JOIN usuarios u ON u.tenant_id = p.tenant_id AND u.id = p.decidida_por
WHERE p.tenant_id = @tenant_id AND p.id = @id;

-- name: DecidirProposta :one
-- Só a aberta muda (cenário 12): quem chega depois recebe pgx.ErrNoRows. decidida_por nulo = o próprio Orquestrador
-- (cenário 13, nao_se_aplica).
UPDATE propostas SET
    status        = @status,
    decidida_por  = sqlc.narg(decidida_por),
    decidida_em   = now(),
    motivo_recusa = sqlc.narg(motivo_recusa)
WHERE tenant_id = @tenant_id AND id = @id AND status = 'aberta'
RETURNING *;

-- name: RegistrarDecisao :exec
INSERT INTO decisoes_orquestrador (tenant_id, evento_id, regra, resultado, proposta_id)
VALUES (@tenant_id, @evento_id, @regra, @resultado, sqlc.narg(proposta_id));

-- name: ApagarDecisoesAntigas :execrows
-- Exceção ao filtro de tenant: limpeza diária para todos os tenants; não devolve dado. Em lotes de @limite.
DELETE FROM decisoes_orquestrador
WHERE (tenant_id, id) IN (
    SELECT d.tenant_id, d.id FROM decisoes_orquestrador d
    WHERE d.proposta_id IS NULL AND d.criada_em < now() - interval '30 days'
    ORDER BY d.criada_em
    LIMIT @limite
);
