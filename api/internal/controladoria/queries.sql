-- Dono: controladoria (spec 031-A). Toda query filtra tenant_id; pasta arquivada não aparece em nenhuma leitura.

-- name: ListarClientes :many
-- A carteira em ordem de nome, com filtros e busca sem diferença de maiúscula (cenários 1, 5, 6).
-- total é a contagem com os mesmos filtros, para a paginação. processos vem pelos contatos da pasta.
SELECT c.id, c.nome, c.cpf_cnpj, c.area, c.status, c.urgencia,
       c.advogado_id, adv.nome AS advogado_nome,
       c.estagiario_id, est.nome AS estagiario_nome,
       (SELECT count(*) FROM clientes_contatos cc
            JOIN processos p ON p.tenant_id = cc.tenant_id AND p.contato_id = cc.contato_id
        WHERE cc.tenant_id = c.tenant_id AND cc.cliente_id = c.id)::bigint AS processos,
       count(*) OVER () AS total
FROM clientes c
LEFT JOIN usuarios adv ON adv.tenant_id = c.tenant_id AND adv.id = c.advogado_id
LEFT JOIN usuarios est ON est.tenant_id = c.tenant_id AND est.id = c.estagiario_id
WHERE c.tenant_id = @tenant_id
  AND c.arquivado_em IS NULL
  AND (sqlc.narg(area)::text IS NULL OR c.area = sqlc.narg(area))
  AND (sqlc.narg(status)::text IS NULL OR c.status = sqlc.narg(status))
  AND (sqlc.narg(advogado_id)::uuid IS NULL OR c.advogado_id = sqlc.narg(advogado_id))
  AND (sqlc.narg(estagiario_id)::uuid IS NULL OR c.estagiario_id = sqlc.narg(estagiario_id))
  AND (NOT @somente_ativas::boolean OR c.status <> 'concluido')
  AND (sqlc.narg(busca)::text IS NULL
       OR strpos(lower(concat_ws(' ', c.nome, c.cpf_cnpj, c.telefone, c.email, c.numero_contrato,
                                 c.palavras_chave)), lower(sqlc.narg(busca))) > 0)
ORDER BY c.nome, c.id
LIMIT @limite OFFSET @deslocamento;

-- name: ResumirClientes :one
-- Os números do topo numa query só (cenário 4). Documentos pendentes chegam com o barema (031-C); audiência e
-- prazo fatal, com os módulos donos.
SELECT count(*) AS total,
       count(*) FILTER (WHERE status <> 'concluido') AS ativas
FROM clientes
WHERE tenant_id = @tenant_id AND arquivado_em IS NULL;

-- name: CriarCliente :one
-- Pasta nova nasce em falta_documento (cenário 8). Repetir o Idempotency-Key devolve a pasta já criada (cenário 43):
-- o DO UPDATE sem mudança existe só para o RETURNING trazer a linha existente.
INSERT INTO clientes (tenant_id, nome, cpf_cnpj, nascimento, telefone, email, area, advogado_id, estagiario_id, numero_contrato,
                      palavras_chave, chave_idempotencia)
VALUES (@tenant_id, @nome, sqlc.narg(cpf_cnpj), sqlc.narg(nascimento), sqlc.narg(telefone), sqlc.narg(email), sqlc.narg(area),
        sqlc.narg(advogado_id), sqlc.narg(estagiario_id), sqlc.narg(numero_contrato), sqlc.narg(palavras_chave),
        sqlc.narg(chave_idempotencia))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
    DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
-- criada (xmax = 0) separa a linha nova da repetição, para o evento sair uma vez só.
RETURNING *, (xmax = 0)::boolean AS criada;

-- name: ArquivarCliente :execrows
-- Excluir pasta = arquivar (decisão 12). Update condicional: arquivar de novo não muda nada e devolve 0.
UPDATE clientes SET arquivado_em = now(), atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND arquivado_em IS NULL;

-- name: BuscarCliente :one
SELECT * FROM clientes
WHERE tenant_id = @tenant_id AND id = @id AND arquivado_em IS NULL;
