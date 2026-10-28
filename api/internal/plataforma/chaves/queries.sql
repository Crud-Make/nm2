-- Tabela da plataforma, sem tenant_id (decisão 013): nenhuma query filtra por tenant.

-- name: ListarChaves :many
-- Sem a cifrada: a lista só mostra provedor, final e quem trocou.
SELECT provedor, final, trocada_por, trocada_em FROM chaves_plataforma ORDER BY provedor;

-- name: LerChave :one
SELECT provedor, cifrada, final, trocada_por, trocada_em FROM chaves_plataforma WHERE provedor = $1;

-- name: GravarChave :exec
-- Corrida: última gravação vence.
INSERT INTO chaves_plataforma (provedor, cifrada, final, trocada_por)
VALUES ($1, $2, $3, $4)
ON CONFLICT (provedor) DO UPDATE
SET cifrada = EXCLUDED.cifrada, final = EXCLUDED.final, trocada_por = EXCLUDED.trocada_por, trocada_em = now();

-- name: RemoverChave :execrows
DELETE FROM chaves_plataforma WHERE provedor = $1;
