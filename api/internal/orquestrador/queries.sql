-- name: CriarPedidoInterno :one
-- Spec 057-A: um pedido por mensagem (UNIQUE (tenant_id, mensagem_id)); o job repetido recebe pgx.ErrNoRows.
INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id)
VALUES (@tenant_id, @usuario_id, @conversa_id, @mensagem_id)
ON CONFLICT (tenant_id, mensagem_id) DO NOTHING
RETURNING *;

-- name: BuscarPedidoInterno :one
-- O pedido da mensagem, para o job repetido saber se o anterior caiu antes de responder.
SELECT * FROM pedidos_agente_interno WHERE tenant_id = @tenant_id AND mensagem_id = @mensagem_id;

-- name: FecharPedidoInterno :execrows
-- Só o aberto fecha: repetir não troca o resultado gravado; 0 linhas = já respondido, não grava outra resposta.
UPDATE pedidos_agente_interno
SET dominio = sqlc.narg(dominio), resultado = @resultado::text, ferramentas = @ferramentas::text[],
    custo_centavos = @custo_centavos
WHERE tenant_id = @tenant_id AND id = @id AND resultado IS NULL;

-- name: CriarPropostaInterna :one
-- aberta (faltou dado) ou já aceita com tarefa_id (o agente criou direto); decidida_em segue o status.
INSERT INTO propostas_agente_interno (tenant_id, pedido_id, usuario_id, conversa_id, status, rascunho, faltando,
                                      tarefa_id, tipo, resumo, decidida_em, hash_conteudo)
VALUES (@tenant_id, @pedido_id, @usuario_id, @conversa_id, @status, @rascunho, @faltando::text[],
        sqlc.narg(tarefa_id), @tipo, @resumo, CASE WHEN @status::text = 'aberta' THEN NULL ELSE now() END,
        sqlc.narg(hash_conteudo))
RETURNING *;

-- name: BuscarPropostaInterna :one
-- Só quem pediu vê: outro usuário ou outro tenant recebe pgx.ErrNoRows (404).
SELECT * FROM propostas_agente_interno WHERE tenant_id = @tenant_id AND id = @id AND usuario_id = @usuario_id;

-- name: TravarPropostaInterna :one
-- O aceite trava a linha antes de criar a tarefa: o segundo clique espera e vê a aceita (devolve a mesma tarefa).
SELECT * FROM propostas_agente_interno WHERE tenant_id = @tenant_id AND id = @id AND usuario_id = @usuario_id
FOR UPDATE;

-- name: AceitarPropostaInterna :one
-- Só a aberta, só de quem pediu; grava o rascunho final (com o que a pessoa completou) e a tarefa criada.
UPDATE propostas_agente_interno
SET status = 'aceita', tarefa_id = @tarefa_id, rascunho = @rascunho, faltando = '{}', decidida_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND usuario_id = @usuario_id AND status = 'aberta'
RETURNING *;

-- name: ComecarAcaoInterna :one
-- Spec 063: marca o começo antes de a ação rodar; pgx.ErrNoRows = já começou, não executa de novo.
UPDATE propostas_agente_interno SET executando_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND usuario_id = @usuario_id AND status = 'aberta' AND executando_em IS NULL
RETURNING *;

-- name: LiberarAcaoInterna :exec
-- A ação deu erro: o cartão volta a poder ser aceito ou recusado.
UPDATE propostas_agente_interno SET executando_em = NULL
WHERE tenant_id = @tenant_id AND id = @id AND usuario_id = @usuario_id AND status = 'aberta';

-- name: AceitarAcaoInterna :one
-- Spec 063: a ação já executada; rascunho e tarefa ficam como estão.
UPDATE propostas_agente_interno SET status = 'aceita', decidida_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND usuario_id = @usuario_id AND status = 'aberta'
RETURNING *;

-- name: RecusarPropostaInterna :one
-- Com executando_em a ação pode já ter acontecido: não dá mais para recusar.
UPDATE propostas_agente_interno SET status = 'recusada', decidida_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND usuario_id = @usuario_id AND status = 'aberta' AND executando_em IS NULL
RETURNING *;

-- name: ExpirarPropostasInternas :execrows
-- Exceção ao filtro de tenant: limpeza diária para todos os tenants; não devolve dado. Em lotes de @limite.
UPDATE propostas_agente_interno SET status = 'expirada', decidida_em = now()
WHERE (tenant_id, id) IN (
    SELECT p.tenant_id, p.id FROM propostas_agente_interno p
    WHERE p.status = 'aberta' AND p.criada_em < now() - interval '7 days'
    ORDER BY p.criada_em
    LIMIT @limite
);

-- name: PropostaAbertaDaConversa :one
-- Spec 063, item 3: a proposta aberta mais nova de quem falou "confirma" ou "cancela" naquela conversa.
SELECT * FROM propostas_agente_interno
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND usuario_id = @usuario_id AND status = 'aberta'
  AND criada_em > now() - interval '7 days'
ORDER BY criada_em DESC
LIMIT 1;

-- Spec 078: memória contínua do Caco (usuario_id NULL = do escritório).

-- name: InserirCacoMemoria :one
-- Um dono só (spec 108): usuario_id = a pessoa, cliente_id = o cliente, nenhum dos dois = o escritório.
INSERT INTO caco_memorias (tenant_id, usuario_id, tipo, texto, cliente_id, origem_mensagem_id)
VALUES (sqlc.arg(tenant_id), sqlc.narg(usuario_id), sqlc.arg(tipo), sqlc.arg(texto), sqlc.narg(cliente_id),
        sqlc.narg(origem_mensagem_id))
RETURNING *;

-- name: AtualizarCacoMemoria :one
-- A própria, a do escritório ou a do cliente dado; sem linha (pgx.ErrNoRows) = não existe, esquecida ou de outro dono.
UPDATE caco_memorias SET texto = sqlc.arg(texto), tipo = sqlc.arg(tipo), atualizada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND esquecida_em IS NULL
  AND (usuario_id = sqlc.arg(usuario_id) OR usuario_id IS NULL AND (cliente_id IS NULL OR cliente_id = sqlc.narg(cliente_id)))
RETURNING *;

-- name: SubstituirCacoMemoria :execrows
-- A decisão nova (spec 108, item 7): nasce com o mesmo dono e a antiga sai das respostas, ligada a ela; a da pessoa que agora
-- traz cliente_id nasce dele (spec 116, item 8). Mesma regra de dono da AtualizarCacoMemoria; 0 linhas = nada mudou.
WITH nova AS (SELECT uuidv7() AS id), antiga AS (
    UPDATE caco_memorias m SET esquecida_em = now(), substituida_por = nova.id FROM nova
    WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.id = sqlc.arg(id) AND m.esquecida_em IS NULL
      AND (m.usuario_id = sqlc.arg(usuario_id)
           OR m.usuario_id IS NULL AND (m.cliente_id IS NULL OR m.cliente_id = sqlc.narg(cliente_id)))
    RETURNING m.tenant_id, m.substituida_por, m.usuario_id, m.cliente_id
)
INSERT INTO caco_memorias (tenant_id, id, usuario_id, cliente_id, tipo, texto, origem_mensagem_id)
SELECT a.tenant_id, a.substituida_por, CASE WHEN sqlc.narg(cliente_id)::uuid IS NULL THEN a.usuario_id END,
       CASE WHEN a.usuario_id IS NULL THEN a.cliente_id ELSE sqlc.narg(cliente_id) END, sqlc.arg(tipo), sqlc.arg(texto), sqlc.narg(origem_mensagem_id)
FROM antiga a;

-- name: EsquecerCacoMemoria :execrows
UPDATE caco_memorias SET esquecida_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND esquecida_em IS NULL
  AND (usuario_id = sqlc.arg(usuario_id) OR usuario_id IS NULL AND (cliente_id IS NULL OR cliente_id = sqlc.narg(cliente_id)));

-- name: ListarCacoMemoriasContexto :many
-- As da pessoa, as do escritório, as do cliente da conversa (nulo = nenhuma de cliente) e as que ela mesma mandou lembrar de outro
-- cliente (pedida: a origem é um pedido dela, spec 116, item 17); as do cliente da conversa primeiro, depois por recência. A do cliente com
-- processamento travado, só a direção (item 19), aqui e nas três leituras de baixo.
-- Em páginas: o Go tira as que citam tarefa privada que quem lê não vê e segue até encher o limite.
SELECT sqlc.embed(m), COALESCE(c.nome, '')::text AS cliente_nome, o.pedida::boolean AS pedida
FROM caco_memorias m
LEFT JOIN clientes c ON c.tenant_id = m.tenant_id AND c.id = m.cliente_id AND c.arquivado_em IS NULL
     AND (c.processamento_autorizado OR sqlc.arg(direcao)::boolean)
CROSS JOIN LATERAL (SELECT EXISTS (
    SELECT 1 FROM pedidos_agente_interno p
    WHERE p.tenant_id = m.tenant_id AND p.mensagem_id = m.origem_mensagem_id AND p.usuario_id = sqlc.arg(usuario_id)) AS pedida) o
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.esquecida_em IS NULL
  AND (m.usuario_id = sqlc.arg(usuario_id)
       OR m.usuario_id IS NULL AND (m.cliente_id IS NULL OR c.id = sqlc.narg(cliente_id) OR c.id IS NOT NULL AND o.pedida))
ORDER BY m.cliente_id IS NOT DISTINCT FROM sqlc.narg(cliente_id) AND m.cliente_id IS NOT NULL DESC, m.atualizada_em DESC, m.id DESC
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(pular);

-- name: BuscarCacoMemorias :many
-- Mesmos donos da ListarCacoMemoriasContexto, sem limite de idade: qualquer palavra da pergunta (OU), sem acento e sem
-- caixa (índice 0253), a que casa mais primeiro e a de outro cliente depois das outras. q nulo (pergunta só de stopword) não acha
-- nenhuma.
WITH consulta AS (
    SELECT NULLIF(replace(plainto_tsquery('portuguese', translate(lower(sqlc.arg(pergunta)::text),
        'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc'))::text, '&', '|'), '')::tsquery AS q
)
SELECT sqlc.embed(m), COALESCE(c.nome, '')::text AS cliente_nome, o.pedida::boolean AS pedida
FROM caco_memorias m
CROSS JOIN consulta k
LEFT JOIN clientes c ON c.tenant_id = m.tenant_id AND c.id = m.cliente_id AND c.arquivado_em IS NULL
     AND (c.processamento_autorizado OR sqlc.arg(direcao)::boolean)
CROSS JOIN LATERAL (SELECT EXISTS (
    SELECT 1 FROM pedidos_agente_interno p
    WHERE p.tenant_id = m.tenant_id AND p.mensagem_id = m.origem_mensagem_id AND p.usuario_id = sqlc.arg(usuario_id)) AS pedida) o
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.esquecida_em IS NULL
  AND (m.usuario_id = sqlc.arg(usuario_id)
       OR m.usuario_id IS NULL AND (m.cliente_id IS NULL OR c.id = sqlc.narg(cliente_id) OR c.id IS NOT NULL AND o.pedida))
  AND to_tsvector('portuguese', translate(lower(m.texto), 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')) @@ k.q
ORDER BY m.cliente_id IS NOT NULL AND m.cliente_id IS DISTINCT FROM sqlc.narg(cliente_id), ts_rank(to_tsvector('portuguese', translate(lower(m.texto),
    'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')), k.q) DESC, m.atualizada_em DESC, m.id DESC
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(pular);

-- name: TextosDasMemoriasDeClientes :many
-- Com o mesmo corte das leituras de cima: cliente arquivado fica fora, e o travado é só da direção. Em páginas, para o Go tirar as que
-- citam tarefa privada (spec 117).
SELECT m.texto FROM caco_memorias m
JOIN clientes c ON c.tenant_id = m.tenant_id AND c.id = m.cliente_id AND c.arquivado_em IS NULL
     AND (c.processamento_autorizado OR sqlc.arg(direcao)::boolean)
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.cliente_id = ANY(sqlc.arg(clientes)::uuid[]) AND m.esquecida_em IS NULL
ORDER BY m.id
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(pular);

-- name: ListarCacoMemoriasTela :many
-- escopo: 'minhas' (da pessoa), 'escritorio' (sem dono) ou 'todas' (as duas e as dos clientes). Cliente arquivado, ou
-- travado para quem não é da direção, não aparece em nenhuma leitura, nem a memória dele.
SELECT sqlc.embed(m), COALESCE(u.nome, '')::text AS usuario_nome, COALESCE(c.nome, '')::text AS cliente_nome
FROM caco_memorias m
LEFT JOIN usuarios u ON u.tenant_id = m.tenant_id AND u.id = m.usuario_id
LEFT JOIN clientes c ON c.tenant_id = m.tenant_id AND c.id = m.cliente_id AND c.arquivado_em IS NULL
     AND (c.processamento_autorizado OR sqlc.arg(direcao)::boolean)
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.esquecida_em IS NULL
  AND CASE sqlc.arg(escopo)::text
        WHEN 'minhas' THEN m.usuario_id = sqlc.arg(usuario_id)
        WHEN 'escritorio' THEN m.usuario_id IS NULL AND m.cliente_id IS NULL
        ELSE m.usuario_id = sqlc.arg(usuario_id) OR m.usuario_id IS NULL AND (m.cliente_id IS NULL OR c.id IS NOT NULL) END
ORDER BY m.atualizada_em DESC, m.id DESC
LIMIT sqlc.arg(limite) OFFSET sqlc.arg(pular);

-- name: VerCacoMemoria :one
-- A própria, a do escritório ou a de cliente ativo (a equipe toda vê os clientes, menos o travado, só da direção); a
-- esquecida também vem: repetir o esquecer é 204, só a alheia ou inexistente é 404.
SELECT m.* FROM caco_memorias m
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.id = sqlc.arg(id)
  AND (m.usuario_id = sqlc.arg(usuario_id) OR m.usuario_id IS NULL AND (m.cliente_id IS NULL OR EXISTS (
      SELECT 1 FROM clientes c WHERE c.tenant_id = m.tenant_id AND c.id = m.cliente_id AND c.arquivado_em IS NULL
        AND (c.processamento_autorizado OR sqlc.arg(direcao)::boolean))));

-- name: AnotarClienteDoPedido :one
-- De que cliente a pergunta fala; de outro escritório ou arquivado fica nulo (a pasta vem da tela).
UPDATE pedidos_agente_interno p
SET cliente_id = (SELECT c.id FROM clientes c WHERE c.tenant_id = @tenant_id AND c.id = sqlc.narg(cliente_id) AND c.arquivado_em IS NULL)
WHERE p.tenant_id = @tenant_id AND p.id = @id
RETURNING p.cliente_id;

-- name: ClienteDoPedido :one
SELECT cliente_id FROM pedidos_agente_interno WHERE tenant_id = @tenant_id AND id = @id;

-- name: BuscarCacoFerramentaFeita :one
SELECT resultado FROM caco_ferramentas_feitas WHERE tenant_id = sqlc.arg(tenant_id) AND chave = sqlc.arg(chave);

-- name: GravarCacoFerramentaFeita :exec
INSERT INTO caco_ferramentas_feitas (tenant_id, chave, resultado)
VALUES (sqlc.arg(tenant_id), sqlc.arg(chave), sqlc.arg(resultado))
ON CONFLICT (tenant_id, chave) DO NOTHING;

-- Avaliação das respostas do Caco (👍/👎).

-- name: MensagemDoCacoParaAvaliar :one
-- Só a resposta do agente em conversa de que quem avalia participa; traz a pergunta anterior e se o pedido usou ferramenta.
SELECT m.texto, m.conversa_id,
       COALESCE((SELECT q.texto FROM chat_mensagens q
                 WHERE q.tenant_id = m.tenant_id AND q.conversa_id = m.conversa_id AND NOT q.do_agente
                   AND q.criada_em <= m.criada_em AND q.id <> m.id
                 ORDER BY q.criada_em DESC LIMIT 1), '')::text AS pergunta,
       COALESCE((SELECT cardinality(pa.ferramentas) > 0 FROM pedidos_agente_interno pa
                 WHERE pa.tenant_id = m.tenant_id AND pa.conversa_id = m.conversa_id AND pa.criada_em <= m.criada_em
                 ORDER BY pa.criada_em DESC LIMIT 1), false)::boolean AS usou_ferramenta,
       (SELECT pa.cliente_id FROM pedidos_agente_interno pa
        WHERE pa.tenant_id = m.tenant_id AND pa.mensagem_id = (
            SELECT q.id FROM chat_mensagens q
            WHERE q.tenant_id = m.tenant_id AND q.conversa_id = m.conversa_id AND NOT q.do_agente
              AND q.criada_em <= m.criada_em AND q.id <> m.id
            ORDER BY q.criada_em DESC LIMIT 1)) AS cliente_id
FROM chat_mensagens m
JOIN chat_participantes p ON p.tenant_id = m.tenant_id AND p.conversa_id = m.conversa_id AND p.usuario_id = sqlc.arg(usuario_id)
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.id = sqlc.arg(id) AND m.do_agente;

-- name: GravarCacoAvaliacao :one
INSERT INTO caco_avaliacoes (tenant_id, mensagem_id, usuario_id, nota, motivo)
VALUES (sqlc.arg(tenant_id), sqlc.arg(mensagem_id), sqlc.arg(usuario_id), sqlc.arg(nota), sqlc.narg(motivo))
ON CONFLICT (tenant_id, mensagem_id, usuario_id)
DO UPDATE SET nota = EXCLUDED.nota, motivo = EXCLUDED.motivo, atualizada_em = now()
RETURNING *;

-- name: EsquecerMemoriasDaAvaliacao :exec
-- Reavaliar troca o aprendizado: some a correção/acerto anterior da mesma resposta, da pessoa, do escritório ou do cliente
-- (na conversa com o Caco só há uma pessoa). A memória do cliente que a correção tinha trocado volta (spec 116, item 29).
WITH anterior AS (
    UPDATE caco_memorias c SET esquecida_em = now()
    WHERE c.tenant_id = sqlc.arg(tenant_id) AND (c.usuario_id = sqlc.arg(usuario_id) OR c.usuario_id IS NULL)
      AND c.origem_mensagem_id = sqlc.arg(mensagem_id) AND c.tipo IN ('correcao', 'acerto') AND c.esquecida_em IS NULL
    RETURNING c.id
)
UPDATE caco_memorias m SET esquecida_em = NULL, substituida_por = NULL
FROM anterior a
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.substituida_por = a.id;

-- name: EsquecerCorrecoes :exec
-- A resposta certa que já não vale na base some também da memória do escritório e da de quem a sugeriu (spec 116, item 28); ficam a do
-- cliente e a que só diz o que errou.
UPDATE caco_memorias SET esquecida_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND cliente_id IS NULL AND origem_mensagem_id = ANY (sqlc.arg(mensagens)::uuid[])
  AND tipo = 'correcao' AND strpos(texto, 'Resposta certa: ') > 0 AND esquecida_em IS NULL;

-- name: MemoriasMexidasDesde :many
-- Spec 115, item 6a: o que a pessoa guardou, trocou ou apagou das memórias dela desde @desde (o começo da ligação); o
-- resumo da ligação não guarda de novo.
SELECT texto FROM caco_memorias
WHERE tenant_id = sqlc.arg(tenant_id) AND usuario_id = sqlc.arg(usuario_id)
  AND GREATEST(criada_em, atualizada_em, esquecida_em) >= sqlc.arg(desde)::timestamptz
ORDER BY criada_em, id
LIMIT sqlc.arg(limite);

-- Registro das ferramentas que o agente interno executou (spec 089, item 7): nunca a pergunta.

-- name: GravarConsultaAgenteInterno :exec
INSERT INTO consultas_agente_interno (tenant_id, usuario_id, ferramenta, resultado, itens, fontes, motivo)
VALUES (sqlc.arg(tenant_id), sqlc.narg(usuario_id), sqlc.arg(ferramenta), sqlc.arg(resultado), sqlc.arg(itens), sqlc.arg(fontes)::text[],
        sqlc.narg(motivo));

-- name: ListarConsultasAgenteInterno :many
SELECT c.criada_em, COALESCE(u.nome, '')::text AS usuario, c.ferramenta, c.resultado, c.itens, c.fontes,
       (CASE WHEN c.resultado = 'negada' THEN COALESCE(c.motivo, '') ELSE '' END)::text AS motivo, c.parametros
FROM consultas_agente_interno c
LEFT JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.usuario_id
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(resultado)::text IS NULL OR c.resultado = sqlc.narg(resultado))
ORDER BY c.criada_em DESC, c.id DESC
LIMIT sqlc.arg(limite);

-- name: GravarConsultaRastreada :exec
-- Spec 094 ("Auditoria"): a consulta estruturada grava também a origem (caco ou http), a fotografia, os filtros
-- normalizados (só ids e valores do arquivo), a base, o total e a assinatura. Nunca a pergunta.
INSERT INTO consultas_agente_interno (tenant_id, usuario_id, ferramenta, resultado, itens, fontes, motivo,
                                      origem, fotografia_id, parametros, base, total, assinatura)
VALUES (sqlc.arg(tenant_id), sqlc.narg(usuario_id), sqlc.arg(ferramenta), sqlc.arg(resultado), sqlc.arg(itens),
        sqlc.arg(fontes)::text[], sqlc.narg(motivo), sqlc.arg(origem), sqlc.narg(fotografia_id), sqlc.narg(parametros),
        sqlc.narg(base), sqlc.narg(total), sqlc.narg(assinatura));

-- name: PedidosDaTroca :many
-- As falas de gente nas últimas @limite mensagens da conversa do Caco até @ate (inclusive), com as ferramentas do pedido
-- de cada uma. Sem pedido (a voz ao vivo), ou com o de uma fala anterior ainda aberto, não dá para saber o que o Caco leu.
-- @so_antes_da_fala deixa de fora as ferramentas que responderam a última fala dela: não podem ter ditado o que ela já tinha escrito
-- (spec 117).
WITH ultimas AS (
    SELECT m.id, m.do_agente, m.criada_em FROM chat_mensagens m
    WHERE m.tenant_id = @tenant_id AND m.conversa_id = @conversa_id
      AND (m.criada_em, m.id) <= (SELECT a.criada_em, a.id FROM chat_mensagens a
                                  WHERE a.tenant_id = @tenant_id AND a.conversa_id = @conversa_id AND a.id = @ate)
    ORDER BY m.criada_em DESC, m.id DESC
    LIMIT @limite
), fala AS (
    SELECT u.id FROM ultimas u WHERE NOT u.do_agente ORDER BY u.criada_em DESC, u.id DESC LIMIT 1
)
SELECT (p.id IS NOT NULL AND (p.resultado IS NOT NULL OR u.id = f.id))::boolean AS tem_pedido,
    (CASE WHEN @so_antes_da_fala::boolean AND u.id = f.id THEN '{}' ELSE COALESCE(p.ferramentas, '{}') END)::text[] AS ferramentas
FROM ultimas u
CROSS JOIN fala f
LEFT JOIN pedidos_agente_interno p ON p.tenant_id = @tenant_id AND p.mensagem_id = u.id
WHERE NOT u.do_agente;

-- name: FontesLidasNaTroca :many
-- As fontes da base que a pessoa recebeu desde a primeira das últimas @limite mensagens da conversa até @ate. A consulta não
-- guarda o pedido: outra conversa dela no mesmo intervalo também conta, para o lado seguro. @so_antes_da_fala deixa de fora o que
-- foi lido depois da última fala dela: a busca que respondeu a fala não pode ter ditado o que ela já tinha escrito (spec 117).
SELECT DISTINCT unnest(c.fontes)::text AS fonte
FROM consultas_agente_interno c
WHERE c.tenant_id = @tenant_id AND c.usuario_id = @usuario_id AND c.criada_em >= (
    SELECT min(u.criada_em) FROM (
        SELECT m.criada_em FROM chat_mensagens m
        WHERE m.tenant_id = @tenant_id AND m.conversa_id = @conversa_id
          AND (m.criada_em, m.id) <= (SELECT a.criada_em, a.id FROM chat_mensagens a
                                      WHERE a.tenant_id = @tenant_id AND a.conversa_id = @conversa_id AND a.id = @ate)
        ORDER BY m.criada_em DESC, m.id DESC
        LIMIT @limite) u)
  AND (NOT @so_antes_da_fala::boolean OR c.criada_em < COALESCE((
    SELECT max(f.criada_em) FROM chat_mensagens f
    WHERE f.tenant_id = @tenant_id AND f.conversa_id = @conversa_id AND NOT f.do_agente
      AND (f.criada_em, f.id) <= (SELECT a.criada_em, a.id FROM chat_mensagens a
                                  WHERE a.tenant_id = @tenant_id AND a.conversa_id = @conversa_id AND a.id = @ate)), 'infinity'));

-- name: TravarPesquisasWebCaco :exec
-- Spec 107, item 13. Primeiro comando da transação que reserva: um por vez no tenant, para a conta do dia ver o que o
-- outro acabou de gravar (Read Committed tira foto nova a cada comando). Solta no fim da transação.
SELECT pg_advisory_xact_lock(hashtextextended('pesquisas_web_caco:' || sqlc.arg(tenant_id)::uuid::text, 0));

-- name: ReservarPesquisaWebCaco :execrows
-- 0 linhas: o tenant já fez o máximo do dia (São Paulo) ou o pedido já pesquisou. A recusada não conta no dia, e o job
-- repetido pode pesquisar no lugar dela (spec 115, item 10).
INSERT INTO pesquisas_web_caco (tenant_id, pedido_id, usuario_id, tema)
SELECT @tenant_id::uuid, @pedido_id::uuid, @usuario_id::uuid, @tema::text
WHERE (SELECT count(*) FROM pesquisas_web_caco p
       WHERE p.tenant_id = @tenant_id AND p.resultado <> 'recusada'
         AND p.criada_em >= date_trunc('day', now(), 'America/Sao_Paulo')) < @maximo::bigint
ON CONFLICT (tenant_id, pedido_id) DO UPDATE SET resultado = 'iniciada', motivo = NULL, tema = EXCLUDED.tema, criada_em = EXCLUDED.criada_em
WHERE pesquisas_web_caco.resultado = 'recusada';

-- name: RecusarPesquisaWebCaco :execrows
-- Só o motivo, nunca o texto (spec 115, item 10). 0 linhas: o pedido já tinha pesquisado (job repetido) e a linha dele fica.
INSERT INTO pesquisas_web_caco (tenant_id, pedido_id, usuario_id, resultado, motivo)
VALUES (@tenant_id, @pedido_id, @usuario_id, 'recusada', @motivo::text)
ON CONFLICT (tenant_id, pedido_id) DO UPDATE SET motivo = EXCLUDED.motivo
WHERE pesquisas_web_caco.resultado = 'recusada';

-- name: ListarPesquisasWeb :many
-- Spec 115, itens 11 e 12b, e spec 116, item 14: as mais novas do tenant, as do chat, as dos documentos e as consultas a julgado e a
-- lei (@ferramentas) juntas, para a direção. O corte em cada uma é pelo índice (tenant_id, criada_em). A consulta volta como o
-- registro a guarda; quem a traduz é o pacote pesquisas.
(SELECT 'chat'::text AS origem, c.pedido_id AS id, c.usuario_id, c.tema, '{}'::text[] AS termos, c.resultado, c.motivo, c.buscas,
        c.enderecos, c.dur_ms, c.custo_centavos::float8 AS custo_centavos, c.criada_em, ''::text AS ferramenta, 0::integer AS itens,
        NULL::jsonb AS parametros
 FROM pesquisas_web_caco c
 WHERE c.tenant_id = @tenant_id
 ORDER BY c.criada_em DESC, c.pedido_id DESC
 LIMIT 100)
UNION ALL
(SELECT d.origem, d.id, d.usuario_id, NULL, d.termos, d.resultado, NULL, d.buscas, d.enderecos, d.dur_ms, d.custo_centavos::float8, d.criada_em,
        '', 0, NULL
 FROM pesquisas_web_documentos d
 WHERE d.tenant_id = @tenant_id
 ORDER BY d.criada_em DESC, d.id DESC
 LIMIT 100)
UNION ALL
(SELECT 'tribunal', t.id, t.usuario_id, NULL, '{}', t.resultado, t.motivo, 0, '{}', 0, 0, t.criada_em, t.ferramenta, t.itens, t.parametros
 FROM consultas_agente_interno t
 WHERE t.tenant_id = @tenant_id AND t.ferramenta = ANY(@ferramentas::text[]) AND t.resultado <> 'negada'
 ORDER BY t.criada_em DESC, t.id DESC
 LIMIT 100)
ORDER BY criada_em DESC, id DESC
LIMIT 100;

-- name: GravarPesquisaWebDocumento :exec
-- Spec 115, item 12b: uma linha por chamada ao provedor, depois da resposta; os termos chegam já tarjados.
INSERT INTO pesquisas_web_documentos (tenant_id, usuario_id, origem, onde, termos, resultado, buscas, enderecos, dur_ms, custo_centavos)
VALUES (@tenant_id, @usuario_id, @origem, @onde, @termos, @resultado, @buscas::bigint, @enderecos, @dur_ms::bigint, @custo_centavos::float8);

-- name: ConcluirPesquisaWebCaco :exec
UPDATE pesquisas_web_caco
SET resultado = @resultado, buscas = @buscas::bigint, enderecos = @enderecos::text[], dur_ms = @dur_ms::bigint,
    custo_centavos = @custo_centavos::float8
WHERE tenant_id = @tenant_id AND pedido_id = @pedido_id AND resultado = 'iniciada';
