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

-- name: VerPasta :one
-- A pasta com o nome dos responsáveis por join (spec 031-B, cenários 15, 18 e 23).
SELECT c.*, adv.nome AS advogado_nome, est.nome AS estagiario_nome
FROM clientes c
LEFT JOIN usuarios adv ON adv.tenant_id = c.tenant_id AND adv.id = c.advogado_id
LEFT JOIN usuarios est ON est.tenant_id = c.tenant_id AND est.id = c.estagiario_id
WHERE c.tenant_id = @tenant_id AND c.id = @id AND c.arquivado_em IS NULL;

-- name: ListarContatosDaPasta :many
-- Os contatos ligados à pasta numa query só (cenário 19).
SELECT ct.id, ct.nome, ct.canal
FROM clientes_contatos cc
JOIN contatos ct ON ct.tenant_id = cc.tenant_id AND ct.id = cc.contato_id
WHERE cc.tenant_id = @tenant_id AND cc.cliente_id = @cliente_id
ORDER BY cc.criado_em, ct.id;

-- name: EditarPasta :execrows
-- Só os campos listados em @campos mudam; o resto fica (cenário 16). Um UPDATE só: vale a última gravação (cenário 46).
UPDATE clientes SET
    nome            = CASE WHEN 'nome' = ANY(@campos::text[]) THEN @nome::text ELSE nome END,
    area            = CASE WHEN 'area' = ANY(@campos::text[]) THEN sqlc.narg(area) ELSE area END,
    status          = CASE WHEN 'status' = ANY(@campos::text[]) THEN @status::text ELSE status END,
    urgencia        = CASE WHEN 'urgencia' = ANY(@campos::text[]) THEN @urgencia::text ELSE urgencia END,
    titulo          = CASE WHEN 'titulo' = ANY(@campos::text[]) THEN sqlc.narg(titulo) ELSE titulo END,
    descricao       = CASE WHEN 'descricao' = ANY(@campos::text[]) THEN sqlc.narg(descricao) ELSE descricao END,
    prazo_estimado  = CASE WHEN 'prazoEstimado' = ANY(@campos::text[]) THEN sqlc.narg(prazo_estimado) ELSE prazo_estimado END,
    cpf_cnpj        = CASE WHEN 'cpfCnpj' = ANY(@campos::text[]) THEN sqlc.narg(cpf_cnpj) ELSE cpf_cnpj END,
    nascimento      = CASE WHEN 'nascimento' = ANY(@campos::text[]) THEN sqlc.narg(nascimento) ELSE nascimento END,
    telefone        = CASE WHEN 'telefone' = ANY(@campos::text[]) THEN sqlc.narg(telefone) ELSE telefone END,
    email           = CASE WHEN 'email' = ANY(@campos::text[]) THEN sqlc.narg(email) ELSE email END,
    rg              = CASE WHEN 'rg' = ANY(@campos::text[]) THEN sqlc.narg(rg) ELSE rg END,
    estado_civil    = CASE WHEN 'estadoCivil' = ANY(@campos::text[]) THEN sqlc.narg(estado_civil) ELSE estado_civil END,
    profissao       = CASE WHEN 'profissao' = ANY(@campos::text[]) THEN sqlc.narg(profissao) ELSE profissao END,
    endereco        = CASE WHEN 'endereco' = ANY(@campos::text[]) THEN sqlc.narg(endereco) ELSE endereco END,
    cep             = CASE WHEN 'cep' = ANY(@campos::text[]) THEN sqlc.narg(cep) ELSE cep END,
    numero_contrato = CASE WHEN 'numeroContrato' = ANY(@campos::text[]) THEN sqlc.narg(numero_contrato) ELSE numero_contrato END,
    palavras_chave  = CASE WHEN 'palavrasChave' = ANY(@campos::text[]) THEN sqlc.narg(palavras_chave) ELSE palavras_chave END,
    advogado_id     = CASE WHEN 'advogadoId' = ANY(@campos::text[]) THEN sqlc.narg(advogado_id) ELSE advogado_id END,
    estagiario_id   = CASE WHEN 'estagiarioId' = ANY(@campos::text[]) THEN sqlc.narg(estagiario_id) ELSE estagiario_id END,
    atualizado_em   = now()
WHERE tenant_id = @tenant_id AND id = @id AND arquivado_em IS NULL;

-- name: LigarContato :one
-- achados = 1 quando pasta e contato são do tenant (senão 404). Repetir não duplica; o contato em outra pasta
-- bate no UNIQUE (tenant_id, contato_id) e vira 409 (cenário 19).
WITH alvo AS (
    SELECT c.id AS cliente_id, ct.id AS contato_id
    FROM clientes c
    JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = @contato_id
    WHERE c.tenant_id = @tenant_id AND c.id = @cliente_id AND c.arquivado_em IS NULL
), ligado AS (
    INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id)
    SELECT @tenant_id, cliente_id, contato_id FROM alvo
    ON CONFLICT (tenant_id, cliente_id, contato_id) DO NOTHING
)
SELECT count(*) AS achados FROM alvo;

-- name: DesligarContato :execrows
-- O contato e as conversas ficam; só a ligação sai (cenário 19). Pasta arquivada não aceita mudança.
DELETE FROM clientes_contatos cc
USING clientes c
WHERE cc.tenant_id = @tenant_id AND cc.cliente_id = @cliente_id AND cc.contato_id = @contato_id
  AND c.tenant_id = cc.tenant_id AND c.id = cc.cliente_id AND c.arquivado_em IS NULL;

-- name: ClienteDaConversa :one
-- Orquestrador (spec 044): a conversa chega à pasta pelo contato; sem linha, o contato não tem pasta ativa.
SELECT cc.cliente_id
FROM conversas cv
JOIN clientes_contatos cc ON cc.tenant_id = cv.tenant_id AND cc.contato_id = cv.contato_id
JOIN clientes c ON c.tenant_id = cc.tenant_id AND c.id = cc.cliente_id AND c.arquivado_em IS NULL
WHERE cv.tenant_id = @tenant_id AND cv.id = @conversa_id;

-- Barema (spec 031-C). Toda query filtra tenant_id.

-- name: SemearModelosBarema :exec
-- Os 6 modelos iniciais, uma vez por escritório (cenário 25); repetir não faz nada.
SELECT semear_modelos_barema(@tenant_id::uuid);

-- name: ListarModelosBarema :many
-- Modelos com os itens em ordem, base primeiro (Gerenciar Baremas).
SELECT m.id, m.nome, m.area, m.tipo_demanda, m.base,
       coalesce(array_agg(i.rotulo ORDER BY i.ordem) FILTER (WHERE i.id IS NOT NULL), '{}')::text[] AS itens
FROM modelos_barema m
LEFT JOIN itens_modelo_barema i ON i.tenant_id = m.tenant_id AND i.modelo_id = m.id
WHERE m.tenant_id = @tenant_id
GROUP BY m.id
ORDER BY m.base DESC, m.nome, m.id;

-- name: CriarModeloBarema :one
INSERT INTO modelos_barema (tenant_id, nome, area, tipo_demanda)
VALUES (@tenant_id, @nome, sqlc.narg(area), sqlc.narg(tipo_demanda))
RETURNING id;

-- name: EditarModeloBarema :execrows
UPDATE modelos_barema SET nome = @nome, area = sqlc.narg(area), tipo_demanda = sqlc.narg(tipo_demanda)
WHERE tenant_id = @tenant_id AND id = @id;

-- name: TrocarItensModeloBarema :exec
-- Apaga os itens e grava a lista nova em ordem; roda na transação de quem cria ou edita o modelo.
WITH apagados AS (
    DELETE FROM itens_modelo_barema WHERE tenant_id = @tenant_id AND modelo_id = @modelo_id
)
INSERT INTO itens_modelo_barema (tenant_id, modelo_id, rotulo, ordem)
SELECT @tenant_id, @modelo_id, r.rotulo, r.ordem::integer
FROM unnest(@rotulos::text[]) WITH ORDINALITY AS r (rotulo, ordem);

-- name: ApagarModeloBarema :execrows
-- Os itens já copiados para as pastas ficam (modelo_id vira NULL, o nome segue no retrato).
DELETE FROM modelos_barema WHERE tenant_id = @tenant_id AND id = @id;

-- name: PastaEModeloExistem :one
SELECT EXISTS (SELECT 1 FROM clientes c WHERE c.tenant_id = @tenant_id AND c.id = @cliente_id AND c.arquivado_em IS NULL)
           AS pasta,
       EXISTS (SELECT 1 FROM modelos_barema m WHERE m.tenant_id = @tenant_id AND m.id = @modelo_id) AS modelo;

-- name: AtribuirModeloBarema :exec
-- Copia os itens do modelo para a pasta (retrato, cenário 26); atribuir de novo não duplica (cenário 27).
INSERT INTO itens_barema (tenant_id, cliente_id, modelo_id, modelo_nome, rotulo, ordem)
SELECT m.tenant_id, @cliente_id, m.id, m.nome, i.rotulo, i.ordem
FROM modelos_barema m
JOIN itens_modelo_barema i ON i.tenant_id = m.tenant_id AND i.modelo_id = m.id
WHERE m.tenant_id = @tenant_id AND m.id = @modelo_id
ON CONFLICT (tenant_id, cliente_id, modelo_id, ordem) DO NOTHING;

-- name: ListarItensBarema :many
-- O barema da pasta com o nome de quem marcou por join.
SELECT b.id, b.modelo_id, b.modelo_nome, b.rotulo, b.status, b.anexo_id, b.atualizado_por,
       coalesce(u.nome, '')::text AS atualizado_por_nome, b.atualizado_em
FROM itens_barema b
JOIN clientes c ON c.tenant_id = b.tenant_id AND c.id = b.cliente_id AND c.arquivado_em IS NULL
LEFT JOIN usuarios u ON u.tenant_id = b.tenant_id AND u.id = b.atualizado_por
WHERE b.tenant_id = @tenant_id AND b.cliente_id = @cliente_id
ORDER BY b.criado_em, b.ordem, b.id;

-- name: MarcarItemBarema :one
-- Pendente <-> recebido por update condicional (cenário 28): marcar de novo não muda nada e não devolve linha.
UPDATE itens_barema b SET status = @status, atualizado_por = @usuario_id, atualizado_em = now()
FROM clientes c
WHERE b.tenant_id = @tenant_id AND b.id = @id AND b.status <> @status
  AND c.tenant_id = b.tenant_id AND c.id = b.cliente_id AND c.arquivado_em IS NULL
RETURNING b.cliente_id, b.atualizado_em;

-- name: ItemBaremaExiste :one
SELECT EXISTS (SELECT 1 FROM itens_barema b
               JOIN clientes c ON c.tenant_id = b.tenant_id AND c.id = b.cliente_id AND c.arquivado_em IS NULL
               WHERE b.tenant_id = @tenant_id AND b.id = @id);
