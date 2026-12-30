-- Dono: controladoria (spec 031-A). Toda query filtra tenant_id; pasta arquivada não aparece em nenhuma leitura.

-- name: ListarClientes :many
-- A carteira em ordem de nome, com filtros e busca sem diferença de maiúscula (cenários 1, 5, 6).
-- total é a contagem com os mesmos filtros, para a paginação. processos vem pelos contatos da pasta.
-- audiencia_marcada, prazo_fatal e o foco documentos usam a mesma regra do ResumirClientes (spec 071, cenários 2 e 3).
SELECT c.id, c.nome, c.cpf_cnpj, c.area, c.status, c.urgencia, c.cor, c.grupo_id,
       c.advogado_id, adv.nome AS advogado_nome,
       c.estagiario_id, est.nome AS estagiario_nome,
       (SELECT count(*) FROM clientes_contatos cc
            JOIN processos p ON p.tenant_id = cc.tenant_id AND p.contato_id = cc.contato_id
        WHERE cc.tenant_id = c.tenant_id AND cc.cliente_id = c.id)::bigint AS processos,
       (SELECT count(*) FILTER (WHERE ib.status = 'recebido') FROM itens_barema ib
        WHERE ib.tenant_id = c.tenant_id AND ib.cliente_id = c.id)::bigint AS barema_recebidos,
       (SELECT count(*) FROM itens_barema ib WHERE ib.tenant_id = c.tenant_id AND ib.cliente_id = c.id)::bigint AS barema_total,
       EXISTS (SELECT 1 FROM audiencias a WHERE a.tenant_id = c.tenant_id AND a.cliente_id = c.id
               AND a.status = 'agendada')::boolean AS audiencia_marcada,
       EXISTS (SELECT 1 FROM tarefas t WHERE t.tenant_id = c.tenant_id AND t.cliente_id = c.id
               AND t.status <> 'concluida' AND t.prazo IS NOT NULL
               AND t.prazo <= now() + interval '48 hours')::boolean AS prazo_fatal,
       c.atualizado_em, c.processamento_autorizado,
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
  -- spec 092: a pasta de clientes escolhida na barra
  AND (sqlc.narg(grupo_id)::uuid IS NULL OR c.grupo_id = sqlc.narg(grupo_id))
  AND (NOT @somente_ativas::boolean OR c.status <> 'concluido')
  AND (NOT @com_audiencia::boolean OR EXISTS (SELECT 1 FROM audiencias a WHERE a.tenant_id = c.tenant_id
                                               AND a.cliente_id = c.id AND a.status = 'agendada'))
  AND (NOT @com_prazo_fatal::boolean OR EXISTS (SELECT 1 FROM tarefas t WHERE t.tenant_id = c.tenant_id AND t.cliente_id = c.id
                                                AND t.status <> 'concluida' AND t.prazo IS NOT NULL
                                                AND t.prazo <= now() + interval '48 hours'))
  AND (NOT @com_documento_pendente::boolean OR (c.status <> 'concluido'
       AND EXISTS (SELECT 1 FROM itens_barema ib WHERE ib.tenant_id = c.tenant_id AND ib.cliente_id = c.id AND ib.status = 'pendente')))
  -- Spec 087: finalizadas = concluída desde segunda 00:00 (America/Sao_Paulo) e ainda concluída; atenção = não concluída
  -- com prazo fatal, pendência aberta ou urgência urgente (a mesma regra do ResumirClientes).
  AND (NOT @finalizadas_semana::boolean OR (c.status = 'concluido'
       AND EXISTS (SELECT 1 FROM clientes_eventos e WHERE e.tenant_id = c.tenant_id AND e.cliente_id = c.id
                   AND e.tipo = 'status' AND e.para = 'concluido'
                   AND e.criado_em >= date_trunc('week', now() AT TIME ZONE 'America/Sao_Paulo') AT TIME ZONE 'America/Sao_Paulo')))
  AND (NOT @precisam_atencao::boolean OR (c.status <> 'concluido' AND (c.urgencia = 'urgente'
       OR EXISTS (SELECT 1 FROM tarefas t WHERE t.tenant_id = c.tenant_id AND t.cliente_id = c.id
                  AND t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')
       OR EXISTS (SELECT 1 FROM pendencias_cliente pc WHERE pc.tenant_id = c.tenant_id AND pc.cliente_id = c.id
                  AND pc.resolvida_em IS NULL))))
  AND (sqlc.narg(busca)::text IS NULL
       OR strpos(lower(concat_ws(' ', c.nome, c.cpf_cnpj, c.telefone, c.email, c.numero_contrato,
                                 c.palavras_chave)), lower(sqlc.narg(busca))) > 0)
-- ordem_criacao (spec 087): mais nova primeiro; sem ela, alfabética.
ORDER BY CASE WHEN @ordem_criacao::boolean THEN c.criado_em END DESC,
         CASE WHEN @ordem_criacao::boolean THEN c.id END DESC,
         c.nome, c.id
LIMIT @limite OFFSET @deslocamento;

-- name: ResumirClientes :one
-- Os números do topo numa query só (cenário 4): documentos pendentes = itens pendentes das pastas não arquivadas;
-- audiência marcada = pasta com audiência agendada; prazos fatais = pasta com tarefa fatal em aberto (regra da 045-A:
-- não concluída e prazo até 48 h à frente ou vencido). Spec 087: a semana começa segunda 00:00 em America/Sao_Paulo;
-- finalizada = ainda concluída e com evento de status para concluido no intervalo; atenção conta cada pasta uma vez.
WITH semana AS (
    SELECT date_trunc('week', now() AT TIME ZONE 'America/Sao_Paulo') AS inicio
), pastas AS (
    SELECT c.status, c.urgencia,
           (SELECT count(*) FROM itens_barema ib WHERE ib.tenant_id = c.tenant_id AND ib.cliente_id = c.id
                AND ib.status = 'pendente') AS itens_pendentes,
           EXISTS (SELECT 1 FROM audiencias a WHERE a.tenant_id = c.tenant_id AND a.cliente_id = c.id
                   AND a.status = 'agendada') AS audiencia,
           EXISTS (SELECT 1 FROM tarefas t WHERE t.tenant_id = c.tenant_id AND t.cliente_id = c.id
                   AND t.status <> 'concluida' AND t.prazo IS NOT NULL
                   AND t.prazo <= now() + interval '48 hours') AS prazo_fatal,
           EXISTS (SELECT 1 FROM pendencias_cliente pc WHERE pc.tenant_id = c.tenant_id AND pc.cliente_id = c.id
                   AND pc.resolvida_em IS NULL) AS pendencia_aberta,
           EXISTS (SELECT 1 FROM clientes_eventos e WHERE e.tenant_id = c.tenant_id AND e.cliente_id = c.id
                   AND e.tipo = 'status' AND e.para = 'concluido'
                   AND e.criado_em >= s.inicio AT TIME ZONE 'America/Sao_Paulo') AS concluida_semana,
           EXISTS (SELECT 1 FROM clientes_eventos e WHERE e.tenant_id = c.tenant_id AND e.cliente_id = c.id
                   AND e.tipo = 'status' AND e.para = 'concluido'
                   AND e.criado_em >= (s.inicio - interval '7 days') AT TIME ZONE 'America/Sao_Paulo'
                   AND e.criado_em < s.inicio AT TIME ZONE 'America/Sao_Paulo') AS concluida_semana_passada
    FROM clientes c CROSS JOIN semana s
    WHERE c.tenant_id = @tenant_id AND c.arquivado_em IS NULL
)
SELECT count(*) AS total,
       count(*) FILTER (WHERE status <> 'concluido') AS ativas,
       coalesce(sum(itens_pendentes), 0)::bigint AS documentos_pendentes,
       count(*) FILTER (WHERE audiencia) AS audiencia_marcada,
       count(*) FILTER (WHERE prazo_fatal) AS prazos_fatais,
       count(*) FILTER (WHERE status = 'concluido' AND concluida_semana) AS finalizadas_semana,
       count(*) FILTER (WHERE status = 'concluido' AND concluida_semana_passada) AS finalizadas_semana_passada,
       count(*) FILTER (WHERE status <> 'concluido' AND itens_pendentes > 0) AS pastas_com_documento_pendente,
       count(*) FILTER (WHERE status <> 'concluido' AND (prazo_fatal OR pendencia_aberta OR urgencia = 'urgente'))
           AS precisam_atencao,
       count(*) FILTER (WHERE status <> 'concluido' AND prazo_fatal) AS atencao_prazos,
       count(*) FILTER (WHERE status <> 'concluido' AND pendencia_aberta) AS atencao_pendencias
FROM pastas;

-- name: CriarCliente :one
-- Pasta nova nasce em falta_documento (cenário 8). Repetir o Idempotency-Key devolve a pasta já criada (cenário 43):
-- o DO UPDATE sem mudança existe só para o RETURNING trazer a linha existente.
INSERT INTO clientes (tenant_id, nome, cpf_cnpj, nascimento, telefone, email, area, advogado_id, estagiario_id, numero_contrato,
                      palavras_chave, chave_idempotencia, grupo_id)
VALUES (@tenant_id, @nome, sqlc.narg(cpf_cnpj), sqlc.narg(nascimento), sqlc.narg(telefone), sqlc.narg(email), sqlc.narg(area),
        sqlc.narg(advogado_id), sqlc.narg(estagiario_id), sqlc.narg(numero_contrato), sqlc.narg(palavras_chave),
        sqlc.narg(chave_idempotencia), sqlc.narg(grupo_id))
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

-- name: EditarPasta :one
-- Só os campos listados em @campos mudam; o resto fica (cenário 16). Um UPDATE só: vale a última gravação (cenário 46).
-- Na mesma instrução grava em clientes_eventos o que mudou em status, advogado, urgência e cor (spec 074, cenário 8);
-- o responsável compara pelo id e guarda os nomes. editadas = 0 é pasta de outro tenant, arquivada ou inexistente.
-- Sem FOR UPDATE em "antes": a linha que o UPDATE da mesma instrução muda some do FOR UPDATE e nenhum evento era gravado;
-- o UPDATE já trava a linha e "antes" lê o valor anterior pelo mesmo snapshot.
WITH antes AS (
    SELECT c.status AS status_antes, c.urgencia AS urgencia_antes, c.cor AS cor_antes, c.advogado_id AS advogado_antes
    FROM clientes c
    WHERE c.tenant_id = @tenant_id AND c.id = @id AND c.arquivado_em IS NULL
), depois AS (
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
    cor             = CASE WHEN 'cor' = ANY(@campos::text[]) THEN sqlc.narg(cor) ELSE cor END,
    grupo_id        = CASE WHEN 'grupoId' = ANY(@campos::text[]) THEN sqlc.narg(grupo_id) ELSE grupo_id END,
    atualizado_em   = now()
WHERE tenant_id = @tenant_id AND id = @id AND arquivado_em IS NULL
RETURNING status, urgencia, cor, advogado_id
), eventos AS (
    INSERT INTO clientes_eventos (tenant_id, cliente_id, tipo, de, para, autor_id)
    SELECT @tenant_id, @id, e.tipo, e.de, e.para, sqlc.narg(autor_id)
    FROM antes, depois,
    LATERAL (VALUES
        ('status', antes.status_antes, depois.status, antes.status_antes, depois.status),
        ('urgencia', antes.urgencia_antes, depois.urgencia, antes.urgencia_antes, depois.urgencia),
        ('cor', antes.cor_antes, depois.cor, antes.cor_antes, depois.cor),
        ('responsavel', antes.advogado_antes::text, depois.advogado_id::text,
         (SELECT u.nome FROM usuarios u WHERE u.tenant_id = @tenant_id AND u.id = antes.advogado_antes),
         (SELECT u.nome FROM usuarios u WHERE u.tenant_id = @tenant_id AND u.id = depois.advogado_id))
    ) AS e(tipo, chave_de, chave_para, de, para)
    WHERE e.chave_de IS DISTINCT FROM e.chave_para
)
SELECT count(*)::bigint AS editadas FROM depois;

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

-- Modelos do barema (spec 031-C, parte 1). Toda query filtra tenant_id; os 6 iniciais vêm do gatilho da 0092.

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
-- Repetir a Idempotency-Key devolve o modelo já criado (criado = false) sem trocar os itens.
INSERT INTO modelos_barema (tenant_id, nome, area, tipo_demanda, chave_idempotencia)
VALUES (@tenant_id, @nome, sqlc.narg(area), sqlc.narg(tipo_demanda), sqlc.narg(chave_idempotencia))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
    DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING id, (xmax = 0)::boolean AS criado;

-- name: EditarModeloBarema :one
UPDATE modelos_barema SET nome = @nome, area = sqlc.narg(area), tipo_demanda = sqlc.narg(tipo_demanda)
WHERE tenant_id = @tenant_id AND id = @id
RETURNING base;

-- name: ApagarItensModeloBarema :exec
-- Primeiro passo da troca de itens; o INSERT vem em comando separado porque numa CTE o DELETE
-- e o INSERT veem o mesmo snapshot e a ordem repetida bate no índice único.
DELETE FROM itens_modelo_barema WHERE tenant_id = @tenant_id AND modelo_id = @modelo_id;

-- name: GravarItensModeloBarema :exec
-- Grava a lista nova em ordem; roda na transação de quem cria ou edita o modelo, depois do apagar.
INSERT INTO itens_modelo_barema (tenant_id, modelo_id, rotulo, ordem)
SELECT @tenant_id, @modelo_id, r.rotulo, r.ordem::integer
FROM unnest(@rotulos::text[]) WITH ORDINALITY AS r (rotulo, ordem);

-- name: ApagarModeloBarema :execrows
-- Os itens já copiados para as pastas ficam (modelo_id vira NULL, o nome segue no retrato).
DELETE FROM modelos_barema WHERE tenant_id = @tenant_id AND id = @id;

-- name: CopiarBaremaBase :exec
-- Pasta nova recebe o modelo base (cenário 11) na transação da criação; base sem item não copia nada.
INSERT INTO itens_barema (tenant_id, cliente_id, modelo_id, modelo_nome, rotulo, ordem)
SELECT m.tenant_id, @cliente_id, m.id, m.nome, i.rotulo, i.ordem
FROM modelos_barema m
JOIN itens_modelo_barema i ON i.tenant_id = m.tenant_id AND i.modelo_id = m.id
WHERE m.tenant_id = @tenant_id AND m.base
ON CONFLICT (tenant_id, cliente_id, modelo_id, ordem) DO NOTHING;

-- name: BuscarModeloBarema :one
-- O modelo que a Idempotency-Key repetida já criou.
SELECT m.id, m.nome, m.area, m.tipo_demanda, m.base,
       coalesce(array_agg(i.rotulo ORDER BY i.ordem) FILTER (WHERE i.id IS NOT NULL), '{}')::text[] AS itens
FROM modelos_barema m
LEFT JOIN itens_modelo_barema i ON i.tenant_id = m.tenant_id AND i.modelo_id = m.id
WHERE m.tenant_id = @tenant_id AND m.id = @id
GROUP BY m.id;

-- name: InserirAnexo :one
-- Spec 031-D, cenário 29: só na pasta ativa do escritório; nenhuma linha volta se a pasta não for dele.
-- Repetir a chave na mesma pasta não insere (a chave vale por cliente): nenhuma linha volta e quem chama busca o anexo pela chave.
INSERT INTO anexos_cliente (tenant_id, cliente_id, nome, midia_id, origem, enviado_por, chave_idempotencia, tipo)
SELECT c.tenant_id, c.id, @nome, @midia_id, @origem, sqlc.narg(enviado_por), sqlc.narg(chave_idempotencia), sqlc.narg(tipo)
FROM clientes c
WHERE c.tenant_id = @tenant_id AND c.id = @cliente_id AND c.arquivado_em IS NULL
ON CONFLICT (tenant_id, cliente_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL DO NOTHING
RETURNING id, criado_em;

-- name: RegistrarEventoAnexo :exec
-- Spec 074, cenário 8: na transação do envio, "fulano anexou <nome>".
INSERT INTO clientes_eventos (tenant_id, cliente_id, tipo, para, autor_id)
VALUES (@tenant_id, @cliente_id, 'anexo', @nome::text, sqlc.narg(autor_id));

-- name: ListarEventosDaPasta :many
-- Spec 074, cenário 8: até 100, mais novo primeiro, com o nome do autor; quem chama já conferiu a pasta do tenant.
SELECT e.id, e.tipo, e.de, e.para, e.autor_id, coalesce(u.nome, '')::text AS autor_nome, e.criado_em
FROM clientes_eventos e
LEFT JOIN usuarios u ON u.tenant_id = e.tenant_id AND u.id = e.autor_id
WHERE e.tenant_id = @tenant_id AND e.cliente_id = @cliente_id
ORDER BY e.criado_em DESC, e.id DESC
LIMIT 100;

-- name: AnexoPorChave :one
SELECT id FROM anexos_cliente
WHERE tenant_id = @tenant_id AND cliente_id = @cliente_id AND chave_idempotencia = @chave_idempotencia;

-- name: PastaAtiva :one
SELECT EXISTS (SELECT 1 FROM clientes WHERE tenant_id = @tenant_id AND id = @id AND arquivado_em IS NULL);

-- name: ListarAnexos :many
SELECT a.id, a.nome, a.origem, a.versao, a.criado_em, a.tipo, a.processo_id, m.mime, coalesce(m.tamanho, 0)::bigint AS tamanho,
       a.enviado_por, coalesce(u.nome, '')::text AS enviado_por_nome
FROM anexos_cliente a
JOIN midias m ON m.tenant_id = a.tenant_id AND m.id = a.midia_id
LEFT JOIN usuarios u ON u.tenant_id = a.tenant_id AND u.id = a.enviado_por
WHERE a.tenant_id = @tenant_id AND a.cliente_id = @cliente_id
  AND (sqlc.narg(processo_id)::uuid IS NULL OR a.processo_id = sqlc.narg(processo_id)::uuid)
ORDER BY a.criado_em DESC, a.id DESC
LIMIT 200;

-- name: RenomearAnexo :execrows
-- Cenário 30: troca o nome mostrado; o tipo só quando @mudar_tipo (spec 074: ausente fica, nulo tira).
UPDATE anexos_cliente SET nome = @nome,
    tipo = CASE WHEN @mudar_tipo::boolean THEN sqlc.narg(tipo) ELSE tipo END
WHERE tenant_id = @tenant_id AND id = @id;

-- name: MidiaDoAnexo :one
SELECT midia_id FROM anexos_cliente WHERE tenant_id = @tenant_id AND id = @id;

-- name: ApagarAnexo :one
DELETE FROM anexos_cliente WHERE tenant_id = @tenant_id AND id = @id RETURNING midia_id;

-- name: SoltarItemDoAnexo :exec
-- Cenário 32: item sem anexo volta a pendente (proposta aceita na spec, A DEFINIR 8).
UPDATE itens_barema SET anexo_id = NULL, status = 'pendente', atualizado_em = now()
WHERE tenant_id = @tenant_id AND anexo_id = @anexo_id;

-- name: LigarItemAoAnexo :one
-- Cenário 33: guardar e marcar numa operação. O item tem de ser desta pasta; volta o status de antes para o evento
-- de recebido sair só na troca. Sem linha = item de outra pasta ou de outro escritório.
WITH alvo AS (
    SELECT b.id, b.status AS antes FROM itens_barema b
    WHERE b.tenant_id = @tenant_id AND b.id = sqlc.arg(item_id) AND b.cliente_id = @cliente_id
    FOR UPDATE OF b
)
UPDATE itens_barema i SET status = 'recebido', anexo_id = @anexo_id, atualizado_por = @usuario_id, atualizado_em = now()
FROM alvo
WHERE i.tenant_id = @tenant_id AND i.id = alvo.id
RETURNING alvo.antes;

-- Barema da pasta (spec 031-C, parte 2).

-- name: ListarItensBarema :many
-- Os itens da pasta em ordem de modelo e de item; quem chama já conferiu que a pasta é do tenant e não está arquivada.
SELECT id, modelo_nome, rotulo, ordem, status, atualizado_por, atualizado_em
FROM itens_barema
WHERE tenant_id = @tenant_id AND cliente_id = @cliente_id
ORDER BY modelo_nome, ordem, id;

-- name: AtribuirModeloBarema :execrows
-- Copia os itens do modelo para a pasta (retrato, cenário 26); atribuir de novo não duplica (cenário 27).
-- Devolve as linhas novas: 0 = nada mudou e o evento não sai.
INSERT INTO itens_barema (tenant_id, cliente_id, modelo_id, modelo_nome, rotulo, ordem)
SELECT m.tenant_id, @cliente_id, m.id, m.nome, i.rotulo, i.ordem
FROM modelos_barema m
JOIN itens_modelo_barema i ON i.tenant_id = m.tenant_id AND i.modelo_id = m.id
WHERE m.tenant_id = @tenant_id AND m.id = @modelo_id
ON CONFLICT (tenant_id, cliente_id, modelo_id, ordem) DO NOTHING;

-- name: MarcarItemBarema :one
-- Marca pendente ou recebido guardando quem marcou (cenário 28). Item de outro tenant ou de pasta arquivada
-- não volta (404). Marcar com o mesmo status não regrava e devolve mudou = false, para o evento sair só na troca.
WITH alvo AS (
    SELECT i.id, i.cliente_id, i.status AS antes
    FROM itens_barema i
    JOIN clientes c ON c.tenant_id = i.tenant_id AND c.id = i.cliente_id AND c.arquivado_em IS NULL
    WHERE i.tenant_id = @tenant_id AND i.id = @id
    FOR UPDATE OF i
), mudou AS (
    UPDATE itens_barema SET status = @status, atualizado_por = @usuario_id, atualizado_em = now()
    FROM alvo
    WHERE itens_barema.tenant_id = @tenant_id AND itens_barema.id = alvo.id AND alvo.antes <> @status
    RETURNING itens_barema.id
)
SELECT alvo.cliente_id, EXISTS (SELECT 1 FROM mudou)::boolean AS mudou FROM alvo;

-- name: InserirAnexoDaPasta :one
-- Spec 077: importação e Caco (origem importacao/agente), com processo opcional; processo de outro cliente (pelo contato)
-- fica nulo.
-- Mesmo hash na mesma pasta não insere: nenhuma linha volta e quem chama busca por AnexoPorHash.
INSERT INTO anexos_cliente (tenant_id, cliente_id, nome, midia_id, origem, enviado_por, tipo, processo_id, hash_arquivo)
SELECT c.tenant_id, c.id, @nome, @midia_id, @origem, sqlc.narg(enviado_por), sqlc.narg(tipo), p.id, sqlc.narg(hash_arquivo)
FROM clientes c
LEFT JOIN processos p ON p.tenant_id = c.tenant_id AND p.id = sqlc.narg(processo_id)::uuid
    AND EXISTS (SELECT 1 FROM clientes_contatos cc
                WHERE cc.tenant_id = c.tenant_id AND cc.cliente_id = c.id AND cc.contato_id = p.contato_id)
WHERE c.tenant_id = @tenant_id AND c.id = @cliente_id AND c.arquivado_em IS NULL
ON CONFLICT (tenant_id, cliente_id, hash_arquivo) WHERE hash_arquivo IS NOT NULL DO NOTHING
RETURNING id, processo_id, criado_em;

-- name: AnexoPorHash :one
SELECT id, processo_id FROM anexos_cliente
WHERE tenant_id = @tenant_id AND cliente_id = @cliente_id AND hash_arquivo = @hash_arquivo;

-- name: DefinirProcessoAnexo :execrows
-- Spec 077: nulo solta; o processo tem de ser do mesmo cliente do anexo (0 linhas = anexo ou processo alheio).
UPDATE anexos_cliente a SET processo_id = sqlc.narg(processo_id)::uuid
WHERE a.tenant_id = @tenant_id AND a.cliente_id = @cliente_id AND a.id = @id
  AND (sqlc.narg(processo_id)::uuid IS NULL OR EXISTS (
      SELECT 1 FROM processos p WHERE p.tenant_id = a.tenant_id AND p.id = sqlc.narg(processo_id)::uuid
        AND EXISTS (SELECT 1 FROM clientes_contatos cc
                    WHERE cc.tenant_id = a.tenant_id AND cc.cliente_id = a.cliente_id AND cc.contato_id = p.contato_id)));

-- name: InserirPendencia :one
-- Chave repetida na mesma pasta não duplica: devolve a existente.
INSERT INTO pendencias_cliente (tenant_id, cliente_id, tipo, descricao, chave)
VALUES (@tenant_id, @cliente_id, @tipo, @descricao, sqlc.narg(chave))
ON CONFLICT (tenant_id, cliente_id, chave) WHERE chave IS NOT NULL DO UPDATE SET chave = EXCLUDED.chave
RETURNING id, criado_em;

-- name: ListarPendencias :many
-- Abertas primeiro, mais novas no topo.
SELECT id, tipo, descricao, criado_em, resolvida_em, resolvida_por
FROM pendencias_cliente
WHERE tenant_id = @tenant_id AND cliente_id = @cliente_id
ORDER BY resolvida_em IS NOT NULL, criado_em DESC
LIMIT 200;

-- name: ResolverPendencia :execrows
-- 0 linhas: já resolvida, de outra pasta ou de outro escritório.
UPDATE pendencias_cliente SET resolvida_em = now(), resolvida_por = sqlc.narg(usuario_id)
WHERE tenant_id = @tenant_id AND cliente_id = @cliente_id AND id = @id AND resolvida_em IS NULL;

-- name: InserirHistorico :exec
-- autor_id nulo + autor_nome 'Caco' para o agente. Chave repetida não duplica (reimportação).
INSERT INTO clientes_historico (tenant_id, cliente_id, autor_id, autor_nome, acao, antes, depois, chave)
VALUES (@tenant_id, @cliente_id, sqlc.narg(autor_id), @autor_nome, @acao, sqlc.narg(antes), sqlc.narg(depois), sqlc.narg(chave))
ON CONFLICT (tenant_id, cliente_id, chave) WHERE chave IS NOT NULL DO NOTHING;

-- name: ListarHistorico :many
SELECT h.id, h.acao, h.antes, h.depois, h.autor_id,
       coalesce(nullif(h.autor_nome, ''), u.nome, '')::text AS autor_nome, h.criado_em
FROM clientes_historico h
LEFT JOIN usuarios u ON u.tenant_id = h.tenant_id AND u.id = h.autor_id
WHERE h.tenant_id = @tenant_id AND h.cliente_id = @cliente_id
ORDER BY h.criado_em DESC, h.id DESC
LIMIT 200;

-- name: ListarNovidadesCaco :many
-- O que o Caco fez nas pastas (autor_id nulo e autor_nome 'Caco'), mais novo primeiro.
SELECT h.id, h.cliente_id, c.nome AS cliente_nome, h.acao, h.depois, h.criado_em
FROM clientes_historico h
JOIN clientes c ON c.tenant_id = h.tenant_id AND c.id = h.cliente_id
WHERE h.tenant_id = @tenant_id AND h.autor_id IS NULL AND h.autor_nome = 'Caco'
  AND c.arquivado_em IS NULL
  AND h.criado_em > coalesce(sqlc.narg(desde)::timestamptz, '-infinity')
ORDER BY h.criado_em DESC, h.id DESC
LIMIT 50;

-- name: TravarClienteParaApagar :one
-- Apagar de vez (pedido do Thiago, 16/12/2026): trava a pasta e conta os recebimentos (FK restrict).
SELECT (SELECT count(*) FROM recebimentos r WHERE r.tenant_id = @tenant_id AND r.cliente_id = @id)::bigint AS recebimentos
FROM clientes c WHERE c.tenant_id = @tenant_id AND c.id = @id FOR UPDATE OF c;

-- name: ApagarAcoesCacoDoCliente :exec
DELETE FROM caco_acoes WHERE tenant_id = @tenant_id AND (cliente_id = @id OR alvo = @id::text);

-- name: ApagarDependentesDoCliente :exec
-- Filhos sem cascade; históricos, eventos, pendências e memórias do Caco saem por cascade; tarefas, chat e fontes
-- ficam com NULL.
WITH ib AS (DELETE FROM itens_barema WHERE tenant_id = $1::uuid AND cliente_id = $2::uuid),
     au AS (DELETE FROM audiencias WHERE tenant_id = $1::uuid AND cliente_id = $2::uuid),
     pr AS (DELETE FROM propostas WHERE tenant_id = $1::uuid AND cliente_id = $2::uuid),
     pv AS (DELETE FROM pos_venda_contatos WHERE tenant_id = $1::uuid AND cliente_id = $2::uuid),
     cc AS (DELETE FROM clientes_contatos WHERE tenant_id = $1::uuid AND cliente_id = $2::uuid)
DELETE FROM anexos_cliente WHERE tenant_id = $1::uuid AND cliente_id = $2::uuid;

-- name: ApagarCliente :exec
DELETE FROM clientes WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarGruposClientes :many
-- As pastas de clientes do escritório em ordem de nome, com quantos clientes não arquivados cada uma tem (spec 092).
SELECT g.id, g.nome,
       (SELECT count(*) FROM clientes c WHERE c.tenant_id = g.tenant_id AND c.grupo_id = g.id
            AND c.arquivado_em IS NULL)::bigint AS clientes
FROM grupos_clientes g
WHERE g.tenant_id = @tenant_id
ORDER BY lower(g.nome), g.id;

-- name: CriarGrupoCliente :one
-- Nome repetido (sem diferença de maiúscula) bate no índice grupos_clientes_nome e vira 409 (spec 092, critério 1).
INSERT INTO grupos_clientes (tenant_id, nome) VALUES (@tenant_id, @nome)
RETURNING id, nome;

-- name: RenomearGrupoCliente :one
-- Sem linha = pasta de outro escritório ou inexistente (404).
UPDATE grupos_clientes SET nome = @nome, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id, nome;

-- name: ApagarGrupoCliente :execrows
-- Os clientes da pasta ficam sem pasta pelo ON DELETE SET NULL (spec 092, critério 4).
DELETE FROM grupos_clientes WHERE tenant_id = @tenant_id AND id = @id;

-- name: DadosDosCandidatos :many
-- Spec 115, item 14b: o que separa os homônimos. A linha do cliente travado só vem para a direção (spec 094).
SELECT c.id, coalesce(c.cpf_cnpj, '')::text AS cpf, c.criado_em,
       coalesce(u.nome || CASE WHEN u.ativo THEN '' ELSE ' (saiu do escritório)' END, '')::text AS advogado
FROM clientes c
LEFT JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.advogado_id
WHERE c.tenant_id = @tenant_id AND c.id = ANY(@ids::uuid[]) AND (c.processamento_autorizado OR @direcao::boolean);

-- name: ClientesTravados :many
-- Spec 094: clientes com o processamento travado, arquivados inclusive (o histórico deles segue restrito ao admin).
SELECT id FROM clientes WHERE tenant_id = @tenant_id AND NOT processamento_autorizado ORDER BY id;

-- name: ClientesValidos :many
-- Spec 094 (Fase 2, item 1): os clientes que existem no escritório. Excluir apaga a linha (ApagarCliente), então
-- excluído não volta; arquivado segue válido (é o mesmo cliente, só fora da lista).
SELECT id FROM clientes WHERE tenant_id = @tenant_id ORDER BY id;

-- name: NomesDeClientes :many
-- Spec 094 (Fase 2 complementar): o nome de cada cliente pedido, só do tenant; excluído (DELETE) não volta.
SELECT id, nome FROM clientes WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]);

-- Spec 096 (pendências por pessoa no Meu Painel). Só pastas não arquivadas; usuario nulo traz todas (admin), senão só
-- as pastas em que a pessoa é advogado ou estagiário.

-- name: DocumentosFaltandoPorPasta :many
-- Uma linha por pasta com item do barema pendente: os rótulos na ordem do barema (modelo e item, como a aba mostra).
SELECT c.id AS cliente_id, c.nome AS cliente_nome, c.advogado_id, c.estagiario_id,
       string_agg(DISTINCT ib.modelo_nome, ', ' ORDER BY ib.modelo_nome)::text AS modelos,
       array_agg(ib.rotulo ORDER BY ib.modelo_nome, ib.ordem, ib.id)::text[] AS rotulos,
       min(ib.criado_em)::timestamptz AS desde
FROM clientes c
JOIN itens_barema ib ON ib.tenant_id = c.tenant_id AND ib.cliente_id = c.id AND ib.status = 'pendente'
WHERE c.tenant_id = @tenant_id AND c.arquivado_em IS NULL
  AND (sqlc.narg(usuario_id)::uuid IS NULL OR sqlc.narg(usuario_id)::uuid IN (c.advogado_id, c.estagiario_id))
GROUP BY c.id, c.nome, c.advogado_id, c.estagiario_id
ORDER BY desde, c.id;

-- name: PendenciasAbertasPorPasta :many
-- As pendências não resolvidas, com quem cuida da pasta; a mais antiga primeiro.
SELECT p.id, p.cliente_id, c.nome AS cliente_nome, c.advogado_id, c.estagiario_id, p.tipo, p.descricao, p.criado_em
FROM pendencias_cliente p
JOIN clientes c ON c.tenant_id = p.tenant_id AND c.id = p.cliente_id AND c.arquivado_em IS NULL
WHERE p.tenant_id = @tenant_id AND p.resolvida_em IS NULL
  AND (sqlc.narg(usuario_id)::uuid IS NULL OR sqlc.narg(usuario_id)::uuid IN (c.advogado_id, c.estagiario_id))
ORDER BY p.criado_em, p.id;

-- name: NomesDeClientesComPalavra :many
-- Spec 107, item 2: os nomes de cliente, também os arquivados, que dividem alguma palavra com o tema da pesquisa.
SELECT DISTINCT nome FROM clientes
WHERE tenant_id = @tenant_id AND regexp_split_to_array(nome_normalizado(nome), '[^[:alnum:]]+') && @palavras::text[];

-- name: NomesDasPastas :many
-- Spec 115, item 13b: só id e nome, também das arquivadas, para achar o nome escrito errado (plataforma/nome).
SELECT id, nome, (arquivado_em IS NOT NULL)::boolean AS arquivada FROM clientes WHERE tenant_id = @tenant_id ORDER BY nome, id;

-- name: ListarPastasAtivas :many
-- Cruza escritórios de propósito: é a lista do vincular-importados, só ids.
SELECT tenant_id, id FROM clientes WHERE arquivado_em IS NULL ORDER BY tenant_id, criado_em;

-- Spec 115, item 14b: o histórico de um cliente (controladoria/dossie).

-- name: PastaDoDossie :one
-- A pasta pelo id, também a arquivada (VerPasta só lê a ativa), com o nome de quem cuida; quem saiu do escritório vem marcado, para
-- não passar por quem cuida hoje (spec 116, item 34; a mesma marca nas tarefas do cliente, em tarefa/queries.sql).
SELECT c.id, c.nome, c.status, c.criado_em, c.arquivado_em, c.processamento_autorizado,
       coalesce(adv.nome || CASE WHEN adv.ativo THEN '' ELSE ' (saiu do escritório)' END, '')::text AS advogado_nome,
       coalesce(est.nome || CASE WHEN est.ativo THEN '' ELSE ' (saiu do escritório)' END, '')::text AS estagiario_nome
FROM clientes c
LEFT JOIN usuarios adv ON adv.tenant_id = c.tenant_id AND adv.id = c.advogado_id
LEFT JOIN usuarios est ON est.tenant_id = c.tenant_id AND est.id = c.estagiario_id
WHERE c.tenant_id = @tenant_id AND c.id = @cliente_id;

-- name: QuemSaiu :many
-- Spec 116, item 34: das pessoas dadas, as que saíram do escritório.
SELECT id::text AS id FROM usuarios WHERE tenant_id = @tenant_id AND id::text = ANY(@ids::text[]) AND NOT ativo;

-- name: FatosDaPasta :many
-- Mudança na pasta, pendência resolvida e documento recebido, cada fato uma vez: o evento de anexo, o documento_guardado
-- e as pendências do histórico repetem as tabelas donas, e a cor é só da tela. O arquivo de @nas_tarefas já sai como anexo da tarefa
-- que o levou para a pasta (spec 116, item 36). providencia é o que pessoa ou Caco fez;
-- até @teto de cada lado, para o último feito por alguém não sumir atrás da importação. total conta todos.
WITH fatos AS (
    SELECT 'evento'::text AS origem, e.tipo::text AS acao, coalesce(e.de, '')::text AS de, coalesce(e.para, '')::text AS para,
           e.autor_id, ''::text AS autor, e.criado_em AS em, e.id AS fato_id
    FROM clientes_eventos e
    WHERE e.tenant_id = @tenant_id AND e.cliente_id = @cliente_id AND e.tipo NOT IN ('anexo', 'cor')
    UNION ALL
    SELECT 'historico', h.acao, coalesce(h.antes::text, ''), coalesce(h.depois::text, ''), h.autor_id,
           coalesce(h.autor_nome, ''), h.criado_em, h.id
    FROM clientes_historico h
    WHERE h.tenant_id = @tenant_id AND h.cliente_id = @cliente_id
      AND h.acao NOT IN ('documento_guardado', 'pendencia_registrada', 'pendencia_resolvida', 'tarefa_importada',
                         'importados_vinculados')
    UNION ALL
    SELECT 'pendencia', p.tipo, '', p.descricao, p.resolvida_por, '', p.resolvida_em, p.id
    FROM pendencias_cliente p
    WHERE p.tenant_id = @tenant_id AND p.cliente_id = @cliente_id AND p.resolvida_em IS NOT NULL
    UNION ALL
    SELECT 'documento', a.origem, '', a.nome, a.enviado_por, CASE WHEN a.origem = 'agente' THEN 'Caco' ELSE '' END, a.criado_em, a.id
    FROM anexos_cliente a
    WHERE a.tenant_id = @tenant_id AND a.cliente_id = @cliente_id AND (a.midia_id = ANY(@nas_tarefas::uuid[])) IS NOT TRUE
    UNION ALL
    SELECT 'barema', i.modelo_nome, '', i.rotulo, i.atualizado_por, '', i.atualizado_em, i.id
    FROM itens_barema i
    WHERE i.tenant_id = @tenant_id AND i.cliente_id = @cliente_id AND i.status = 'recebido' AND i.anexo_id IS NULL
), marcados AS (
    SELECT f.*, (NOT (f.origem = 'documento' AND f.acao = 'importacao')
                 AND (f.autor_id IS NOT NULL OR f.autor <> ''))::boolean AS providencia
    FROM fatos f
)
SELECT x.origem, x.acao, x.de, x.para, coalesce(nullif(x.autor, ''), u.nome, '')::text AS quem, x.em::timestamptz AS em,
       x.providencia, x.total
FROM (SELECT m.*, count(*) OVER ()::integer AS total,
             row_number() OVER (PARTITION BY m.providencia ORDER BY m.em DESC, m.fato_id DESC) AS ordem
      FROM marcados m) x
LEFT JOIN usuarios u ON u.tenant_id = @tenant_id AND u.id = x.autor_id
WHERE x.ordem <= @teto::integer
ORDER BY x.em DESC, x.fato_id DESC;

-- name: PendenciasAbertasDaPasta :many
-- A mais antiga primeiro, com quem registrou: o histórico guarda o tipo e o texto, que são a chave da pendência.
SELECT p.tipo, p.descricao, p.criado_em, count(*) OVER ()::integer AS total,
       coalesce((SELECT coalesce(nullif(h.autor_nome, ''), u.nome) FROM clientes_historico h
                 LEFT JOIN usuarios u ON u.tenant_id = h.tenant_id AND u.id = h.autor_id
                 WHERE h.tenant_id = p.tenant_id AND h.cliente_id = p.cliente_id AND h.acao = 'pendencia_registrada'
                   AND h.depois->>'tipo' = p.tipo AND h.depois->>'texto' = p.descricao
                 ORDER BY h.criado_em LIMIT 1), '')::text AS quem
FROM pendencias_cliente p
WHERE p.tenant_id = @tenant_id AND p.cliente_id = @cliente_id AND p.resolvida_em IS NULL
ORDER BY p.criado_em, p.id
LIMIT @teto;

-- name: DocumentosPendentesDaPasta :many
SELECT i.rotulo, i.modelo_nome, i.criado_em, count(*) OVER ()::integer AS total
FROM itens_barema i
WHERE i.tenant_id = @tenant_id AND i.cliente_id = @cliente_id AND i.status = 'pendente'
ORDER BY i.modelo_nome, i.ordem, i.id
LIMIT @teto;
