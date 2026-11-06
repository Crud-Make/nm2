-- Dono: producao (spec 034-A). Toda query filtra tenant_id.

-- name: ListarModelos :many
-- Modelos do tipo, favoritos de quem pede primeiro e depois por nome (comportamentos 1 e 2). A busca olha nome,
-- descrição e palavras-chave sem diferença de maiúscula.
SELECT m.id, m.tipo, m.area, m.categoria, m.nome, m.descricao, m.palavras_chave, m.autor_id,
       m.conteudo, u.nome AS autor_nome, (f.usuario_id IS NOT NULL)::boolean AS favorito, m.criado_em, m.atualizado_em
FROM modelos_producao m
LEFT JOIN usuarios u ON u.tenant_id = m.tenant_id AND u.id = m.autor_id
LEFT JOIN favoritos_producao f ON f.tenant_id = m.tenant_id AND f.modelo_id = m.id AND f.usuario_id = @usuario_id
WHERE m.tenant_id = @tenant_id
  AND m.tipo = @tipo
  AND (sqlc.narg(busca)::text IS NULL
       OR strpos(lower(concat_ws(' ', m.nome, m.descricao, m.palavras_chave)), lower(sqlc.narg(busca))) > 0)
ORDER BY (f.usuario_id IS NOT NULL) DESC, m.nome, m.id;

-- name: BuscarModelo :one
SELECT * FROM modelos_producao
WHERE tenant_id = @tenant_id AND id = @id;

-- name: CriarModelo :one
INSERT INTO modelos_producao (tenant_id, tipo, area, categoria, nome, descricao, palavras_chave, conteudo, autor_id)
VALUES (@tenant_id, @tipo, sqlc.narg(area), @categoria, @nome, sqlc.narg(descricao), sqlc.narg(palavras_chave),
        @conteudo, @autor_id)
RETURNING *;

-- name: EditarModelo :one
-- Qualquer um da equipe edita (A DEFINIR 5). Sem linha: o modelo não existe neste escritório.
UPDATE modelos_producao
SET tipo = @tipo, area = sqlc.narg(area), categoria = @categoria, nome = @nome, descricao = sqlc.narg(descricao),
    palavras_chave = sqlc.narg(palavras_chave), conteudo = @conteudo, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: ApagarModelo :execrows
-- Apaga só o autor ou um admin do escritório (A DEFINIR 5), decidido no próprio DELETE. 0 linhas: não existe ou
-- quem pede não pode; o caso de uso separa os dois com BuscarModelo. Os documentos gerados ficam (SET NULL).
DELETE FROM modelos_producao m
WHERE m.tenant_id = @tenant_id AND m.id = @id
  AND (m.autor_id = @usuario_id
       OR EXISTS (SELECT 1 FROM usuarios u
                  WHERE u.tenant_id = m.tenant_id AND u.id = @usuario_id AND u.papel = 'admin'));

-- name: Favoritar :exec
-- Repetir não duplica (cenário 32). O FK composto recusa modelo de outro escritório.
INSERT INTO favoritos_producao (tenant_id, modelo_id, usuario_id)
VALUES (@tenant_id, @modelo_id, @usuario_id)
ON CONFLICT DO NOTHING;

-- name: EhFavorito :one
-- Se quem pede favoritou o modelo, para a resposta do PATCH.
SELECT EXISTS (SELECT 1 FROM favoritos_producao
               WHERE tenant_id = @tenant_id AND modelo_id = @modelo_id AND usuario_id = @usuario_id)::boolean;

-- name: Desfavoritar :execrows
DELETE FROM favoritos_producao
WHERE tenant_id = @tenant_id AND modelo_id = @modelo_id AND usuario_id = @usuario_id;

-- name: GerarDocumento :one
-- O documento nasce do modelo do mesmo escritório, com o conteúdo já preenchido pelo caso de uso, em rascunho
-- (comportamento 6). Modelo de outro escritório: sem linha. Repetir o Idempotency-Key devolve o mesmo documento;
-- o DO UPDATE sem mudança existe só para o RETURNING trazer a linha existente.
INSERT INTO documentos_producao (tenant_id, modelo_id, tipo, nome, cliente_id, processo_id, movimentacao_id,
                                 audiencia_id, conteudo, autor_id, chave_idempotencia)
SELECT m.tenant_id, m.id, m.tipo, m.nome, sqlc.narg(cliente_id), sqlc.narg(processo_id), sqlc.narg(movimentacao_id),
       sqlc.narg(audiencia_id), @conteudo, @autor_id, sqlc.narg(chave_idempotencia)
FROM modelos_producao m
WHERE m.tenant_id = @tenant_id AND m.id = @modelo_id
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
    DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
-- criado (xmax = 0) separa o documento novo da repetição.
RETURNING *, (xmax = 0)::boolean AS criado;

-- name: ListarDocumentos :many
-- Recentes por atualizado_em desc com cliente e número do processo num join (comportamento 7). Cursor
-- (atualizado_em, id) do último item da página anterior.
SELECT d.id, d.modelo_id, d.tipo, d.nome, d.status, d.versao, d.cliente_id, c.nome AS cliente_nome,
       d.processo_id, p.numero_cnj AS processo_numero, d.movimentacao_id, d.audiencia_id, d.autor_id, d.criado_em, d.atualizado_em
FROM documentos_producao d
LEFT JOIN clientes c ON c.tenant_id = d.tenant_id AND c.id = d.cliente_id
LEFT JOIN processos p ON p.tenant_id = d.tenant_id AND p.id = d.processo_id
WHERE d.tenant_id = @tenant_id
  AND (sqlc.narg(tipo)::text IS NULL OR d.tipo = sqlc.narg(tipo))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR d.cliente_id = sqlc.narg(cliente_id))
  AND (sqlc.narg(audiencia_id)::uuid IS NULL OR d.audiencia_id = sqlc.narg(audiencia_id))
  AND (sqlc.narg(cursor_atualizado_em)::timestamptz IS NULL
       OR (d.atualizado_em, d.id) < (sqlc.narg(cursor_atualizado_em), sqlc.narg(cursor_id)::uuid))
ORDER BY d.atualizado_em DESC, d.id DESC
LIMIT @limite;

-- name: BuscarDocumento :one
SELECT d.*, c.nome AS cliente_nome, p.numero_cnj AS processo_numero
FROM documentos_producao d
LEFT JOIN clientes c ON c.tenant_id = d.tenant_id AND c.id = d.cliente_id
LEFT JOIN processos p ON p.tenant_id = d.tenant_id AND p.id = d.processo_id
WHERE d.tenant_id = @tenant_id AND d.id = @id;

-- name: SalvarDocumento :one
-- Update condicional pela versão (cenário 34): sem linha com o documento existente = versão velha, 409.
-- Finalizado continua editável (A DEFINIR 7).
UPDATE documentos_producao
SET nome = @nome, conteudo = @conteudo, status = @status, versao = versao + 1, atualizado_em = now(),
    -- Decisão de 05/11 (034): protocolada guarda a data da transição; sair de protocolada a apaga.
    protocolada_em = CASE WHEN @status = 'protocolada' THEN coalesce(protocolada_em, now()) END
WHERE tenant_id = @tenant_id AND id = @id AND versao = @versao
RETURNING *;

-- name: ApagarDocumento :execrows
DELETE FROM documentos_producao
WHERE tenant_id = @tenant_id AND id = @id;

-- Legislação (spec 034-B): da plataforma, sem tenant_id (lei é pública; exceção declarada na 0113). Nada de cliente.

-- name: ListarNormas :many
SELECT id, apelido, nome_oficial, area, artigos_count, carregada_em
FROM normas_legislacao
ORDER BY ordem, apelido;

-- name: BuscarArtigos :many
-- Até @limite artigos por texto em português (item 14): os radicais da pergunta em OU, os mais relevantes primeiro.
-- Sem palavra que sobre depois das vazias, a consulta é vazia e não devolve nada.
WITH q AS (
    SELECT to_tsquery('portuguese', replace(plainto_tsquery('portuguese', @pergunta::text)::text, ' & ', ' | ')) AS consulta
)
SELECT a.numero, a.texto, n.apelido AS norma
FROM artigos_legislacao a
JOIN normas_legislacao n ON n.id = a.norma_id, q
WHERE a.busca @@ q.consulta
  AND (sqlc.narg(norma)::text IS NULL OR n.apelido = sqlc.narg(norma))
ORDER BY ts_rank_cd(a.busca, q.consulta, 2 | 32) DESC, n.ordem, a.ordem
LIMIT @limite::int;

-- name: ArtigosEscolhidos :many
-- Os textos dos artigos escolhidos para o contexto da minuta, pares (norma, numero) paralelos na ordem do pedido; o
-- mesmo número em mais de uma posição da norma volta uma linha por posição. Par que não está no acervo não volta.
SELECT n.apelido AS norma, a.numero, a.texto
FROM unnest(@normas::text[]) WITH ORDINALITY AS p (norma, pos)
JOIN normas_legislacao n ON n.apelido = p.norma
JOIN artigos_legislacao a ON a.norma_id = n.id AND a.numero = (@numeros::text[])[p.pos]
ORDER BY p.pos, a.ordem;

-- name: NormasParaCarregar :many
SELECT id, apelido, url_fonte FROM normas_legislacao ORDER BY ordem, apelido;

-- name: GravarArtigo :exec
-- Repetir a carga não duplica (item 18): o mesmo artigo na mesma posição só troca o texto.
INSERT INTO artigos_legislacao (norma_id, numero, ordem, texto)
VALUES (@norma_id, @numero, @ordem, @texto)
ON CONFLICT (norma_id, numero, ordem) DO UPDATE SET texto = EXCLUDED.texto;

-- name: ApagarArtigosAlemDe :exec
-- Artigo que sumiu da fonte (posição além do último lido) sai, para a contagem bater.
DELETE FROM artigos_legislacao WHERE norma_id = @norma_id AND ordem >= @total::int;

-- name: MarcarNormaCarregada :exec
UPDATE normas_legislacao
SET artigos_count = (SELECT count(*) FROM artigos_legislacao WHERE norma_id = @id), carregada_em = now()
WHERE id = @id;

-- Spec 049-B, "Petições produzidas" (PainelJuridico.tsx:198-205): petições finalizadas por autor, do autor ou de todos
-- (autor nulo, admin).

-- name: PeticoesPorAutor :many
SELECT autor_id::uuid AS autor_id, count(*) AS total
FROM documentos_producao
WHERE tenant_id = sqlc.arg(tenant_id) AND tipo = 'peticao' AND status = 'finalizado' AND autor_id IS NOT NULL
  AND (sqlc.narg(autor_id)::uuid IS NULL OR autor_id = sqlc.narg(autor_id)::uuid)
GROUP BY autor_id
ORDER BY total DESC, autor_id;

-- Spec 042 cenário 8 / 034 cenário 25, "Em produção" do painel de processos: peça em rascunho começada de uma
-- movimentação. Fica aqui, no dono da tabela; o painel do `processo` recebe a contagem por função (decisão 003).

-- name: ContarEmProducao :one
SELECT count(*)::int AS total
FROM documentos_producao
WHERE tenant_id = sqlc.arg(tenant_id) AND status = 'rascunho' AND movimentacao_id IS NOT NULL;

-- Decisão de 05/11 (034) / spec 042 cenário 8, "Protocoladas" do painel: peças protocoladas no período do painel
-- (dia de São Paulo); de e ate nulos = tudo.

-- name: ContarProtocoladas :one
SELECT count(*)::int AS total
FROM documentos_producao
WHERE tenant_id = sqlc.arg(tenant_id) AND status = 'protocolada'
  AND (sqlc.narg(de)::date IS NULL OR (protocolada_em AT TIME ZONE 'America/Sao_Paulo')::date >= sqlc.narg(de)::date)
  AND (sqlc.narg(ate)::date IS NULL OR (protocolada_em AT TIME ZONE 'America/Sao_Paulo')::date <= sqlc.narg(ate)::date);
