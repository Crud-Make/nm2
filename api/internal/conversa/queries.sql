-- name: GarantirConversa :one
-- Uma conversa por contato, canal e número de WhatsApp (nulo no Instagram; o UNIQUE trata os nulos como iguais).
INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, canal_whatsapp_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(contato_id), sqlc.arg(canal), sqlc.arg(ultima_mensagem_em),
        sqlc.narg(canal_whatsapp_id))
ON CONFLICT (tenant_id, contato_id, canal, canal_whatsapp_id) DO UPDATE SET canal = EXCLUDED.canal
RETURNING id;

-- name: InserirMensagem :one
-- Recebida é sempre do cliente; enviada leva o autor que o chamador souber (nulo: enviada fora do sistema).
-- Sem linha de volta (pgx.ErrNoRows): o id externo já existia.
INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em,
                       autor, enviada_por)
VALUES (sqlc.arg(tenant_id), sqlc.arg(conversa_id), sqlc.arg(canal), sqlc.arg(id_externo)::text, sqlc.arg(direcao),
        sqlc.arg(tipo), sqlc.arg(conteudo), sqlc.arg(status), sqlc.arg(enviada_em),
        CASE WHEN sqlc.arg(direcao)::text = 'entrada' THEN 'cliente' ELSE sqlc.narg(autor)::text END,
        sqlc.narg(enviada_por))
ON CONFLICT (tenant_id, canal, id_externo) DO NOTHING
RETURNING id;

-- name: AtualizarPorRecebida :exec
UPDATE conversas
SET previa             = CASE WHEN sqlc.arg(enviada_em) >= ultima_mensagem_em THEN sqlc.arg(previa) ELSE previa END,
    ultima_mensagem_em = GREATEST(ultima_mensagem_em, sqlc.arg(enviada_em)),
    janela_aberta_ate  = GREATEST(janela_aberta_ate, sqlc.arg(janela_aberta_ate)),
    nao_lidas          = nao_lidas + 1,
    arquivada_em       = NULL -- arquivada volta sozinha com mensagem nova do cliente, como no WhatsApp
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: AvancarStatus :execrows
UPDATE mensagens
SET status = sqlc.arg(status), erro_codigo = sqlc.narg(erro_codigo)
WHERE tenant_id = sqlc.arg(tenant_id) AND canal = sqlc.arg(canal) AND id_externo = sqlc.arg(id_externo)::text
  AND direcao = 'saida'
  AND status <> 'falhou'
  AND (sqlc.arg(status)::text = 'falhou'
       OR array_position(ARRAY['na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada'], status)
        < array_position(ARRAY['na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada'], sqlc.arg(status)::text));

-- name: AtualizarPorEnviada :exec
UPDATE conversas
SET previa             = CASE WHEN sqlc.arg(enviada_em) >= ultima_mensagem_em THEN sqlc.arg(previa) ELSE previa END,
    ultima_mensagem_em = GREATEST(ultima_mensagem_em, sqlc.arg(enviada_em))
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: MarcarLidasAte :execrows
UPDATE mensagens m SET status = 'lida'
FROM mensagens alvo
WHERE alvo.tenant_id = sqlc.arg(tenant_id) AND alvo.canal = sqlc.arg(canal) AND alvo.id_externo = sqlc.arg(id_externo)::text
  AND m.tenant_id = alvo.tenant_id AND m.conversa_id = alvo.conversa_id
  AND m.direcao = 'saida' AND m.enviada_em <= alvo.enviada_em
  AND m.status IN ('na_fila', 'enviando', 'enviada', 'entregue');

-- name: ApagarConteudo :execrows
UPDATE mensagens SET tipo = 'apagada', conteudo = '{}'::jsonb
WHERE tenant_id = sqlc.arg(tenant_id) AND canal = sqlc.arg(canal) AND id_externo = sqlc.arg(id_externo)::text;

-- name: Reagir :execrows
UPDATE mensagens SET reacao = sqlc.narg(reacao)
WHERE tenant_id = sqlc.arg(tenant_id) AND canal = sqlc.arg(canal) AND id_externo = sqlc.arg(id_externo)::text;

-- name: Avisar :exec
SELECT pg_notify('conversas', json_build_object(
           'tenantId', tenant_id, 'conversaId', conversa_id, 'tipo', sqlc.arg(tipo)::text)::text)
FROM mensagens
WHERE tenant_id = sqlc.arg(tenant_id) AND canal = sqlc.arg(canal) AND id_externo = sqlc.arg(id_externo)::text;

-- name: ListarConversas :many
-- Abas Todas, Minhas (assumida_por) e Automático (atendimento 'ia'). Sem cursor, a tela manda ('infinity', uuid
-- máximo): a comparação de tupla segue usando o índice. Etiquetas nulas = sem filtro; modo_ou troca @> (todas) por &&.
-- ListarConversas, ListarParadas, ListarFila e VerConversa devolvem as mesmas colunas: as Row convertem entre si.
-- Spec 015: texto vazio em ultima_real_direcao, parada_faixa e parada_motivo = ausente (o sqlc não marca nulo o que vem
-- de LATERAL e o pgx não lê NULL em string).
SELECT c.id, c.canal, c.previa, c.nao_lidas, c.ultima_mensagem_em, c.contato_id,
       ct.nome AS contato_nome, ct.id_externo AS contato_id_externo, ct.cpf_final AS contato_cpf_final,
       c.atendimento, c.motivo, c.aguardando_desde, c.assumida_por, c.janela_aberta_ate,
       (ct.bloqueado_em IS NOT NULL)::bool AS cliente_bloqueado, c.origem, c.etiquetas, c.canal_whatsapp_id,
       tc.tipo_contato, ur.enviada_em AS ultima_real_em, COALESCE(ur.direcao, '') AS ultima_real_direcao, re.fim AS reuniao_fim,
       COALESCE(pa.faixa, '') AS parada_faixa, pa.desde AS parada_desde, COALESCE(pa.motivo, '') AS parada_motivo,
       c.agente_id, ag.nome AS agente_nome,
       (c.fixada_em IS NOT NULL)::bool AS fixada, c.favorita,
       (c.silenciada AND (c.silenciada_ate IS NULL OR c.silenciada_ate > now()))::bool AS silenciada,
       (CASE WHEN c.silenciada THEN c.silenciada_ate END)::timestamptz AS silenciada_ate, (c.arquivada_em IS NOT NULL)::bool AS arquivada,
       c.marcada_nao_lida
FROM conversas c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
-- Spec 029: o nome do agente criado da conversa; lê agentes (dono: agente) só para mostrar, como o JOIN em contatos.
LEFT JOIN agentes ag ON ag.tenant_id = c.tenant_id AND ag.id = c.agente_id
CROSS JOIN LATERAL (
    SELECT (CASE WHEN EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = c.tenant_id AND p.contato_id = c.contato_id)
                 THEN 'cliente' ELSE 'lead' END)::text AS tipo_contato) tc
LEFT JOIN LATERAL (
    -- Última mensagem real (spec 015, item 6): lista positiva, para registro do sistema nunca zerar o relógio.
    SELECT m.enviada_em, m.direcao FROM mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id
      AND m.direcao IN ('entrada', 'saida')
      AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                     'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
    ORDER BY m.enviada_em DESC
    LIMIT 1) ur ON true
LEFT JOIN LATERAL (
    SELECT max(r.fim)::timestamptz AS fim FROM reunioes r
    WHERE r.tenant_id = c.tenant_id AND r.conversa_id = c.id AND r.status = 'marcada') re ON true
CROSS JOIN LATERAL (
    -- Faixas do item 7 e reunião do item 9 (fim há menos de uma janela protege); sem mensagem real nunca para (item 12).
    SELECT f.faixa::text AS faixa,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN re.fim ELSE ur.enviada_em END)::timestamptz AS desde,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN 'reuniao_sem_retorno' ELSE 'silencio' END)::text AS motivo
    FROM (SELECT CASE
                     WHEN ur.enviada_em IS NULL OR re.fim > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em <= re.fim THEN 'critica'
                     WHEN ur.enviada_em > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em >= now() - 3 * sqlc.arg(janela)::interval THEN 'em_risco'
                     ELSE 'critica'
                 END AS faixa,
                 COALESCE(ur.enviada_em <= re.fim, false) AS reuniao) f) pa
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(canal)::text IS NULL OR c.canal = sqlc.narg(canal)::text)
  AND (NOT sqlc.arg(so_nao_lidas)::bool OR c.nao_lidas > 0 OR c.marcada_nao_lida)
  AND (NOT sqlc.arg(so_favoritas)::bool OR c.favorita)
  AND (NOT sqlc.arg(so_esperando)::bool OR ur.direcao = 'entrada')
  AND (c.arquivada_em IS NOT NULL) = sqlc.arg(arquivadas)::bool
  AND (sqlc.narg(tipo)::text IS NULL OR tc.tipo_contato = sqlc.narg(tipo)::text)
  AND (sqlc.narg(busca)::text IS NULL OR nome_normalizado(c.previa) LIKE '%' || nome_normalizado(sqlc.narg(busca)::text) || '%'
       OR nome_normalizado(ct.nome) LIKE '%' || nome_normalizado(sqlc.narg(busca)::text) || '%'
       OR (sqlc.narg(digitos)::text IS NOT NULL AND ct.id_externo LIKE '%' || sqlc.narg(digitos)::text || '%'))
  AND (sqlc.narg(atendimento)::text IS NULL OR c.atendimento = sqlc.narg(atendimento)::text)
  AND (sqlc.narg(assumida_por)::uuid IS NULL OR c.assumida_por = sqlc.narg(assumida_por)::uuid)
  AND (sqlc.narg(numero)::uuid IS NULL OR c.canal_whatsapp_id = sqlc.narg(numero)::uuid)
  AND (sqlc.narg(etiquetas)::text[] IS NULL
       OR (sqlc.arg(modo_ou)::bool AND c.etiquetas && sqlc.narg(etiquetas)::text[])
       OR (NOT sqlc.arg(modo_ou)::bool AND c.etiquetas @> sqlc.narg(etiquetas)::text[]))
  -- Spec 021, filtro "Com consulta aberta": lê consultas (dono: agente) só para filtrar, como o JOIN em contatos;
  -- usa o índice único parcial uq_consultas_aberta.
  AND (NOT sqlc.arg(com_consulta)::bool OR EXISTS (
       SELECT 1 FROM consultas q
       WHERE q.tenant_id = c.tenant_id AND q.conversa_id = c.id AND q.status IN ('aguardando_equipe', 'aguardando_cliente')))
  -- Filtro "Agente" (spec 029): usa idx_conversas_tenant_id_agente_id.
  AND (sqlc.narg(agente)::uuid IS NULL OR c.agente_id = sqlc.narg(agente)::uuid)
  -- Fixadas primeiro (NM ONE): a marca entra na tupla do cursor.
  AND (c.fixada_em IS NOT NULL, c.ultima_mensagem_em, c.id)
      < (sqlc.arg(cursor_fixada)::bool, sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
ORDER BY (c.fixada_em IS NOT NULL) DESC, c.ultima_mensagem_em DESC, c.id DESC
LIMIT sqlc.arg(limite);

-- name: ListarParadas :many
-- Filtro "Paradas" (spec 015, item 10): crítica primeiro e, na faixa, a mais fria primeiro; mesmas colunas da
-- ListarConversas. Sem cursor, a tela manda (true, '-infinity', uuid zero).
SELECT c.id, c.canal, c.previa, c.nao_lidas, c.ultima_mensagem_em, c.contato_id,
       ct.nome AS contato_nome, ct.id_externo AS contato_id_externo, ct.cpf_final AS contato_cpf_final,
       c.atendimento, c.motivo, c.aguardando_desde, c.assumida_por, c.janela_aberta_ate,
       (ct.bloqueado_em IS NOT NULL)::bool AS cliente_bloqueado, c.origem, c.etiquetas, c.canal_whatsapp_id,
       tc.tipo_contato, ur.enviada_em AS ultima_real_em, COALESCE(ur.direcao, '') AS ultima_real_direcao, re.fim AS reuniao_fim,
       COALESCE(pa.faixa, '') AS parada_faixa, pa.desde AS parada_desde, COALESCE(pa.motivo, '') AS parada_motivo,
       c.agente_id, ag.nome AS agente_nome,
       (c.fixada_em IS NOT NULL)::bool AS fixada, c.favorita,
       (c.silenciada AND (c.silenciada_ate IS NULL OR c.silenciada_ate > now()))::bool AS silenciada,
       (CASE WHEN c.silenciada THEN c.silenciada_ate END)::timestamptz AS silenciada_ate, (c.arquivada_em IS NOT NULL)::bool AS arquivada,
       c.marcada_nao_lida
FROM conversas c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
-- Spec 029: o nome do agente criado da conversa; lê agentes (dono: agente) só para mostrar, como o JOIN em contatos.
LEFT JOIN agentes ag ON ag.tenant_id = c.tenant_id AND ag.id = c.agente_id
CROSS JOIN LATERAL (
    SELECT (CASE WHEN EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = c.tenant_id AND p.contato_id = c.contato_id)
                 THEN 'cliente' ELSE 'lead' END)::text AS tipo_contato) tc
LEFT JOIN LATERAL (
    -- Última mensagem real (spec 015, item 6): lista positiva, para registro do sistema nunca zerar o relógio.
    SELECT m.enviada_em, m.direcao FROM mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id
      AND m.direcao IN ('entrada', 'saida')
      AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                     'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
    ORDER BY m.enviada_em DESC
    LIMIT 1) ur ON true
LEFT JOIN LATERAL (
    SELECT max(r.fim)::timestamptz AS fim FROM reunioes r
    WHERE r.tenant_id = c.tenant_id AND r.conversa_id = c.id AND r.status = 'marcada') re ON true
CROSS JOIN LATERAL (
    -- Faixas do item 7 e reunião do item 9 (fim há menos de uma janela protege); sem mensagem real nunca para (item 12).
    SELECT f.faixa::text AS faixa,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN re.fim ELSE ur.enviada_em END)::timestamptz AS desde,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN 'reuniao_sem_retorno' ELSE 'silencio' END)::text AS motivo
    FROM (SELECT CASE
                     WHEN ur.enviada_em IS NULL OR re.fim > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em <= re.fim THEN 'critica'
                     WHEN ur.enviada_em > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em >= now() - 3 * sqlc.arg(janela)::interval THEN 'em_risco'
                     ELSE 'critica'
                 END AS faixa,
                 COALESCE(ur.enviada_em <= re.fim, false) AS reuniao) f) pa
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(canal)::text IS NULL OR c.canal = sqlc.narg(canal)::text)
  AND (NOT sqlc.arg(so_nao_lidas)::bool OR c.nao_lidas > 0 OR c.marcada_nao_lida)
  AND (NOT sqlc.arg(so_favoritas)::bool OR c.favorita)
  AND (NOT sqlc.arg(so_esperando)::bool OR ur.direcao = 'entrada')
  AND (c.arquivada_em IS NOT NULL) = sqlc.arg(arquivadas)::bool
  AND (sqlc.narg(tipo)::text IS NULL OR tc.tipo_contato = sqlc.narg(tipo)::text)
  AND pa.faixa IS NOT NULL
  AND (sqlc.narg(atendimento)::text IS NULL OR c.atendimento = sqlc.narg(atendimento)::text)
  AND (sqlc.narg(assumida_por)::uuid IS NULL OR c.assumida_por = sqlc.narg(assumida_por)::uuid)
  AND (sqlc.narg(numero)::uuid IS NULL OR c.canal_whatsapp_id = sqlc.narg(numero)::uuid)
  AND (sqlc.narg(etiquetas)::text[] IS NULL
       OR (sqlc.arg(modo_ou)::bool AND c.etiquetas && sqlc.narg(etiquetas)::text[])
       OR (NOT sqlc.arg(modo_ou)::bool AND c.etiquetas @> sqlc.narg(etiquetas)::text[]))
  -- Filtro "Com consulta aberta" (spec 021), igual ao da ListarConversas.
  AND (NOT sqlc.arg(com_consulta)::bool OR EXISTS (
       SELECT 1 FROM consultas q
       WHERE q.tenant_id = c.tenant_id AND q.conversa_id = c.id AND q.status IN ('aguardando_equipe', 'aguardando_cliente')))
  -- Filtro "Agente" (spec 029): usa idx_conversas_tenant_id_agente_id.
  AND (sqlc.narg(agente)::uuid IS NULL OR c.agente_id = sqlc.narg(agente)::uuid)
  AND (sqlc.narg(busca)::text IS NULL OR nome_normalizado(c.previa) LIKE '%' || nome_normalizado(sqlc.narg(busca)::text) || '%'
       OR nome_normalizado(ct.nome) LIKE '%' || nome_normalizado(sqlc.narg(busca)::text) || '%'
       OR (sqlc.narg(digitos)::text IS NOT NULL AND ct.id_externo LIKE '%' || sqlc.narg(digitos)::text || '%'))
  AND ((pa.faixa = 'critica') < sqlc.arg(cursor_critica)::bool
       OR ((pa.faixa = 'critica') = sqlc.arg(cursor_critica)::bool
           AND (pa.desde, c.id) > (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)))
ORDER BY (pa.faixa = 'critica') DESC, pa.desde, c.id
LIMIT sqlc.arg(limite);

-- name: ListarFila :many
-- Quem espera há mais tempo primeiro. Sem cursor, a tela manda ('-infinity', uuid zero).
SELECT c.id, c.canal, c.previa, c.nao_lidas, c.ultima_mensagem_em, c.contato_id,
       ct.nome AS contato_nome, ct.id_externo AS contato_id_externo, ct.cpf_final AS contato_cpf_final,
       c.atendimento, c.motivo, c.aguardando_desde, c.assumida_por, c.janela_aberta_ate,
       (ct.bloqueado_em IS NOT NULL)::bool AS cliente_bloqueado, c.origem, c.etiquetas, c.canal_whatsapp_id,
       tc.tipo_contato, ur.enviada_em AS ultima_real_em, COALESCE(ur.direcao, '') AS ultima_real_direcao, re.fim AS reuniao_fim,
       COALESCE(pa.faixa, '') AS parada_faixa, pa.desde AS parada_desde, COALESCE(pa.motivo, '') AS parada_motivo,
       c.agente_id, ag.nome AS agente_nome,
       (c.fixada_em IS NOT NULL)::bool AS fixada, c.favorita,
       (c.silenciada AND (c.silenciada_ate IS NULL OR c.silenciada_ate > now()))::bool AS silenciada,
       (CASE WHEN c.silenciada THEN c.silenciada_ate END)::timestamptz AS silenciada_ate, (c.arquivada_em IS NOT NULL)::bool AS arquivada,
       c.marcada_nao_lida
FROM conversas c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
-- Spec 029: o nome do agente criado da conversa; lê agentes (dono: agente) só para mostrar, como o JOIN em contatos.
LEFT JOIN agentes ag ON ag.tenant_id = c.tenant_id AND ag.id = c.agente_id
CROSS JOIN LATERAL (
    SELECT (CASE WHEN EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = c.tenant_id AND p.contato_id = c.contato_id)
                 THEN 'cliente' ELSE 'lead' END)::text AS tipo_contato) tc
LEFT JOIN LATERAL (
    -- Última mensagem real (spec 015, item 6): lista positiva, para registro do sistema nunca zerar o relógio.
    SELECT m.enviada_em, m.direcao FROM mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id
      AND m.direcao IN ('entrada', 'saida')
      AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                     'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
    ORDER BY m.enviada_em DESC
    LIMIT 1) ur ON true
LEFT JOIN LATERAL (
    SELECT max(r.fim)::timestamptz AS fim FROM reunioes r
    WHERE r.tenant_id = c.tenant_id AND r.conversa_id = c.id AND r.status = 'marcada') re ON true
CROSS JOIN LATERAL (
    -- Faixas do item 7 e reunião do item 9 (fim há menos de uma janela protege); sem mensagem real nunca para (item 12).
    SELECT f.faixa::text AS faixa,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN re.fim ELSE ur.enviada_em END)::timestamptz AS desde,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN 'reuniao_sem_retorno' ELSE 'silencio' END)::text AS motivo
    FROM (SELECT CASE
                     WHEN ur.enviada_em IS NULL OR re.fim > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em <= re.fim THEN 'critica'
                     WHEN ur.enviada_em > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em >= now() - 3 * sqlc.arg(janela)::interval THEN 'em_risco'
                     ELSE 'critica'
                 END AS faixa,
                 COALESCE(ur.enviada_em <= re.fim, false) AS reuniao) f) pa
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND c.atendimento = 'aguardando_humano'
  AND (sqlc.narg(canal)::text IS NULL OR c.canal = sqlc.narg(canal)::text)
  AND (NOT sqlc.arg(so_nao_lidas)::bool OR c.nao_lidas > 0 OR c.marcada_nao_lida)
  AND (NOT sqlc.arg(so_favoritas)::bool OR c.favorita)
  AND (NOT sqlc.arg(so_esperando)::bool OR ur.direcao = 'entrada')
  AND (c.arquivada_em IS NOT NULL) = sqlc.arg(arquivadas)::bool
  AND (sqlc.narg(tipo)::text IS NULL OR tc.tipo_contato = sqlc.narg(tipo)::text)
  AND (sqlc.narg(busca)::text IS NULL OR nome_normalizado(c.previa) LIKE '%' || nome_normalizado(sqlc.narg(busca)::text) || '%'
       OR nome_normalizado(ct.nome) LIKE '%' || nome_normalizado(sqlc.narg(busca)::text) || '%'
       OR (sqlc.narg(digitos)::text IS NOT NULL AND ct.id_externo LIKE '%' || sqlc.narg(digitos)::text || '%'))
  AND (sqlc.narg(numero)::uuid IS NULL OR c.canal_whatsapp_id = sqlc.narg(numero)::uuid)
  AND (sqlc.narg(etiquetas)::text[] IS NULL
       OR (sqlc.arg(modo_ou)::bool AND c.etiquetas && sqlc.narg(etiquetas)::text[])
       OR (NOT sqlc.arg(modo_ou)::bool AND c.etiquetas @> sqlc.narg(etiquetas)::text[]))
  -- Filtro "Com consulta aberta" (spec 021), igual ao da ListarConversas.
  AND (NOT sqlc.arg(com_consulta)::bool OR EXISTS (
       SELECT 1 FROM consultas q
       WHERE q.tenant_id = c.tenant_id AND q.conversa_id = c.id AND q.status IN ('aguardando_equipe', 'aguardando_cliente')))
  -- Filtro "Agente" (spec 029): usa idx_conversas_tenant_id_agente_id.
  AND (sqlc.narg(agente)::uuid IS NULL OR c.agente_id = sqlc.narg(agente)::uuid)
  AND (c.aguardando_desde, c.id) > (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
ORDER BY c.aguardando_desde, c.id
LIMIT sqlc.arg(limite);

-- name: VerConversa :one
SELECT c.id, c.canal, c.previa, c.nao_lidas, c.ultima_mensagem_em, c.contato_id,
       ct.nome AS contato_nome, ct.id_externo AS contato_id_externo, ct.cpf_final AS contato_cpf_final,
       c.atendimento, c.motivo, c.aguardando_desde, c.assumida_por, c.janela_aberta_ate,
       (ct.bloqueado_em IS NOT NULL)::bool AS cliente_bloqueado, c.origem, c.etiquetas, c.canal_whatsapp_id,
       tc.tipo_contato, ur.enviada_em AS ultima_real_em, COALESCE(ur.direcao, '') AS ultima_real_direcao, re.fim AS reuniao_fim,
       COALESCE(pa.faixa, '') AS parada_faixa, pa.desde AS parada_desde, COALESCE(pa.motivo, '') AS parada_motivo,
       c.agente_id, ag.nome AS agente_nome,
       (c.fixada_em IS NOT NULL)::bool AS fixada, c.favorita,
       (c.silenciada AND (c.silenciada_ate IS NULL OR c.silenciada_ate > now()))::bool AS silenciada,
       (CASE WHEN c.silenciada THEN c.silenciada_ate END)::timestamptz AS silenciada_ate, (c.arquivada_em IS NOT NULL)::bool AS arquivada,
       c.marcada_nao_lida
FROM conversas c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
-- Spec 029: o nome do agente criado da conversa; lê agentes (dono: agente) só para mostrar, como o JOIN em contatos.
LEFT JOIN agentes ag ON ag.tenant_id = c.tenant_id AND ag.id = c.agente_id
CROSS JOIN LATERAL (
    SELECT (CASE WHEN EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = c.tenant_id AND p.contato_id = c.contato_id)
                 THEN 'cliente' ELSE 'lead' END)::text AS tipo_contato) tc
LEFT JOIN LATERAL (
    -- Última mensagem real (spec 015, item 6): lista positiva, para registro do sistema nunca zerar o relógio.
    SELECT m.enviada_em, m.direcao FROM mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id
      AND m.direcao IN ('entrada', 'saida')
      AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                     'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
    ORDER BY m.enviada_em DESC
    LIMIT 1) ur ON true
LEFT JOIN LATERAL (
    SELECT max(r.fim)::timestamptz AS fim FROM reunioes r
    WHERE r.tenant_id = c.tenant_id AND r.conversa_id = c.id AND r.status = 'marcada') re ON true
CROSS JOIN LATERAL (
    -- Faixas do item 7 e reunião do item 9 (fim há menos de uma janela protege); sem mensagem real nunca para (item 12).
    SELECT f.faixa::text AS faixa,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN re.fim ELSE ur.enviada_em END)::timestamptz AS desde,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN 'reuniao_sem_retorno' ELSE 'silencio' END)::text AS motivo
    FROM (SELECT CASE
                     WHEN ur.enviada_em IS NULL OR re.fim > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em <= re.fim THEN 'critica'
                     WHEN ur.enviada_em > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em >= now() - 3 * sqlc.arg(janela)::interval THEN 'em_risco'
                     ELSE 'critica'
                 END AS faixa,
                 COALESCE(ur.enviada_em <= re.fim, false) AS reuniao) f) pa
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(id);

-- name: AssumirConversa :one
-- Sem linha de volta: outro atendente assumiu antes (ou a conversa não existe; VerConversa diz qual).
UPDATE conversas
SET atendimento = 'humano', assumida_por = sqlc.arg(usuario_id)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
  AND (atendimento <> 'humano' OR assumida_por = sqlc.arg(usuario_id))
RETURNING id;

-- name: DevolverConversa :one
-- Só quem assumiu devolve; sem linha de volta, VerConversa diz o estado atual.
UPDATE conversas
SET atendimento = 'ia', assumida_por = NULL, motivo = NULL, aguardando_desde = NULL
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
  AND atendimento = 'humano' AND assumida_por = sqlc.arg(usuario_id)
RETURNING id;

-- name: ListarMensagens :many
-- A mídia vem do módulo midia (MidiasDasMensagens), numa consulta só para a página.
SELECT id, id_externo, direcao, tipo, conteudo, status, reacao, enviada_em, autor, enviada_por,
       erro_codigo, erro_motivo
FROM mensagens
WHERE tenant_id = sqlc.arg(tenant_id) AND conversa_id = sqlc.arg(conversa_id)
  AND (enviada_em, id) < (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
ORDER BY enviada_em DESC, id DESC
LIMIT sqlc.arg(limite);

-- name: MarcarLida :one
-- O SELECT vê a foto de antes do UPDATE: por isso as não lidas saem do CASE.
WITH lida AS (
    UPDATE conversas u SET nao_lidas = 0
    WHERE u.tenant_id = sqlc.arg(tenant_id) AND u.id = sqlc.arg(id)
      AND u.ultima_mensagem_em <= sqlc.arg(vista_ate)::timestamptz AND u.nao_lidas > 0
    RETURNING u.id
)
SELECT (CASE WHEN lida.id IS NULL THEN c.nao_lidas ELSE 0 END)::int AS nao_lidas,
       (lida.id IS NOT NULL)::bool AS zerou
FROM conversas c
LEFT JOIN lida ON lida.id = c.id
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(id);

-- name: AvisarConversa :exec
SELECT pg_notify('conversas', json_build_object(
           'tenantId', sqlc.arg(tenant_id)::uuid, 'conversaId', sqlc.arg(conversa_id)::uuid, 'tipo', sqlc.arg(tipo)::text)::text);

-- name: InserirEnviando :one
-- Só quem assumiu e com a janela aberta (template ignora a janela: é o que sai quando ela fechou): sem linha de volta, ou a chave já existia (MensagemPorChave) ou a
-- conversa não deixa enviar (VerConversa diz por quê). O canal vem da conversa, que também prova o tenant.
INSERT INTO mensagens (tenant_id, conversa_id, canal, direcao, tipo, conteudo, status, enviada_em, autor,
                       enviada_por, chave_idempotencia)
SELECT c.tenant_id, c.id, c.canal, 'saida', sqlc.arg(tipo), sqlc.arg(conteudo), 'enviando', now(), 'humano',
       sqlc.arg(enviada_por)::uuid, sqlc.arg(chave_idempotencia)::uuid
FROM conversas c
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(conversa_id)
  AND c.atendimento = 'humano' AND c.assumida_por = sqlc.arg(enviada_por)::uuid
  AND (sqlc.arg(ignora_janela)::boolean OR c.janela_aberta_ate > now())
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id, canal, enviada_em;

-- name: MensagemPorChave :one
SELECT id, conversa_id, id_externo, direcao, tipo, conteudo, status, reacao, enviada_em, autor, enviada_por,
       erro_codigo, erro_motivo
FROM mensagens
WHERE tenant_id = sqlc.arg(tenant_id) AND chave_idempotencia = sqlc.arg(chave_idempotencia)::uuid;

-- name: RetomarFalhou :execrows
-- A mesma chave depois de falhar tenta de novo; 0 linhas = outro pedido já retomou ou não falhou. Sai o id da tentativa
-- anterior, para o aviso atrasado dela não derrubar esta, e criada_em recomeça, para o FalharPresas contar desta. O
-- conteúdo é o que sai agora: na retomada, o turno do agente pode escrever outro texto.
UPDATE mensagens SET status = 'enviando', erro_codigo = NULL, erro_motivo = NULL, id_externo = NULL, criada_em = now(),
                     conteudo = sqlc.arg(conteudo)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND status = 'falhou';

-- name: MarcarEnviada :execrows
UPDATE mensagens SET status = 'enviada', id_externo = sqlc.arg(id_externo)::text
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND status = 'enviando';

-- name: MarcarFalhou :execrows
UPDATE mensagens SET status = 'falhou', erro_codigo = sqlc.narg(erro_codigo), erro_motivo = sqlc.arg(erro_motivo)::text
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND status = 'enviando';

-- name: FecharJanela :exec
-- Erro 131047 da Meta: a janela de 24 h já fechou, mesmo que o banco ainda a ache aberta.
UPDATE conversas SET janela_aberta_ate = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND janela_aberta_ate > now();

-- name: ApagarEco :execrows
-- O eco do Instagram da nossa enviada pode chegar antes do MarcarEnviada e virar outra linha (sem chave): sai, e
-- fica a nossa, com autor e enviada_por. Chamar na mesma transação, logo antes do MarcarEnviada.
DELETE FROM mensagens
WHERE tenant_id = sqlc.arg(tenant_id) AND canal = sqlc.arg(canal) AND id_externo = sqlc.arg(id_externo)::text
  AND direcao = 'saida' AND chave_idempotencia IS NULL;

-- name: UltimaEntrada :one
-- Quando chegou a última mensagem do cliente por um canal; nulo se nunca chegou.
SELECT max(enviada_em)::timestamptz AS em
FROM mensagens
WHERE tenant_id = $1 AND canal = $2 AND direcao = 'entrada';

-- name: ContarConversas :one
-- Os mesmos filtros auxiliares da lista, menos a busca (spec 012, item 7): o número da aba bate com as linhas dela.
SELECT count(*) FILTER (WHERE c.atendimento = 'aguardando_humano') AS fila,
       count(*) FILTER (WHERE c.assumida_por = sqlc.arg(usuario_id)::uuid) AS minhas,
       count(*) FILTER (WHERE c.atendimento = 'ia') AS automatico,
       count(*) AS todas
FROM conversas c
CROSS JOIN LATERAL (
    SELECT (CASE WHEN EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = c.tenant_id AND p.contato_id = c.contato_id)
                 THEN 'cliente' ELSE 'lead' END)::text AS tipo_contato) tc
LEFT JOIN LATERAL (
    -- Última mensagem real (spec 015, item 6): lista positiva, para registro do sistema nunca zerar o relógio.
    SELECT m.enviada_em, m.direcao FROM mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id
      AND m.direcao IN ('entrada', 'saida')
      AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                     'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
    ORDER BY m.enviada_em DESC
    LIMIT 1) ur ON true
LEFT JOIN LATERAL (
    SELECT max(r.fim)::timestamptz AS fim FROM reunioes r
    WHERE r.tenant_id = c.tenant_id AND r.conversa_id = c.id AND r.status = 'marcada') re ON true
CROSS JOIN LATERAL (
    -- Faixas do item 7 e reunião do item 9 (fim há menos de uma janela protege); sem mensagem real nunca para (item 12).
    SELECT f.faixa::text AS faixa,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN re.fim ELSE ur.enviada_em END)::timestamptz AS desde,
           (CASE WHEN f.faixa IS NULL THEN NULL WHEN f.reuniao THEN 'reuniao_sem_retorno' ELSE 'silencio' END)::text AS motivo
    FROM (SELECT CASE
                     WHEN ur.enviada_em IS NULL OR re.fim > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em <= re.fim THEN 'critica'
                     WHEN ur.enviada_em > now() - sqlc.arg(janela)::interval THEN NULL
                     WHEN ur.enviada_em >= now() - 3 * sqlc.arg(janela)::interval THEN 'em_risco'
                     ELSE 'critica'
                 END AS faixa,
                 COALESCE(ur.enviada_em <= re.fim, false) AS reuniao) f) pa
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(canal)::text IS NULL OR c.canal = sqlc.narg(canal)::text)
  AND (NOT sqlc.arg(so_nao_lidas)::bool OR c.nao_lidas > 0 OR c.marcada_nao_lida)
  AND (sqlc.narg(tipo)::text IS NULL OR tc.tipo_contato = sqlc.narg(tipo)::text)
  AND (NOT sqlc.arg(so_paradas)::bool OR pa.faixa IS NOT NULL)
  AND (sqlc.narg(numero)::uuid IS NULL OR c.canal_whatsapp_id = sqlc.narg(numero)::uuid)
  AND (sqlc.narg(etiquetas)::text[] IS NULL
       OR (sqlc.arg(modo_ou)::bool AND c.etiquetas && sqlc.narg(etiquetas)::text[])
       OR (NOT sqlc.arg(modo_ou)::bool AND c.etiquetas @> sqlc.narg(etiquetas)::text[]))
  -- Filtro "Com consulta aberta" (spec 021), igual ao da ListarConversas.
  AND (NOT sqlc.arg(com_consulta)::bool OR EXISTS (
       SELECT 1 FROM consultas q
       WHERE q.tenant_id = c.tenant_id AND q.conversa_id = c.id AND q.status IN ('aguardando_equipe', 'aguardando_cliente')))
  -- Filtro "Agente" (spec 029), igual ao da ListarConversas.
  AND (sqlc.narg(agente)::uuid IS NULL OR c.agente_id = sqlc.narg(agente)::uuid);

-- name: DefinirEtiquetas :one
-- A lista inteira, já normalizada pelo chamador. Sem linha de volta: a conversa não é do tenant.
-- antes trava a linha e lê a lista atual, para mudou dizer se algo trocou: a mesma lista não avisa de novo.
WITH antes AS (
    SELECT x.tenant_id, x.id, x.etiquetas FROM conversas x
    WHERE x.tenant_id = sqlc.arg(tenant_id) AND x.id = sqlc.arg(id)
    FOR UPDATE
)
UPDATE conversas c SET etiquetas = sqlc.arg(etiquetas)::text[]
FROM antes a
WHERE c.tenant_id = a.tenant_id AND c.id = a.id
RETURNING c.etiquetas, (a.etiquetas IS DISTINCT FROM c.etiquetas)::boolean AS mudou;

-- name: ListarEtiquetasEmUso :many
SELECT DISTINCT e.etiqueta::text AS etiqueta
FROM conversas c, unnest(c.etiquetas) AS e (etiqueta)
WHERE c.tenant_id = sqlc.arg(tenant_id)
ORDER BY etiqueta;

-- name: ListarNotas :many
SELECT id, autor_id, origem, texto, criada_em FROM notas_conversa
WHERE tenant_id = sqlc.arg(tenant_id) AND conversa_id = sqlc.arg(conversa_id)
ORDER BY criada_em, id;

-- name: CriarNota :one
-- Sem linha de volta: a conversa não é do tenant (ou o autor não é; a FK recusa).
INSERT INTO notas_conversa (tenant_id, conversa_id, autor_id, texto)
SELECT c.tenant_id, c.id, sqlc.arg(autor_id), sqlc.arg(texto)::text
FROM conversas c
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(conversa_id)
RETURNING id, criada_em;

-- name: ConversaExiste :one
SELECT EXISTS (SELECT 1 FROM conversas WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id));

-- name: FalharPresas :many
-- Lote de saídas paradas em enviando; o UPDATE reconfere o status e casa tenant e id. Nunca reenvia.
UPDATE mensagens m
SET status = 'falhou', erro_motivo = sqlc.arg(motivo)::text
FROM (SELECT p.tenant_id, p.id FROM mensagens p
      WHERE p.direcao = 'saida' AND p.status = 'enviando' AND p.criada_em < sqlc.arg(antes)::timestamptz
      ORDER BY p.criada_em
      LIMIT sqlc.arg(lote)
      FOR UPDATE SKIP LOCKED) alvo
WHERE m.tenant_id = alvo.tenant_id AND m.id = alvo.id AND m.status = 'enviando'
RETURNING m.tenant_id, m.conversa_id;

-- name: PassarAoHumano :many
-- Só tira da IA: conversa já aguardando ou com atendente fica como está.
UPDATE conversas
SET atendimento = 'aguardando_humano', motivo = sqlc.arg(motivo), aguardando_desde = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND atendimento = 'ia'
RETURNING id;

-- name: PassarAoHumanoPelaMensagem :many
-- A mesma regra, achando a conversa pela mensagem que pediu o humano: só a do número que recebeu.
UPDATE conversas c
SET atendimento = 'aguardando_humano', motivo = sqlc.arg(motivo), aguardando_desde = now()
FROM mensagens m
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.id = sqlc.arg(mensagem_id)
  AND c.tenant_id = m.tenant_id AND c.id = m.conversa_id AND c.atendimento = 'ia'
RETURNING c.id;

-- name: IniciarConversaDeLead :one
-- Lead novo: a conversa nasce já com a prévia; se o contato já tinha conversa, ela fica como está.
-- No WhatsApp ela nasce no número padrão, na mesma ordem do CanalDeEnvio (com token primeiro, o mais antigo).
INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, previa, origem, canal_whatsapp_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(contato_id), sqlc.arg(canal), now(), sqlc.arg(previa)::text, sqlc.narg(origem)::text,
        CASE WHEN sqlc.arg(canal) = 'whatsapp' THEN
            (SELECT p.id FROM canais_whatsapp p
             WHERE p.tenant_id = sqlc.arg(tenant_id)
             ORDER BY (p.token_cifrado IS NOT NULL) DESC, p.criado_em, p.id
             LIMIT 1)
        END)
ON CONFLICT (tenant_id, contato_id, canal, canal_whatsapp_id) DO UPDATE SET canal = EXCLUDED.canal
RETURNING id;

-- name: CriarNotaDoSistema :one
-- Nota sem autor, com a origem no lugar. Sem linha de volta: a conversa não é do tenant.
INSERT INTO notas_conversa (tenant_id, conversa_id, origem, texto)
SELECT c.tenant_id, c.id, sqlc.arg(origem)::text, sqlc.arg(texto)::text
FROM conversas c
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(conversa_id)
RETURNING id, criada_em;

-- name: InserirEnviandoDoSistema :one
-- Primeira mensagem de um lead: o sistema manda (autor ia), sem atendente e fora da janela, como o template permite.
-- Também a mensagem de automação (spec 018), marcada em da_automacao. Sem linha de volta: a chave já existia ou a
-- conversa não é do tenant.
INSERT INTO mensagens (tenant_id, conversa_id, canal, direcao, tipo, conteudo, status, enviada_em, autor, chave_idempotencia,
                       da_automacao)
SELECT c.tenant_id, c.id, c.canal, 'saida', sqlc.arg(tipo), sqlc.arg(conteudo), 'enviando', now(), 'ia',
       sqlc.arg(chave_idempotencia)::uuid, sqlc.arg(da_automacao)
FROM conversas c
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(conversa_id)
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id, canal, enviada_em;

-- name: ConversasSemResposta :many
-- Automações (spec 018, item 5): conversas cuja última mensagem real (mesmo predicado da 0048 e do VerConversa) é de
-- quem a direção pede e tem mais de N horas. A mensagem da própria automação não conta (item 13: senão a regra cobra
-- para sempre). desde: a última mensagem veio depois de a regra ser ligada, senão ligar cobraria as antigas de uma vez.
-- ultima_mensagem_em é o pré-filtro pelo índice; página de 100 por cursor.
SELECT c.id, c.contato_id, c.canal, c.origem, c.etiquetas, c.ultima_mensagem_em, ur.enviada_em AS ancora
FROM conversas c
JOIN LATERAL (
    SELECT m.enviada_em, m.direcao FROM mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id
      AND m.direcao IN ('entrada', 'saida')
      AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                     'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
      AND NOT m.da_automacao
    ORDER BY m.enviada_em DESC
    LIMIT 1) ur ON true
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND c.ultima_mensagem_em <= sqlc.arg(limite)::timestamptz
  AND (c.ultima_mensagem_em, c.id) > (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
  AND ur.enviada_em <= sqlc.arg(limite)::timestamptz AND ur.enviada_em > sqlc.arg(desde)::timestamptz
  AND (sqlc.arg(direcao)::text = 'qualquer'
       OR (sqlc.arg(direcao)::text = 'do_cliente' AND ur.direcao = 'saida')
       OR (sqlc.arg(direcao)::text = 'da_equipe' AND ur.direcao = 'entrada'))
ORDER BY c.ultima_mensagem_em, c.id
LIMIT 100;

-- name: AncoraSemResposta :one
-- A última mensagem real de agora, com o predicado da ConversasSemResposta. Sem linha: não há nenhuma.
SELECT m.enviada_em FROM mensagens m
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.conversa_id = sqlc.arg(conversa_id)
  AND m.direcao IN ('entrada', 'saida')
  AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                 'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
  AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
  AND NOT m.da_automacao
ORDER BY m.enviada_em DESC
LIMIT 1;

-- name: ConteudoDaMensagem :one
SELECT conteudo FROM mensagens WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: ContextoDoAgente :one
-- O que o turno do agente lê da conversa (spec 018). Sem entrada ainda: os campos da última entrada vêm nulos.
-- canal_caiu (cenário 3): o canal da conversa tem caiu_em, ou não foi achado. WhatsApp pelo número da conversa;
-- Instagram pela conta mais antiga do tenant, a mesma do CanalDeEnvio; QR code (spec 068), a instância não conectada.
-- celular_em: a última vez que a equipe escreveu a este cliente pelo celular do QR code; em uso por 24 h.
SELECT c.atendimento, c.canal, c.canal_whatsapp_id, c.agente_id, c.contato_id, ct.nome AS contato_nome,
       ct.id_externo AS contato_id_externo, (ct.bloqueado_em IS NOT NULL)::bool AS bloqueado, c.janela_aberta_ate,
       c.resumo, c.compromissos, ue.id AS ultima_entrada_id, ue.id_externo AS ultima_entrada_id_externo,
       ue.enviada_em AS ultima_entrada_em, COALESCE(ca.caiu, true)::bool AS canal_caiu, uc.usado_em AS celular_em,
       COALESCE(uc.usado_em > now() - interval '24 hours', false)::bool AS celular_em_uso
FROM conversas c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
LEFT JOIN LATERAL (
    SELECT (w.caiu_em IS NOT NULL) AS caiu FROM canais_whatsapp w
    WHERE c.canal = 'whatsapp' AND w.tenant_id = c.tenant_id AND w.id = c.canal_whatsapp_id
    UNION ALL
    (SELECT (i.caiu_em IS NOT NULL) FROM canais_instagram i
     WHERE c.canal = 'instagram' AND i.tenant_id = c.tenant_id
     ORDER BY i.criado_em, i.id
     LIMIT 1)
    UNION ALL
    SELECT (v.estado <> 'conectado') FROM evolution_instancias v
    WHERE c.canal = 'evolution' AND v.tenant_id = c.tenant_id) ca ON true
LEFT JOIN evolution_uso_celular uc ON c.canal = 'evolution' AND uc.tenant_id = c.tenant_id
      AND uc.telefone = regexp_replace(ct.id_externo, '^(55\d\d)9(\d{8})$', '\1\2')
LEFT JOIN LATERAL (
    SELECT m.id, m.id_externo, m.enviada_em FROM mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id AND m.direcao = 'entrada'
    ORDER BY m.enviada_em DESC, m.id DESC
    LIMIT 1) ue ON true
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(id);

-- name: UltimasMensagens :many
-- Mais nova primeiro; o chamador inverte para a ordem da conversa. A que falhou fica de fora: o cliente não a recebeu.
-- respondida (spec 018, cenário 5): a entrada já teve resposta de uma pessoa da equipe depois dela (autor humano, ou nulo:
-- escrita fora do sistema; no QR code, também celular_em) ou de um turno já fechado, aberto por ela ou por uma mais nova,
-- em que algo saiu. Mensagem automática não responde ninguém. Lê turnos_agente (dono: agente), como o JOIN em agentes.
WITH equipe AS (
    SELECT GREATEST(max(h.enviada_em), sqlc.narg(celular_em)::timestamptz) AS em FROM mensagens h
    WHERE h.tenant_id = sqlc.arg(tenant_id) AND h.conversa_id = sqlc.arg(conversa_id) AND h.direcao = 'saida'
      AND h.status <> 'falhou' AND h.autor IS DISTINCT FROM 'ia'
), ia AS (
    SELECT g.enviada_em AS em, g.id FROM turnos_agente t
    JOIN mensagens g ON g.tenant_id = t.tenant_id AND g.id = t.mensagem_gatilho_id
    WHERE t.tenant_id = sqlc.arg(tenant_id) AND t.conversa_id = sqlc.arg(conversa_id) AND t.terminado_em IS NOT NULL
      AND (t.resultado = 'respondeu' OR EXISTS (
           SELECT 1 FROM mensagens s
           WHERE s.tenant_id = t.tenant_id AND s.conversa_id = t.conversa_id AND s.direcao = 'saida' AND s.autor = 'ia'
             AND NOT s.da_automacao AND s.status <> 'falhou' AND s.enviada_em BETWEEN t.iniciado_em AND t.terminado_em))
    ORDER BY g.enviada_em DESC, g.id DESC
    LIMIT 1
)
SELECT m.direcao, m.autor, m.tipo, m.conteudo, m.enviada_em,
       (m.direcao = 'entrada' AND COALESCE(m.enviada_em <= equipe.em OR (m.enviada_em, m.id) <= (ia.em, ia.id), false))::bool AS respondida
FROM mensagens m
CROSS JOIN equipe
LEFT JOIN ia ON true
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.conversa_id = sqlc.arg(conversa_id) AND m.status <> 'falhou'
ORDER BY m.enviada_em DESC, m.id DESC
LIMIT sqlc.arg(limite);

-- name: ChavesEnviadas :many
-- Das chaves pedidas, as que já viraram mensagem e não falharam: o turno retomado não repete o que já mandou.
SELECT chave_idempotencia::uuid AS chave FROM mensagens
WHERE tenant_id = sqlc.arg(tenant_id) AND chave_idempotencia = ANY (sqlc.arg(chaves)::uuid[]) AND status <> 'falhou';

-- name: SaidaNossa :one
-- O aviso de enviada do WhatsApp por QR code é de um envio do sistema? Pelo id; ou, enquanto ele não foi gravado (o envio
-- corre, ou deu erro depois de sair), pelo telefone, sem o 9º dígito, e pelo texto (mídia: basta também ser mídia).
SELECT (EXISTS (
    SELECT 1 FROM mensagens m
    WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.canal = sqlc.arg(canal) AND m.id_externo = sqlc.arg(id_externo)::text
) OR EXISTS (
    SELECT 1 FROM mensagens m
    JOIN conversas c ON c.tenant_id = m.tenant_id AND c.id = m.conversa_id
    JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
    WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.canal = sqlc.arg(canal) AND m.id_externo IS NULL AND m.direcao = 'saida'
      AND (m.status = 'enviando' OR m.criada_em > now() - interval '10 minutes')
      AND (m.tipo = 'text') = (sqlc.arg(tipo)::text = 'text')
      AND (m.tipo <> 'text' OR m.conteudo->>'text' = sqlc.arg(texto)::text)
      AND regexp_replace(ct.id_externo, '^(55\d\d)9(\d{8})$', '\1\2')
          = regexp_replace(sqlc.arg(telefone)::text, '^(55\d\d)9(\d{8})$', '\1\2')
))::bool AS nossa;

-- name: UltimasSaidas :many
-- As 20 últimas saídas de texto, para o veto de repetição (spec 018, cenário 19).
SELECT conteudo
FROM mensagens
WHERE tenant_id = sqlc.arg(tenant_id) AND conversa_id = sqlc.arg(conversa_id) AND direcao = 'saida' AND tipo = 'text'
  AND status <> 'falhou'
ORDER BY enviada_em DESC, id DESC
LIMIT 20;

-- name: ExisteEntradaDepois :one
SELECT EXISTS (
    SELECT 1 FROM mensagens
    WHERE tenant_id = sqlc.arg(tenant_id) AND conversa_id = sqlc.arg(conversa_id) AND direcao = 'entrada'
      AND enviada_em > sqlc.arg(instante)::timestamptz);

-- name: InserirEnviandoDaIA :one
-- Só com a conversa na IA e a janela aberta: sem linha de volta, ou a chave já existia (MensagemPorChave) ou a
-- conversa não deixa enviar (ContextoDoAgente diz por quê). O canal vem da conversa, que também prova o tenant.
-- QR code (spec 068): sem janela, e nada sai com a equipe no celular com este cliente nas últimas 24 h.
INSERT INTO mensagens (tenant_id, conversa_id, canal, direcao, tipo, conteudo, status, enviada_em, autor,
                       chave_idempotencia)
SELECT c.tenant_id, c.id, c.canal, 'saida', sqlc.arg(tipo), sqlc.arg(conteudo), 'enviando', now(), 'ia',
       sqlc.arg(chave_idempotencia)::uuid
FROM conversas c
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(conversa_id)
  AND c.atendimento = 'ia' AND (c.canal = 'evolution' OR c.janela_aberta_ate > now())
  AND NOT EXISTS (
      SELECT 1 FROM contatos ct
      JOIN evolution_uso_celular uc ON uc.tenant_id = ct.tenant_id
           AND uc.telefone = regexp_replace(ct.id_externo, '^(55\d\d)9(\d{8})$', '\1\2')
      WHERE c.canal = 'evolution' AND ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
        AND uc.usado_em > now() - interval '24 hours')
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id, canal, enviada_em;

-- name: GravarResumo :execrows
-- compromissos: array JSON de textos. 0 linhas: a conversa não é do tenant.
UPDATE conversas
SET resumo = sqlc.arg(resumo), compromissos = sqlc.arg(compromissos), resumo_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: VerResumo :one
SELECT resumo, compromissos, resumo_em FROM conversas
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: AtendimentoDaConversa :one
-- ia, aguardando_humano ou humano. Sem linha de volta: a conversa não é do tenant.
SELECT atendimento FROM conversas WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: ResumosDoContato :many
-- Contexto da minuta (spec 019): os resumos das conversas do contato, a mais recente primeiro.
SELECT canal, resumo FROM conversas
WHERE tenant_id = @tenant_id AND contato_id = @contato_id AND resumo <> ''
ORDER BY ultima_mensagem_em DESC;

-- name: MensagensDoTurno :many
-- Spec 024, cenário 5, em ordem: a rajada (as entradas depois da última saída anterior ao gatilho, até ele; as 20 mais
-- novas, como o contexto do agente) e as saídas da IA entre iniciado_em e terminado_em do turno (nulo = em andamento, até agora).
-- Mensagem de automação não é do agente. Turno do retorno (spec 028) não tem gatilho: só as respostas, sem rajada.
WITH g AS (
    SELECT m.enviada_em FROM mensagens m
    WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.conversa_id = sqlc.arg(conversa_id) AND m.id = sqlc.arg(mensagem_gatilho_id)
), rajada AS (
    SELECT m.id, m.direcao, m.tipo, m.conteudo, m.enviada_em FROM mensagens m, g
    WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.conversa_id = sqlc.arg(conversa_id) AND m.direcao = 'entrada'
      AND m.enviada_em <= g.enviada_em
      AND m.enviada_em > COALESCE((
          SELECT max(s.enviada_em) FROM mensagens s
          WHERE s.tenant_id = sqlc.arg(tenant_id) AND s.conversa_id = sqlc.arg(conversa_id) AND s.direcao = 'saida'
            AND s.enviada_em < g.enviada_em), '-infinity')
    ORDER BY m.enviada_em DESC, m.id DESC
    LIMIT 20
), respostas AS (
    SELECT m.id, m.direcao, m.tipo, m.conteudo, m.enviada_em FROM mensagens m
    WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.conversa_id = sqlc.arg(conversa_id) AND m.direcao = 'saida'
      AND m.autor = 'ia' AND NOT m.da_automacao
      AND m.enviada_em >= sqlc.arg(iniciado_em)::timestamptz
      AND m.enviada_em <= COALESCE(sqlc.narg(terminado_em)::timestamptz, now())
)
SELECT r.direcao, r.tipo, r.conteudo, r.enviada_em
FROM (SELECT * FROM rajada UNION ALL SELECT * FROM respostas) r
ORDER BY r.enviada_em, r.id;

-- name: ContatosDasConversas :many
-- O nome do contato de cada conversa, para a lista de atendimentos (spec 024) sem uma consulta por linha.
-- Conversa que não volta não existe mais no tenant: "contato removido".
SELECT c.id, ct.nome
FROM conversas c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = ANY (sqlc.arg(ids)::uuid[]);

-- Spec 026, cenários 12 e 13: o CPF que o cliente informa na conversa. O HMAC vem calculado do Go.

-- name: CpfDaConversa :one
SELECT c.contato_id, (ct.cpf_hash IS NOT NULL)::bool AS tem_cpf,
       COALESCE(c.cpf_confirmado_ate > now(), false)::bool AS confirmado,
       COALESCE(c.cpf_bloqueado_ate > now(), false)::bool AS bloqueado
FROM conversas c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(id);

-- name: ConfirmarCpf :one
-- Confere e confirma por 30 dias num update só; sem linha = não confere, sem CPF no cadastro ou bloqueada hoje.
-- ja_confirmada diz se a confirmação anterior ainda valia: repetir o CPF certo não é fato novo (spec 043-B).
UPDATE conversas c SET cpf_confirmado_ate = now() + interval '30 days', tentativas_cpf = 0, cpf_bloqueado_ate = NULL
FROM contatos ct
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(id)
  AND ct.tenant_id = c.tenant_id AND ct.id = c.contato_id AND ct.cpf_hash = sqlc.arg(cpf_hash)
  AND (c.cpf_bloqueado_ate IS NULL OR c.cpf_bloqueado_ate <= now())
RETURNING c.cpf_confirmado_ate,
    COALESCE((SELECT a.cpf_confirmado_ate > now() FROM conversas a WHERE a.tenant_id = c.tenant_id AND a.id = c.id), false)::boolean AS ja_confirmada;

-- name: SomarTentativaCpf :one
-- CPF errado: soma 1; na 3ª, bloqueia até a meia-noite de São Paulo e a contagem recomeça. Sem linha de volta
-- (pgx.ErrNoRows): já estava bloqueada (ou não é do tenant).
UPDATE conversas SET
    tentativas_cpf    = CASE WHEN tentativas_cpf >= 2 THEN 0 ELSE tentativas_cpf + 1 END,
    cpf_bloqueado_ate = CASE WHEN tentativas_cpf >= 2
                             THEN (date_trunc('day', now() AT TIME ZONE 'America/Sao_Paulo') + interval '1 day')
                                  AT TIME ZONE 'America/Sao_Paulo' END
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
  AND (cpf_bloqueado_ate IS NULL OR cpf_bloqueado_ate <= now())
RETURNING (cpf_bloqueado_ate IS NOT NULL)::bool AS bloqueou;

-- name: GrudarAgente :execrows
-- Spec 029, cenário 12: a conversa sem agente passa ao escolhido; 0 linhas = já tem agente (ou não é do tenant).
UPDATE conversas SET agente_id = sqlc.arg(agente_id)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND agente_id IS NULL;

-- name: SoltarAgente :one
-- trocar_de_agente (cenário 12): o roteador escolhe de novo na próxima mensagem. Já sem agente também volta a linha,
-- com mudou false e sem regravar; sem linha de volta: a conversa não é do tenant.
WITH alvo AS (
    SELECT a.id, a.agente_id FROM conversas a WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(id) FOR UPDATE
), solta AS (
    UPDATE conversas c SET agente_id = NULL
    FROM alvo WHERE c.id = alvo.id AND alvo.agente_id IS DISTINCT FROM NULL
    RETURNING c.id
)
SELECT alvo.id, EXISTS (SELECT 1 FROM solta)::boolean AS mudou FROM alvo;

-- name: SoltarConversasDoAgente :execrows
-- Arquivar (cenário 6): as conversas do agente voltam ao Atendimento geral, na transação do arquivar.
UPDATE conversas SET agente_id = NULL
WHERE tenant_id = sqlc.arg(tenant_id) AND agente_id = sqlc.arg(agente_id);

-- name: MovimentoDoPeriodo :one
-- Spec 039-A, item 3: mensagens reais do período [inicio, fim) pelo horário da Meta (enviada_em); a lista positiva é a
-- mesma da caixa (spec 015, item 6), para registro do sistema e envio que falhou não contarem.
SELECT count(*) FILTER (WHERE m.direcao = 'entrada')::bigint AS recebidas,
       count(*) FILTER (WHERE m.direcao = 'saida')::bigint AS enviadas,
       count(DISTINCT m.conversa_id)::bigint AS conversas
FROM mensagens m
WHERE m.tenant_id = sqlc.arg(tenant_id)
  AND m.enviada_em >= sqlc.arg(inicio)::timestamptz AND m.enviada_em < sqlc.arg(fim)::timestamptz
  AND m.direcao IN ('entrada', 'saida')
  AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                 'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
  AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada');

-- name: SemRespostaNoPeriodo :many
-- Spec 039-A, item 7: a última mensagem real do cliente caiu no período e nenhuma saída real veio depois; qualquer
-- saída conta, da IA ou de pessoa (Thiago, 31/10). Lê contatos (dono: contato) só para o nome, como a caixa.
SELECT c.id AS conversa_id, c.contato_id, COALESCE(NULLIF(ct.nome, ''), ct.id_externo)::text AS nome,
       ue.enviada_em AS quando
FROM conversas c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
JOIN LATERAL (
    SELECT m.enviada_em FROM mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id AND m.direcao = 'entrada'
      AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                     'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
    ORDER BY m.enviada_em DESC
    LIMIT 1) ue ON true
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND ue.enviada_em >= sqlc.arg(inicio)::timestamptz AND ue.enviada_em < sqlc.arg(fim)::timestamptz
  AND NOT EXISTS (
    SELECT 1 FROM mensagens s
    WHERE s.tenant_id = c.tenant_id AND s.conversa_id = c.id AND s.direcao = 'saida' AND s.enviada_em > ue.enviada_em
      AND s.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                     'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND s.status IN ('na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada'))
ORDER BY ue.enviada_em DESC, c.id
LIMIT 500;

-- name: SemanasComMensagem :many
-- Spec 039-A, item 2: as 26 últimas semanas (segunda a domingo em São Paulo) com mensagem real.
SELECT date_trunc('week', m.enviada_em AT TIME ZONE 'America/Sao_Paulo')::date AS semana, count(*)::bigint AS mensagens
FROM mensagens m
WHERE m.tenant_id = sqlc.arg(tenant_id)
  AND m.direcao IN ('entrada', 'saida')
  AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                 'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
  AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
GROUP BY 1
ORDER BY 1 DESC
LIMIT 26;

-- name: EntradasParaOBI :many
-- Spec 039-B, job le-conversas: leitura declarada para o bi. As mensagens reais de entrada dos últimos 30 dias (o fato
-- expira em 30, item 7) ainda sem linha em bi_mensagens_lidas (dono: bi), das mais antigas, no máximo por_tenant de
-- cada escritório: um escritório parado (teto estourado) não ocupa a rodada dos outros. Exceção de tenant: é a lista do
-- job, de todos os escritórios; não devolve segredo. Lê contatos (dono: contato) só para o nome, que o bi tarja.
SELECT id, tenant_id, contato_id, tipo, conteudo, enviada_em, nome FROM (
    SELECT m.id, m.tenant_id, c.contato_id, m.tipo, m.conteudo, m.enviada_em, ct.nome,
           row_number() OVER (PARTITION BY m.tenant_id ORDER BY m.enviada_em, m.id) AS ordem
    FROM mensagens m
    JOIN conversas c ON c.tenant_id = m.tenant_id AND c.id = m.conversa_id
    JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
    WHERE m.direcao = 'entrada'
      AND m.enviada_em > now() - interval '30 days'
      AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive', 'button')
      AND NOT EXISTS (SELECT 1 FROM bi_mensagens_lidas l WHERE l.tenant_id = m.tenant_id AND l.mensagem_id = m.id)
) e
WHERE ordem <= sqlc.arg(por_tenant)::bigint
ORDER BY ordem, enviada_em, id -- a 1ª de cada escritório antes da 2ª de qualquer um: o limite não deixa ninguém de fora
LIMIT sqlc.arg(limite);

-- name: ListarRespostasRapidas :many
-- Spec 059, regra 1: as pessoais de usuario_id e as compartilhadas, a mais recentemente alterada primeiro.
-- usuario_id nulo (o agente) = só as compartilhadas. busca vazia = todas; senão trecho do título ou do atalho, sem caixa.
SELECT * FROM respostas_rapidas
WHERE tenant_id = sqlc.arg(tenant_id)
  AND (dono_id IS NULL OR dono_id = sqlc.narg(usuario_id)::uuid)
  AND (strpos(lower(titulo), lower(sqlc.arg(busca)::text)) > 0
       OR strpos(lower(coalesce(atalho, '')), lower(sqlc.arg(busca)::text)) > 0)
ORDER BY atualizada_em DESC, id;

-- name: RespostaRapida :one
-- Spec 059, regra 14: só a visível a usuario_id (pessoal dele ou compartilhada); a pessoal de outro não volta.
SELECT * FROM respostas_rapidas
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
  AND (dono_id IS NULL OR dono_id = sqlc.arg(usuario_id)::uuid);

-- name: CriarRespostaRapida :one
-- Spec 059, regras 11 e 13: a mesma chave devolve a resposta já criada (o back compara o corpo); atalho repetido
-- falha em uq_respostas_rapidas_atalho_compartilhada ou uq_respostas_rapidas_atalho_pessoal (23505).
INSERT INTO respostas_rapidas (tenant_id, dono_id, titulo, texto, atalho, chave_idempotencia, criada_por)
VALUES (sqlc.arg(tenant_id), sqlc.narg(dono_id)::uuid, sqlc.arg(titulo), sqlc.arg(texto), sqlc.narg(atalho)::text,
        sqlc.narg(chave_idempotencia)::uuid, sqlc.arg(criada_por))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
    DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *;

-- name: EditarRespostaRapida :one
-- Spec 059, regras 9 e 14: só a pessoal de usuario_id, ou a compartilhada se gestor; senão sem linha (404).
-- Campo nulo fica como está.
UPDATE respostas_rapidas
SET titulo        = coalesce(sqlc.narg(titulo)::text, titulo),
    texto         = coalesce(sqlc.narg(texto)::text, texto),
    atalho        = coalesce(sqlc.narg(atalho)::text, atalho),
    atualizada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
  AND (dono_id = sqlc.arg(usuario_id)::uuid OR (dono_id IS NULL AND sqlc.arg(gestor)::boolean))
RETURNING *;

-- name: ApagarRespostaRapida :execrows
-- Spec 059, regras 9, 12 e 14: apaga de vez; mesma condição do editar, 0 linhas = 404.
DELETE FROM respostas_rapidas
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
  AND (dono_id = sqlc.arg(usuario_id)::uuid OR (dono_id IS NULL AND sqlc.arg(gestor)::boolean));

-- name: MarcarConversa :execrows
-- Fixar, favoritar, silenciar, arquivar e não lida (NM ONE, useChatResumo); idempotente; 0 linhas = outro tenant ou inexistente.
-- Nulo mantém o valor atual.
UPDATE conversas SET
    fixada_em = CASE WHEN sqlc.narg(fixada)::bool IS NULL THEN fixada_em
                     WHEN sqlc.narg(fixada)::bool THEN COALESCE(fixada_em, now()) END,
    arquivada_em = CASE WHEN sqlc.narg(arquivada)::bool IS NULL THEN arquivada_em
                        WHEN sqlc.narg(arquivada)::bool THEN COALESCE(arquivada_em, now()) END,
    favorita = COALESCE(sqlc.narg(favorita)::bool, favorita),
    silenciada = COALESCE(sqlc.narg(silenciada)::bool, silenciada),
    -- silenciada_ate só muda junto com silenciada: nulo = sempre (ou desligada).
    silenciada_ate = CASE WHEN sqlc.narg(silenciada)::bool IS NULL THEN silenciada_ate ELSE sqlc.narg(silenciada_ate)::timestamptz END,
    marcada_nao_lida = COALESCE(sqlc.narg(marcada_nao_lida)::bool, marcada_nao_lida)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);
