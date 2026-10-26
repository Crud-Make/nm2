-- name: CriarFonte :one
-- Nome repetido entre as não arquivadas viola uq_fontes_conhecimento_nome (23505): o caso de uso responde 409.
INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, nome_arquivo, criada_por)
VALUES (sqlc.arg(tenant_id), sqlc.arg(nome), sqlc.arg(tipo), sqlc.arg(texto), sqlc.arg(hash_conteudo),
        sqlc.narg(nome_arquivo), sqlc.arg(criada_por))
RETURNING *;

-- name: ListarFontes :many
-- indexada_em: quando a versão ativa foi ativada; trechos: os da versão ativa.
SELECT f.id, f.nome, f.tipo, f.estado, f.motivo, f.nome_arquivo, f.criada_em, f.atualizada_em,
       coalesce(v.trechos, 0)::integer AS trechos, v.ativada_em AS indexada_em
FROM fontes_conhecimento f
LEFT JOIN versoes_conhecimento v ON v.tenant_id = f.tenant_id AND v.id = f.versao_ativa_id
WHERE f.tenant_id = @tenant_id AND (@incluir_arquivadas::boolean OR f.estado <> 'arquivada')
ORDER BY f.criada_em DESC;

-- name: LerFonte :one
SELECT f.*, v.modelo_embedding AS modelo_ativo, v.hash_conteudo AS hash_ativo,
       coalesce(v.trechos, 0)::integer AS trechos, v.ativada_em AS indexada_em
FROM fontes_conhecimento f
LEFT JOIN versoes_conhecimento v ON v.tenant_id = f.tenant_id AND v.id = f.versao_ativa_id
WHERE f.tenant_id = @tenant_id AND f.id = @id;

-- name: EditarFonte :one
-- Conteúdo novo volta a indexar; a versão ativa continua respondendo até a nova ser ativada.
UPDATE fontes_conhecimento
SET nome = sqlc.arg(nome), texto = sqlc.arg(texto), hash_conteudo = sqlc.arg(hash_conteudo),
    nome_arquivo = sqlc.narg(nome_arquivo), estado = 'indexando', motivo = '', atualizada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND estado <> 'arquivada'
RETURNING *;

-- name: ArquivarFonte :execrows
-- Idempotente: arquivar de novo afeta 0 linhas sem erro.
UPDATE fontes_conhecimento SET estado = 'arquivada', atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado <> 'arquivada';

-- name: MarcarEstadoFonte :execrows
-- Fonte arquivada não volta por um job atrasado.
UPDATE fontes_conhecimento SET estado = @estado, motivo = @motivo, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado <> 'arquivada';

-- name: AbrirVersao :one
-- Corre num job único por fonte; duas aberturas simultâneas violam (tenant_id, fonte_id, numero).
INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo)
SELECT @tenant_id, @fonte_id, coalesce(max(numero), 0) + 1, @modelo_embedding, @hash_conteudo
FROM versoes_conhecimento WHERE tenant_id = @tenant_id AND fonte_id = @fonte_id
RETURNING *;

-- name: InserirTrechos :execrows
-- Em lote: posicoes, conteudos e embeddings alinhados; embedding em texto no formato '[0.1,0.2,...]'.
INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding)
SELECT @tenant_id, @versao_id, @fonte_id, unnest(@posicoes::integer[]), unnest(@conteudos::text[]),
       unnest(@embeddings::text[])::vector;

-- name: MarcarVersaoFalhou :execrows
UPDATE versoes_conhecimento SET estado = 'falhou'
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'montando';

-- name: AtivarVersao :execrows
-- Uma instrução só: troca a ativa se ainda for a anterior (nula na primeira) e fecha a versão.
-- 0 linhas: outra ativação venceu ou a fonte foi arquivada.
WITH fonte AS (
    UPDATE fontes_conhecimento f
    SET versao_ativa_id = sqlc.arg(versao_id), estado = 'pronta', motivo = '', atualizada_em = now()
    WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.id = sqlc.arg(fonte_id) AND f.estado <> 'arquivada'
      AND f.versao_ativa_id IS NOT DISTINCT FROM sqlc.narg(anterior_id)::uuid
    RETURNING f.id
)
UPDATE versoes_conhecimento v
SET estado = 'pronta', trechos = sqlc.arg(trechos), tokens = sqlc.arg(tokens), ativada_em = now()
WHERE v.tenant_id = sqlc.arg(tenant_id) AND v.id = sqlc.arg(versao_id) AND v.fonte_id IN (SELECT id FROM fonte);

-- name: LigarBuscaIterativa :exec
-- Na mesma transação da BuscarTrechos: o HNSW filtra depois do índice e, sem isto, devolve menos de k.
SELECT set_config('hnsw.iterative_scan', 'strict_order', true);

-- name: BuscarTrechos :many
-- Fonte não arquivada com trecho da versão ativa (reindexando segue respondendo pela ativa) e do mesmo modelo. papel nulo: todas as fontes; com papel: as do agente.
-- Sem corte por limiar: o código corta e guarda a melhor nota.
SELECT t.conteudo, f.id AS fonte_id, f.nome AS fonte_nome,
       (1 - (t.embedding <=> sqlc.arg(embedding)::text::vector))::real AS nota
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
JOIN versoes_conhecimento v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id
WHERE t.tenant_id = sqlc.arg(tenant_id) AND f.estado <> 'arquivada' AND v.modelo_embedding = sqlc.arg(modelo_embedding)
  AND (sqlc.narg(papel)::text IS NULL OR f.id IN (
      SELECT fa.fonte_id FROM fontes_agente fa JOIN agentes a ON a.tenant_id = fa.tenant_id AND a.id = fa.agente_id
      WHERE fa.tenant_id = sqlc.arg(tenant_id) AND a.papel = sqlc.narg(papel)::text))
ORDER BY t.embedding <=> sqlc.arg(embedding)::text::vector
LIMIT sqlc.arg(k);

-- name: TemFontes :one
-- Se o agente do papel tem alguma fonte com versão ativa (papel nulo: o tenant).
SELECT EXISTS (
    SELECT 1 FROM fontes_conhecimento f
    WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.versao_ativa_id IS NOT NULL AND f.estado <> 'arquivada'
      AND (sqlc.narg(papel)::text IS NULL OR f.id IN (
          SELECT fa.fonte_id FROM fontes_agente fa JOIN agentes a ON a.tenant_id = fa.tenant_id AND a.id = fa.agente_id
          WHERE fa.tenant_id = sqlc.arg(tenant_id) AND a.papel = sqlc.narg(papel)::text))
);

-- name: LerFontesAgente :many
SELECT fa.fonte_id FROM fontes_agente fa
JOIN agentes a ON a.tenant_id = fa.tenant_id AND a.id = fa.agente_id
JOIN fontes_conhecimento f ON f.tenant_id = fa.tenant_id AND f.id = fa.fonte_id
WHERE fa.tenant_id = @tenant_id AND a.papel = @papel AND f.estado <> 'arquivada'
ORDER BY f.nome;

-- name: ContarFontesValidas :one
-- Fontes do tenant e não arquivadas entre os ids: menos que o pedido, o caso de uso responde 422.
SELECT count(*)::integer FROM fontes_conhecimento
WHERE tenant_id = @tenant_id AND id = ANY (@ids::uuid[]) AND estado <> 'arquivada';

-- name: LimparFontesAgente :exec
-- Troca inteira: na mesma transação de VincularFontesAgente.
DELETE FROM fontes_agente fa USING agentes a
WHERE fa.tenant_id = @tenant_id AND a.tenant_id = fa.tenant_id AND a.id = fa.agente_id AND a.papel = @papel;

-- name: VincularFontesAgente :execrows
-- Só vincula fonte do tenant e não arquivada: menos linhas que ids pedidos, o caso de uso desfaz a transação.
INSERT INTO fontes_agente (tenant_id, agente_id, fonte_id)
SELECT f.tenant_id, a.id, f.id FROM fontes_conhecimento f
JOIN agentes a ON a.tenant_id = f.tenant_id AND a.papel = @papel
WHERE f.tenant_id = @tenant_id AND f.id = ANY (@fonte_ids::uuid[]) AND f.estado <> 'arquivada';

-- name: GravarConsulta :exec
INSERT INTO consultas_conhecimento (tenant_id, agente_id, acertos, melhor_nota, limiar, fonte_ids)
SELECT sqlc.arg(tenant_id), (SELECT a.id FROM agentes a WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.papel = sqlc.narg(papel)::text),
       sqlc.arg(acertos), sqlc.narg(melhor_nota)::real, sqlc.arg(limiar), sqlc.arg(fonte_ids)::uuid[];
