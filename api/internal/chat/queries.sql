-- name: ConversasDoUsuario :many
-- Itens 1 a 3 e 22 da spec 041: só as conversas em que o usuário participa; com conversa_id, só ela (arquivada ou não).
-- Não lidas contadas no banco, por conversa e sem janela: mensagens de outra pessoa depois da minha ultima_leitura_em;
-- a do agente (autor nulo) conta, pelo IS DISTINCT FROM.
-- Grupo passado do encerra_em conta como arquivado, sem job e sem escrita.
SELECT c.id, c.tipo, c.nome, c.descricao, c.publico, c.prioridade, c.cliente_id, c.processo_id, c.encerra_em,
       c.criada_em, c.atualizada_em, p.silenciado, p.admin, (c.capa_midia IS NOT NULL)::boolean AS tem_capa,
       (c.arquivada_em IS NOT NULL OR coalesce(c.encerra_em <= now(), false))::boolean AS arquivada,
       o.usuario_id AS outro_usuario_id,
       n.nao_lidas,
       u.id AS ultima_id, coalesce(u.texto, '')::text AS ultima_texto, coalesce(u.tipo, '')::text AS ultima_tipo, u.autor_id AS ultima_autor_id,
       u.criada_em AS ultima_criada_em
FROM chat_participantes p
JOIN chat_conversas c ON c.tenant_id = p.tenant_id AND c.id = p.conversa_id
LEFT JOIN LATERAL (
    SELECT o.usuario_id FROM chat_participantes o
    WHERE c.tipo = 'direta' AND o.tenant_id = c.tenant_id AND o.conversa_id = c.id AND o.usuario_id <> p.usuario_id
    LIMIT 1
) o ON true
CROSS JOIN LATERAL (
    SELECT count(*) FILTER (WHERE m.autor_id IS DISTINCT FROM p.usuario_id) AS nao_lidas
    FROM chat_mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id AND m.criada_em > p.ultima_leitura_em
) n
LEFT JOIN LATERAL (
    SELECT m.id, m.texto, m.tipo, m.autor_id, m.criada_em FROM chat_mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id
    ORDER BY m.criada_em DESC, m.id DESC
    LIMIT 1
) u ON true
WHERE p.tenant_id = @tenant_id AND p.usuario_id = @usuario_id
  AND (sqlc.narg(conversa_id)::uuid IS NULL OR c.id = sqlc.narg(conversa_id))
  AND (sqlc.narg(conversa_id)::uuid IS NOT NULL OR (c.arquivada_em IS NULL AND (c.encerra_em IS NULL OR c.encerra_em > now())))
ORDER BY c.atualizada_em DESC, c.id DESC
LIMIT 200;

-- name: TotalNaoLidas :one
-- Item 27: a soma do menu, com as mesmas regras da lista (silenciada continua contando, item 19).
SELECT count(*)::bigint
FROM chat_participantes p
JOIN chat_conversas c ON c.tenant_id = p.tenant_id AND c.id = p.conversa_id
JOIN chat_mensagens m ON m.tenant_id = c.tenant_id AND m.conversa_id = c.id
WHERE p.tenant_id = @tenant_id AND p.usuario_id = @usuario_id
  AND c.arquivada_em IS NULL AND (c.encerra_em IS NULL OR c.encerra_em > now())
  AND m.criada_em > p.ultima_leitura_em AND m.autor_id IS DISTINCT FROM p.usuario_id;

-- name: SouParticipante :one
-- Toda rota com {id} passa por aqui: quem não participa (ou é de outro tenant) recebe 404.
SELECT EXISTS (
    SELECT 1 FROM chat_participantes
    WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND usuario_id = @usuario_id
);

-- name: ParticipantesDaConversa :many
SELECT usuario_id FROM chat_participantes WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id;

-- name: ListarParticipantes :many
-- Painel da conversa (item 17): quem está nela, admin primeiro e na ordem de entrada.
SELECT usuario_id, admin, entrou_em FROM chat_participantes
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id
ORDER BY admin DESC, entrou_em, usuario_id;

-- name: AbrirDireta :one
-- Item 6: o DO UPDATE sem mudança existe só para o RETURNING trazer a linha; criada (xmax = 0) separa a nova.
INSERT INTO chat_conversas (tenant_id, tipo, par_direto, criado_por)
VALUES (@tenant_id, 'direta', @par_direto, @criado_por)
ON CONFLICT (tenant_id, par_direto) DO UPDATE SET par_direto = EXCLUDED.par_direto
RETURNING id, (xmax = 0)::boolean AS criada;

-- name: CriarConversa :one
INSERT INTO chat_conversas (tenant_id, tipo, nome, descricao, publico, prioridade, cliente_id, processo_id, encerra_em,
                            criado_por)
VALUES (@tenant_id, @tipo, @nome, sqlc.narg(descricao), @publico, @prioridade, sqlc.narg(cliente_id),
        sqlc.narg(processo_id), sqlc.narg(encerra_em), @criado_por)
RETURNING id;

-- name: IncluirParticipantes :execrows
-- Quem já está fica como está (ON CONFLICT DO NOTHING); admin só para os ids de admins; devolve quantos entraram.
INSERT INTO chat_participantes (tenant_id, conversa_id, usuario_id, admin)
SELECT @tenant_id, @conversa_id, u, u = ANY (@admins::uuid[])
FROM unnest(@usuarios::uuid[]) AS u
ON CONFLICT DO NOTHING;

-- name: GravarMensagem :one
-- Repetição: o mesmo (autor, id_cliente) devolve a mensagem já gravada; criada separa a nova (cenário "Repetição").
INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto, tipo, resposta_a_id, mencionados, id_cliente)
VALUES (@tenant_id, @conversa_id, @autor_id, @texto, @tipo, sqlc.narg(resposta_a_id), @mencionados::uuid[],
        @id_cliente)
ON CONFLICT (tenant_id, autor_id, id_cliente) DO UPDATE SET id_cliente = EXCLUDED.id_cliente
RETURNING id, conversa_id, (xmax = 0)::boolean AS criada;

-- name: TocarConversa :exec
-- A mensagem sobe a conversa na lista (lá era trigger, chat_module.sql:180-191).
UPDATE chat_conversas SET atualizada_em = now() WHERE tenant_id = @tenant_id AND id = @conversa_id;

-- name: MarcarLida :exec
-- Item 4: abrir ou enviar marca lida; GREATEST não deixa a leitura andar para trás.
UPDATE chat_participantes SET ultima_leitura_em = GREATEST(ultima_leitura_em, now())
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND usuario_id = @usuario_id;

-- name: ListarMensagens :many
-- Item 5: as mais recentes primeiro, até o limite; antes é o id da mensagem mais antiga já mostrada (cursor).
-- Cursor de outra conversa não acha linha na subquery e devolve lista vazia.
SELECT m.id, m.autor_id, m.do_agente, m.proposta_id, m.caco_acao_id, m.texto, m.tipo, m.mencionados, m.criada_em, m.resposta_a_id,
       r.texto AS resposta_texto, r.autor_id AS resposta_autor_id
FROM chat_mensagens m
LEFT JOIN chat_mensagens r ON r.tenant_id = m.tenant_id AND r.id = m.resposta_a_id
WHERE m.tenant_id = @tenant_id AND m.conversa_id = @conversa_id
  AND (sqlc.narg(antes)::uuid IS NULL OR (m.criada_em, m.id) < (
      SELECT a.criada_em, a.id FROM chat_mensagens a
      WHERE a.tenant_id = @tenant_id AND a.conversa_id = @conversa_id AND a.id = sqlc.narg(antes)))
ORDER BY m.criada_em DESC, m.id DESC
LIMIT @limite;

-- name: VerMensagem :one
SELECT m.id, m.autor_id, m.do_agente, m.proposta_id, m.caco_acao_id, m.texto, m.tipo, m.mencionados, m.criada_em, m.resposta_a_id,
       r.texto AS resposta_texto, r.autor_id AS resposta_autor_id
FROM chat_mensagens m
LEFT JOIN chat_mensagens r ON r.tenant_id = m.tenant_id AND r.id = m.resposta_a_id
WHERE m.tenant_id = @tenant_id AND m.id = @id;

-- name: Avisar :exec
-- Decisão 016: aviso chat.* pelo mesmo canal do SSE, na transação do dado; só ids e o tipo, nunca texto nem nome.
SELECT pg_notify('conversas', json_build_object(
           'tenantId', @tenant_id::uuid, 'conversaId', @conversa_id::uuid, 'tipo', @tipo::text)::text);

-- name: TipoDaConversa :one
-- Medição (spec 041, "Valor e medição"): o tipo da conversa vai no evento, nunca o nome.
SELECT tipo FROM chat_conversas WHERE tenant_id = @tenant_id AND id = @id;

-- name: SilenciarConversa :exec
-- Item 19: por pessoa, só a própria participação.
UPDATE chat_participantes SET silenciado = @silenciado
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND usuario_id = @usuario_id;

-- name: ArquivarConversa :exec
-- Item 20: da conversa, para todos; arquivar de novo mantém a primeira data.
UPDATE chat_conversas SET arquivada_em = coalesce(arquivada_em, now()), atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- name: SairDaConversa :execrows
-- Item 21: apaga só a minha participação.
DELETE FROM chat_participantes WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND usuario_id = @usuario_id;

-- name: DeixarDeSerPrincipal :exec
-- Apagar a conversa principal com o agente: ela deixa de ser a principal e a próxima abertura cria outra.
UPDATE chat_conversas SET principal = false WHERE tenant_id = @tenant_id AND id = @conversa_id AND tipo = 'agente';

-- name: AbrirDaPasta :one
-- Item 26: uma por cliente pela UNIQUE parcial; o DO UPDATE sem mudança só faz o RETURNING trazer a que já existe.
INSERT INTO chat_conversas (tenant_id, tipo, nome, descricao, cliente_id, da_pasta, criado_por)
VALUES (@tenant_id, 'grupo', @nome, @descricao, @cliente_id, true, @criado_por)
ON CONFLICT (tenant_id, cliente_id) WHERE da_pasta DO UPDATE SET da_pasta = EXCLUDED.da_pasta
RETURNING id, (xmax = 0)::boolean AS criada;

-- name: ConversaDaMensagem :one
-- Item 14: a mensagem só é achada por quem participa da conversa dela; de outro tenant ou de fora, nenhuma linha (404).
SELECT m.conversa_id FROM chat_mensagens m
JOIN chat_participantes p ON p.tenant_id = m.tenant_id AND p.conversa_id = m.conversa_id AND p.usuario_id = @usuario_id
WHERE m.tenant_id = @tenant_id AND m.id = @id;

-- name: Reagir :execrows
-- Item 14: uma por pessoa, emoji e mensagem (PK da 0081); repetir não grava de novo (PUT idempotente).
INSERT INTO chat_reacoes (tenant_id, mensagem_id, usuario_id, emoji) VALUES (@tenant_id, @mensagem_id, @usuario_id, @emoji)
ON CONFLICT DO NOTHING;

-- name: TirarReacao :execrows
DELETE FROM chat_reacoes
WHERE tenant_id = @tenant_id AND mensagem_id = @mensagem_id AND usuario_id = @usuario_id AND emoji = @emoji;

-- name: ReacoesDasMensagens :many
-- As reações da página de mensagens, por emoji na ordem da primeira; quem reagiu na ordem em que reagiu.
SELECT mensagem_id, emoji, array_agg(usuario_id ORDER BY criada_em, usuario_id)::uuid[] AS usuarios
FROM chat_reacoes
WHERE tenant_id = @tenant_id AND mensagem_id = ANY(@mensagens::uuid[])
GROUP BY mensagem_id, emoji
ORDER BY mensagem_id, min(criada_em), emoji;

-- name: CapaDaConversa :one
-- Itens 8 e 9: a capa de uma conversa em que o usuário participa; de outro tenant ou de fora, nenhuma linha (404).
-- O FOR UPDATE segura a linha até o commit: duas trocas ao mesmo tempo não deixam a capa velha sem dono.
SELECT c.tipo, c.capa_midia FROM chat_conversas c
JOIN chat_participantes p ON p.tenant_id = c.tenant_id AND p.conversa_id = c.id AND p.usuario_id = @usuario_id
WHERE c.tenant_id = @tenant_id AND c.id = @id
FOR UPDATE OF c;

-- name: GravarCapa :exec
UPDATE chat_conversas SET capa_midia = @capa_midia, atualizada_em = now() WHERE tenant_id = @tenant_id AND id = @id;

-- name: GravarAnexo :exec
-- Item 12: o arquivo fica no midia (caminho = id da mídia avulsa); aqui só os metadados, na transação da mensagem.
INSERT INTO chat_anexos (tenant_id, mensagem_id, caminho, nome_arquivo, mime, tamanho, duracao_segundos, sha256)
VALUES (@tenant_id, @mensagem_id, @caminho, @nome_arquivo, @mime, @tamanho, sqlc.narg(duracao_segundos), @sha256);

-- name: AnexosDasMensagens :many
-- Os anexos da página de mensagens numa consulta só, pelo índice (tenant_id, mensagem_id).
SELECT id, mensagem_id, nome_arquivo, mime, tamanho, duracao_segundos FROM chat_anexos
WHERE tenant_id = @tenant_id AND mensagem_id = ANY(@mensagens::uuid[])
ORDER BY mensagem_id, criado_em, id;

-- name: AnexoDoParticipante :one
-- Baixar anexo: só quem participa da conversa da mensagem acha a linha; de fora ou de outro tenant, 404.
SELECT a.caminho FROM chat_anexos a
JOIN chat_mensagens m ON m.tenant_id = a.tenant_id AND m.id = a.mensagem_id
JOIN chat_participantes p ON p.tenant_id = m.tenant_id AND p.conversa_id = m.conversa_id AND p.usuario_id = @usuario_id
WHERE a.tenant_id = @tenant_id AND a.id = @id;

-- name: AbrirConversaDoAgente :one
-- Spec 057-A: uma por pessoa pela UNIQUE parcial (uq_chat_conversas_agente); o DO UPDATE sem mudança só faz o
-- RETURNING trazer a que já existe, também na corrida; criada (xmax = 0) separa a nova. A pessoa entra por
-- IncluirParticipantes.
INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por, principal)
VALUES (@tenant_id, 'agente', 'Agente da equipe', @criado_por, true)
ON CONFLICT (tenant_id, criado_por) WHERE tipo = 'agente' AND principal DO UPDATE SET tipo = EXCLUDED.tipo
RETURNING id, (xmax = 0)::boolean AS criada;

-- name: CriarConversaDoAgente :one
-- "Nova conversa" do assistente do escritório (migration 0155): mais uma com o agente, fora da principal.
INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por)
VALUES (@tenant_id, 'agente', 'Agente da equipe', @criado_por)
RETURNING id;

-- name: GravarMensagemDoAgente :one
-- Spec 057-A: a resposta do agente, sem autor; proposta_id quando leva o cartão de tarefa.
INSERT INTO chat_mensagens (tenant_id, conversa_id, do_agente, texto, proposta_id)
VALUES (@tenant_id, @conversa_id, true, @texto, sqlc.narg(proposta_id))
RETURNING id;

-- name: FalasDoAgenteDesde :many
-- Spec 113, item 5: o que a pessoa e o agente disseram na conversa deles depois de @desde, na ordem em que foi gravado.
SELECT id, do_agente, texto FROM chat_mensagens
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND criada_em > @desde
  AND (do_agente OR autor_id = @usuario_id)
ORDER BY criada_em, id;

-- name: HistoricoDoAgente :many
-- Spec 057-A: as últimas @limite mensagens da conversa até @ate (inclusive), da mais nova para a mais antiga; o Go
-- inverte. Só texto e quem escreveu: o agente nunca recebe id de autor. @ate de outra conversa devolve lista vazia.
SELECT m.do_agente, m.texto
FROM chat_mensagens m
WHERE m.tenant_id = @tenant_id AND m.conversa_id = @conversa_id
  AND (m.criada_em, m.id) <= (
      SELECT a.criada_em, a.id FROM chat_mensagens a
      WHERE a.tenant_id = @tenant_id AND a.conversa_id = @conversa_id AND a.id = @ate)
ORDER BY m.criada_em DESC, m.id DESC
LIMIT @limite;

-- name: MensagemDoIDCliente :one
-- Spec 063: o áudio repetido (mesmo autor e id_cliente) não é transcrito de novo.
SELECT id FROM chat_mensagens WHERE tenant_id = @tenant_id AND autor_id = @autor_id AND id_cliente = @id_cliente;

-- name: MinhasMencoes :many
-- Spec 074, cenário 10: mensagens de outra pessoa que marcaram quem pede, depois da ultima_leitura_em dele, nas conversas
-- abertas em que participa; total pela janela antes do LIMIT. Parte das participações dele e lê pelo
-- idx_chat_mensagens_conversa (tenant_id, conversa_id, criada_em), como o TotalNaoLidas.
SELECT m.id, m.conversa_id, m.autor_id, m.texto, m.criada_em, c.tipo, c.nome, c.cliente_id,
       count(*) OVER ()::bigint AS total
FROM chat_participantes p
JOIN chat_conversas c ON c.tenant_id = p.tenant_id AND c.id = p.conversa_id
JOIN chat_mensagens m ON m.tenant_id = c.tenant_id AND m.conversa_id = c.id
WHERE p.tenant_id = @tenant_id AND p.usuario_id = @usuario_id
  AND c.arquivada_em IS NULL AND (c.encerra_em IS NULL OR c.encerra_em > now())
  AND m.criada_em > p.ultima_leitura_em AND m.autor_id IS NOT NULL AND m.autor_id <> p.usuario_id
  AND p.usuario_id = ANY (m.mencionados)
ORDER BY m.criada_em DESC, m.id DESC
LIMIT 30;

-- name: VozDaMensagem :one
-- Spec 079: só a resposta do agente, de conversa em que quem pede participa; de fora ou de outro tenant, sem linha.
SELECT m.texto, m.voz_midia_id FROM chat_mensagens m
JOIN chat_participantes p ON p.tenant_id = m.tenant_id AND p.conversa_id = m.conversa_id AND p.usuario_id = @usuario_id
WHERE m.tenant_id = @tenant_id AND m.id = @id AND m.do_agente;

-- name: GuardarVozDaMensagem :execrows
-- Spec 079: grava a fala só se ainda não há (na corrida, a primeira vence).
UPDATE chat_mensagens SET voz_midia_id = @voz_midia_id
WHERE tenant_id = @tenant_id AND id = @id AND voz_midia_id IS NULL;

-- name: LigarMensagemAoCaco :exec
-- Spec 078: a mensagem do aviso aponta a ação do Caco (botão Desfazer).
UPDATE chat_mensagens SET caco_acao_id = @caco_acao_id WHERE tenant_id = @tenant_id AND id = @id;

-- name: AnexosParaReprocessar :many
-- Exceção ao filtro de tenant: comando de manutenção que refaz os anexos de todos os escritórios no período; cada linha
-- leva o tenant dela e não sai segredo.
SELECT a.tenant_id, a.caminho::uuid AS midia_id, a.nome_arquivo, me.conversa_id, me.autor_id, u.papel
FROM chat_anexos a JOIN chat_mensagens me ON me.tenant_id = a.tenant_id AND me.id = a.mensagem_id
JOIN usuarios u ON u.tenant_id = a.tenant_id AND u.id = me.autor_id
WHERE a.criado_em BETWEEN (@de::text)::timestamptz AND (@ate::text)::timestamptz AND me.tipo = 'arquivo' ORDER BY a.criado_em;
