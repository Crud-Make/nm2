-- Queries do módulo bi (spec 039-B). Dono de fatos_conversa e bi_mensagens_lidas.

-- name: MarcarLidas :exec
-- O lote inteiro fica lido, com ou sem fato: mensagem sem fato também foi lida e não volta (NM ONE, ia-ler-conversas).
INSERT INTO bi_mensagens_lidas (tenant_id, mensagem_id)
SELECT sqlc.arg(tenant_id), unnest(sqlc.arg(mensagens)::uuid[])
ON CONFLICT DO NOTHING;

-- name: GravarFatos :exec
-- Reler a mesma mensagem não duplica o fato: UNIQUE (tenant_id, mensagem_id, tipo).
INSERT INTO fatos_conversa (tenant_id, contato_id, mensagem_id, tipo, resumo, dados, confianca, ocorreu_em)
-- Vários unnest no SELECT andam juntos, linha a linha (os vetores têm o mesmo tamanho).
SELECT sqlc.arg(tenant_id), unnest(sqlc.arg(contatos)::uuid[]), unnest(sqlc.arg(mensagens)::uuid[]),
       unnest(sqlc.arg(tipos)::text[]), unnest(sqlc.arg(resumos)::text[]), unnest(sqlc.arg(dados)::jsonb[]),
       unnest(sqlc.arg(confiancas)::text[]), unnest(sqlc.arg(ocorridos)::timestamptz[])
ON CONFLICT (tenant_id, mensagem_id, tipo) DO NOTHING;

-- name: ResolverReclamacoes :execrows
-- Item 7: a próxima mensagem de saída ao contato resolve a reclamação, sem clique. Exceção de tenant: varre todos os
-- escritórios no job (o vínculo é por tenant). Lê mensagens e conversas (dono: conversa) só para saber se houve saída.
UPDATE fatos_conversa f SET situacao = 'aplicado', aplicado_em = now()
WHERE f.tipo = 'reclamacao' AND f.situacao = 'novo'
  AND EXISTS (
    SELECT 1 FROM conversas c
    JOIN mensagens s ON s.tenant_id = c.tenant_id AND s.conversa_id = c.id
    WHERE c.tenant_id = f.tenant_id AND c.contato_id = f.contato_id AND s.direcao = 'saida'
      AND s.enviada_em > f.ocorreu_em
      AND s.status IN ('na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada'));

-- name: ExpirarFatos :execrows
-- Item 7: o que ninguém resolveu sai de 'novo' em 30 dias. Exceção de tenant: job de todos os escritórios.
UPDATE fatos_conversa SET situacao = 'descartado', aplicado_em = now()
WHERE situacao = 'novo' AND ocorreu_em < now() - interval '30 days';

-- name: FatosDaSemana :many
-- Item 6: contagem por tipo dos fatos que aconteceram no período.
SELECT tipo, count(*)::bigint AS total
FROM fatos_conversa
WHERE tenant_id = sqlc.arg(tenant_id) AND ocorreu_em >= sqlc.arg(inicio)::timestamptz AND ocorreu_em < sqlc.arg(fim)::timestamptz
GROUP BY tipo
ORDER BY total DESC, tipo;

-- name: ContatosComFato :many
-- Item 7: quem tem o fato do tipo no período, um por contato (o mais recente); so_novo deixa de fora o resolvido.
-- Lê mensagens (dono: conversa) para abrir a conversa certa e contatos (dono: contato) só para o nome, como a caixa.
SELECT contato_id, conversa_id, nome, quando FROM (
    SELECT DISTINCT ON (f.contato_id) f.contato_id, m.conversa_id,
           COALESCE(NULLIF(ct.nome, ''), ct.id_externo)::text AS nome, f.ocorreu_em AS quando
    FROM fatos_conversa f
    JOIN mensagens m ON m.id = f.mensagem_id AND m.tenant_id = f.tenant_id
    JOIN contatos ct ON ct.tenant_id = f.tenant_id AND ct.id = f.contato_id
    WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.tipo = sqlc.arg(tipo)
      AND f.ocorreu_em >= sqlc.arg(inicio)::timestamptz AND f.ocorreu_em < sqlc.arg(fim)::timestamptz
      AND (NOT sqlc.arg(so_novo)::boolean OR f.situacao = 'novo')
    ORDER BY f.contato_id, f.ocorreu_em DESC
) u
ORDER BY quando DESC, contato_id
LIMIT 500;

-- name: ClientesDoPosVenda :many
-- Spec 039-D, item 13. Leitura declarada de clientes, clientes_contatos (dono: controladoria) e processos (dono:
-- processo): pasta não arquivada, fora das 3 fases de montagem e sem processo ativo em nenhum contato da pasta.
SELECT c.id, c.nome, c.nascimento,
       (SELECT cc.contato_id FROM clientes_contatos cc
        WHERE cc.tenant_id = c.tenant_id AND cc.cliente_id = c.id ORDER BY cc.criado_em LIMIT 1)::uuid AS contato_id
FROM clientes c
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.arquivado_em IS NULL
  AND c.status NOT IN ('falta_documento', 'em_andamento', 'pronto_para_protocolo')
  AND NOT EXISTS (
    SELECT 1 FROM clientes_contatos cc
    JOIN processos p ON p.tenant_id = cc.tenant_id AND p.contato_id = cc.contato_id
    WHERE cc.tenant_id = c.tenant_id AND cc.cliente_id = c.id AND p.situacao = 'ativo')
ORDER BY c.nome, c.id;

-- name: OcasioesRegistradas :many
-- As ocasiões já registradas somem da lista (item 19).
SELECT cliente_id, ocasiao FROM pos_venda_contatos
WHERE tenant_id = sqlc.arg(tenant_id) AND ocasiao = ANY(sqlc.arg(ocasioes)::text[]);

-- name: UltimosContatosPosVenda :many
-- Item 21: os 20 últimos registros, com o nome de quem registrou.
SELECT p.cliente_id, c.nome, p.motivo, p.ocasiao, p.canal, p.observacao, u.nome AS registrado_por, p.registrado_em
FROM pos_venda_contatos p
JOIN clientes c ON c.tenant_id = p.tenant_id AND c.id = p.cliente_id
JOIN usuarios u ON u.tenant_id = p.tenant_id AND u.id = p.registrado_por
WHERE p.tenant_id = sqlc.arg(tenant_id)
ORDER BY p.registrado_em DESC, p.id DESC
LIMIT 20;

-- name: ContarContatosPosVenda :one
SELECT count(*) FROM pos_venda_contatos
WHERE tenant_id = sqlc.arg(tenant_id) AND registrado_em >= sqlc.arg(desde);

-- name: RegistrarContatoPosVenda :one
-- Item 19: a mesma ocasião de novo bate no UNIQUE (23505, vira 409); cliente de outro escritório bate na FK (23503).
INSERT INTO pos_venda_contatos (tenant_id, cliente_id, motivo, ocasiao, canal, observacao, registrado_por)
VALUES (sqlc.arg(tenant_id), sqlc.arg(cliente_id), sqlc.arg(motivo), sqlc.arg(ocasiao), sqlc.arg(canal),
        sqlc.narg(observacao), sqlc.arg(registrado_por))
RETURNING id, registrado_em;
