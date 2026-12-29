-- name: GarantirPapeis :execrows
-- Cada papel que ainda não existe nasce desligado, com a versão 1 publicada (spec 018, cenário 26); o que já existe
-- fica como está. papeis: [{"papel", "instrucoes", "palavras": [...]}]. Devolve quantos papéis nasceram agora.
-- Os ids saem antes para o agente já nascer apontando a versão (a FK confere no fim do comando).
WITH novos AS MATERIALIZED (
    SELECT e.item ->> 'papel' AS papel, uuidv7() AS agente_id, uuidv7() AS versao_id,
           e.item ->> 'instrucoes' AS instrucoes,
           ARRAY(SELECT jsonb_array_elements_text(COALESCE(e.item -> 'palavras', '[]'))) AS palavras
    FROM jsonb_array_elements(sqlc.arg(papeis)::jsonb) AS e (item)
), criados AS (
    INSERT INTO agentes (id, tenant_id, papel, versao_publicada_id)
    SELECT n.agente_id, sqlc.arg(tenant_id)::uuid, n.papel, n.versao_id FROM novos n
    ON CONFLICT (tenant_id, papel) WHERE papel <> 'criado' DO NOTHING
    RETURNING id, papel
)
INSERT INTO versoes_agente (id, tenant_id, agente_id, numero, status, instrucoes, palavras_passagem, publicada_em)
SELECT n.versao_id, sqlc.arg(tenant_id)::uuid, c.id, 1, 'publicada', n.instrucoes, n.palavras, now()
FROM criados c
JOIN novos n ON n.agente_id = c.id;

-- name: ListarPapeis :many
-- Papéis do sistema e agentes criados (spec 029): sistema primeiro, depois os criados ativos e os arquivados por último.
-- nome, assunto e exemplos só vêm nos criados; numeros = os de agentes_numeros (vale quando todos_os_numeros é falso).
SELECT a.id, a.papel, a.ligado, v.numero AS versao_publicada, a.nome, a.assunto, a.exemplos, a.arquivado_em,
       a.todos_os_numeros, a.atende_instagram, a.modo_assistido,
       ARRAY(SELECT n.canal_whatsapp_id FROM agentes_numeros n
             WHERE n.tenant_id = a.tenant_id AND n.agente_id = a.id
             ORDER BY n.canal_whatsapp_id)::uuid[] AS numeros
FROM agentes a
JOIN versoes_agente v ON v.tenant_id = a.tenant_id AND v.id = a.versao_publicada_id
WHERE a.tenant_id = sqlc.arg(tenant_id)
ORDER BY a.papel = 'criado', a.arquivado_em IS NOT NULL, a.papel, lower(a.nome), a.id;

-- name: MudarLigado :one
-- Sem linha de volta: o agente não existe no tenant. mudou vem do valor de antes, para o evento sair só quando trocou.
WITH antes AS (
    SELECT x.id, x.ligado FROM agentes x
    WHERE x.tenant_id = sqlc.arg(tenant_id) AND x.id = sqlc.arg(agente_id)
    FOR UPDATE
)
UPDATE agentes a SET ligado = sqlc.arg(ligado)
FROM antes
WHERE a.id = antes.id
RETURNING a.ligado, (antes.ligado <> a.ligado)::bool AS mudou;

-- name: LerPapelParaTurno :one
-- O que o turno usa: se está ligado e a versão publicada. Sem linha de volta: o papel não existe no tenant.
SELECT a.ligado, a.modo_assistido, v.id AS versao_id, v.numero AS versao, v.instrucoes, v.palavras_passagem
FROM agentes a
JOIN versoes_agente v ON v.tenant_id = a.tenant_id AND v.id = a.versao_publicada_id
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.papel = sqlc.arg(papel);

-- name: AbrirTurno :one
-- Turno ainda aberto do mesmo gatilho volta com o mesmo id: a nova tentativa do job retoma (cenário 12).
-- Sem linha de volta (pgx.ErrNoRows): o gatilho já tem turno fechado, ou seja, já foi respondido.
-- versao_id: a versão publicada que o turno leu (spec 024); a retomada fica com a do primeiro.
INSERT INTO turnos_agente (tenant_id, conversa_id, mensagem_gatilho_id, versao_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(conversa_id), sqlc.arg(mensagem_gatilho_id), sqlc.narg(versao_id))
ON CONFLICT (tenant_id, mensagem_gatilho_id) DO UPDATE SET iniciado_em = turnos_agente.iniciado_em
    WHERE turnos_agente.terminado_em IS NULL
RETURNING id;

-- name: SomarUsoDoTurno :execrows
-- Cada tentativa soma o que gastou no turno aberto, inclusive a que falhou; 0 linhas = fechado ou não é do tenant.
UPDATE turnos_agente
SET modelo         = sqlc.arg(modelo),
    tokens_entrada = tokens_entrada + sqlc.arg(tokens_entrada)::int,
    tokens_saida   = tokens_saida + sqlc.arg(tokens_saida)::int,
    custo_centavos = custo_centavos + sqlc.arg(custo_centavos)::float8
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND terminado_em IS NULL;

-- name: FecharTurno :execrows
-- Fecha uma vez só: 0 linhas = já fechado ou não é do tenant. O gasto já entrou pelo SomarUsoDoTurno.
UPDATE turnos_agente
SET resultado          = sqlc.arg(resultado)::text,
    motivo             = sqlc.arg(motivo),
    vetos              = sqlc.arg(vetos),
    ferramentas        = sqlc.arg(ferramentas),
    falhas_ferramentas = sqlc.arg(falhas_ferramentas),
    terminado_em       = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND terminado_em IS NULL;

-- name: TravarConversa :one
-- Um turno por conversa (cenário 4), sem prender conexão: a trava é uma linha com prazo. Livre ou vencida, quem
-- chama pega (true); ainda no prazo de outro, false.
WITH pegou AS (
    INSERT INTO travas_turno (tenant_id, conversa_id, ate)
    VALUES (sqlc.arg(tenant_id), sqlc.arg(conversa_id), sqlc.arg(ate))
    ON CONFLICT (tenant_id, conversa_id) DO UPDATE SET ate = EXCLUDED.ate
        WHERE travas_turno.ate < now()
    RETURNING 1
)
SELECT EXISTS (SELECT 1 FROM pegou)::bool AS travou;

-- name: DestravarConversa :exec
-- Só a própria trava, pelo prazo que o turno gravou: o turno atrasado não solta a de quem retomou a trava vencida.
DELETE FROM travas_turno
WHERE tenant_id = sqlc.arg(tenant_id) AND conversa_id = sqlc.arg(conversa_id) AND ate = sqlc.arg(ate);

-- name: AtendimentoLigado :one
-- Para pedir o turno na transação da mensagem nova: o papel de atendimento existe e está ligado.
SELECT EXISTS (
    SELECT 1 FROM agentes WHERE tenant_id = sqlc.arg(tenant_id) AND papel = 'atendimento' AND ligado)::bool AS ligado;

-- name: LerVersoesAtuais :many
-- A tela "Agente": de cada papel do tenant, a versão publicada e o rascunho, quando há. Quem criou e quem publicou
-- vêm como id (nulo na versão do sistema); o nome sai do módulo usuario (usuarios é dele, decisão 003).
SELECT a.id AS agente_id, a.papel, v.numero, v.status, v.instrucoes, v.palavras_passagem, v.criada_por, v.criada_em,
       v.publicada_por, v.publicada_em
FROM agentes a
JOIN versoes_agente v ON v.tenant_id = a.tenant_id AND v.agente_id = a.id
WHERE a.tenant_id = sqlc.arg(tenant_id) AND v.status IN ('publicada', 'rascunho')
ORDER BY a.papel, v.numero;

-- name: TravarAgente :one
-- Primeiro comando da transação que salva, publica ou reverte: quem chega depois espera, e o comando seguinte já lê
-- o que o primeiro gravou (Read Committed tira foto nova a cada comando). Sem linha de volta: o agente não existe no tenant.
SELECT id, versao_publicada_id FROM agentes
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(agente_id)
FOR UPDATE;

-- name: SalvarRascunho :one
-- Cria o rascunho com o número seguinte ou troca o que existe (um por agente; dois salvando, vale o último).
-- Só o rascunho muda: o alvo do conflito é o índice parcial de rascunho. Sem linha de volta: o agente não é do tenant.
INSERT INTO versoes_agente (tenant_id, agente_id, numero, status, instrucoes, palavras_passagem, criada_por)
SELECT a.tenant_id, a.id,
       (SELECT max(m.numero) + 1 FROM versoes_agente m WHERE m.tenant_id = a.tenant_id AND m.agente_id = a.id),
       'rascunho', sqlc.arg(instrucoes), COALESCE(sqlc.arg(palavras_passagem)::text[], '{}'), sqlc.arg(criada_por)
FROM agentes a
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(agente_id)
ON CONFLICT (tenant_id, agente_id) WHERE status = 'rascunho' DO UPDATE
    SET instrucoes = EXCLUDED.instrucoes, palavras_passagem = EXCLUDED.palavras_passagem,
        criada_por = EXCLUDED.criada_por, criada_em = now()
    WHERE versoes_agente.status = 'rascunho'
RETURNING numero;

-- name: CopiarParaRascunho :one
-- Reverter: o rascunho passa a ter as instruções e as palavras da versão escolhida (cria ou troca o atual).
-- Sem linha de volta: a versão não existe no agente do tenant.
INSERT INTO versoes_agente (tenant_id, agente_id, numero, status, instrucoes, palavras_passagem, criada_por)
SELECT o.tenant_id, o.agente_id,
       (SELECT max(m.numero) + 1 FROM versoes_agente m WHERE m.tenant_id = o.tenant_id AND m.agente_id = o.agente_id),
       'rascunho', o.instrucoes, o.palavras_passagem, sqlc.arg(criada_por)
FROM versoes_agente o
WHERE o.tenant_id = sqlc.arg(tenant_id) AND o.agente_id = sqlc.arg(agente_id) AND o.numero = sqlc.arg(numero)
ON CONFLICT (tenant_id, agente_id) WHERE status = 'rascunho' DO UPDATE
    SET instrucoes = EXCLUDED.instrucoes, palavras_passagem = EXCLUDED.palavras_passagem,
        criada_por = EXCLUDED.criada_por, criada_em = now()
    WHERE versoes_agente.status = 'rascunho'
RETURNING numero;

-- name: PublicarRascunho :one
-- Cenário 28, num comando: a publicada vira superada, o rascunho vira publicada e o agente passa a apontar para ele.
-- Os subcomandos veem a mesma foto, então a publicada de antes nunca é o rascunho. Sem linha de volta: não há rascunho.
WITH publicada AS (
    UPDATE versoes_agente
    SET status = 'publicada', publicada_em = now(), publicada_por = sqlc.arg(publicada_por)
    WHERE tenant_id = sqlc.arg(tenant_id) AND agente_id = sqlc.arg(agente_id) AND status = 'rascunho'
    RETURNING id, numero
), superada AS (
    UPDATE versoes_agente v SET status = 'superada'
    FROM publicada
    WHERE v.tenant_id = sqlc.arg(tenant_id) AND v.agente_id = sqlc.arg(agente_id) AND v.status = 'publicada'
)
UPDATE agentes a SET versao_publicada_id = publicada.id
FROM publicada
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(agente_id)
RETURNING publicada.numero;

-- name: ListarVersoes :many
-- Histórico (cenário 30): as 50 mais novas do agente no tenant; quem criou e publicou como id, como em LerVersoesAtuais.
SELECT v.numero, v.status, v.instrucoes, v.palavras_passagem, v.criada_por, v.criada_em, v.publicada_por, v.publicada_em
FROM versoes_agente v
WHERE v.tenant_id = sqlc.arg(tenant_id) AND v.agente_id = sqlc.arg(agente_id)
ORDER BY v.numero DESC
LIMIT 50;

-- name: SomarConsumo :one
-- Spec 023, cenário 1: soma o custo de uma chamada ao modelo no gasto do mês, sem ler antes; devolve o total para o
-- chamador conferir os 80% e o teto. mes é o primeiro dia do mês em São Paulo.
INSERT INTO consumo_ia (tenant_id, mes, centavos)
VALUES (sqlc.arg(tenant_id), sqlc.arg(mes), sqlc.arg(centavos)::float8)
ON CONFLICT (tenant_id, mes) DO UPDATE SET centavos = consumo_ia.centavos + EXCLUDED.centavos
RETURNING centavos::float8;

-- name: MarcarAviso80 :execrows
-- Cenário 12: só quem virou o flag (1 linha) manda o aviso de 80%; 0 = já avisado no mês ou sem gasto no mês.
UPDATE consumo_ia SET avisou_80 = true
WHERE tenant_id = sqlc.arg(tenant_id) AND mes = sqlc.arg(mes) AND NOT avisou_80;

-- name: MarcarAvisoTeto :execrows
-- Cenário 12: só quem virou o flag (1 linha) manda o aviso do teto; 0 = já avisado no mês ou sem gasto no mês.
UPDATE consumo_ia SET avisou_teto = true
WHERE tenant_id = sqlc.arg(tenant_id) AND mes = sqlc.arg(mes) AND NOT avisou_teto;

-- name: LerUsoDoMes :one
-- Sempre uma linha: centavos 0 sem gasto no mês; teto_centavos nulo = sem teto próprio, vale o padrão do env
-- (numeric sem cast: o cast para float8 faria o sqlc perder o nulo).
SELECT COALESCE(c.centavos, 0)::float8 AS centavos, t.teto_centavos
FROM (SELECT sqlc.arg(tenant_id)::uuid AS tenant_id) p
LEFT JOIN consumo_ia c ON c.tenant_id = p.tenant_id AND c.mes = sqlc.arg(mes)
LEFT JOIN tetos_ia t ON t.tenant_id = p.tenant_id;

-- name: DefinirTeto :exec
-- Cenário 4 (nm teto-ia <tenant> <dolares>): cria ou troca o teto próprio do escritório.
INSERT INTO tetos_ia (tenant_id, teto_centavos)
VALUES (sqlc.arg(tenant_id), sqlc.arg(teto_centavos)::float8)
ON CONFLICT (tenant_id) DO UPDATE SET teto_centavos = EXCLUDED.teto_centavos;

-- name: ApagarTeto :execrows
-- Cenário 4 (nm teto-ia <tenant> padrao): volta ao padrão; 0 linhas = já estava no padrão.
DELETE FROM tetos_ia WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ListarAtendimentos :many
-- Spec 024, cenários 2-4: o mais novo primeiro, pelo cursor (iniciado_em, id); sem cursor, a primeira página.
-- resultado nulo = todos. O nome do contato vem do módulo conversa (ContatosDasConversas). agente (spec 029): só os
-- turnos que leram uma versão dele; o turno guarda a versão do agente que respondeu.
SELECT t.id, t.conversa_id, t.resultado, t.motivo, t.vetos, t.ferramentas, v.numero AS versao, t.iniciado_em,
       t.terminado_em
FROM turnos_agente t
LEFT JOIN versoes_agente v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id
WHERE t.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(resultado)::text IS NULL OR t.resultado = sqlc.narg(resultado)::text)
  AND (sqlc.narg(conversa_id)::uuid IS NULL OR t.conversa_id = sqlc.narg(conversa_id)::uuid)
  AND (sqlc.narg(agente)::uuid IS NULL OR v.agente_id = sqlc.narg(agente)::uuid)
  AND (sqlc.narg(antes_em)::timestamptz IS NULL
       OR (t.iniciado_em, t.id) < (sqlc.narg(antes_em)::timestamptz, sqlc.narg(antes_id)::uuid))
ORDER BY t.iniciado_em DESC, t.id DESC
LIMIT sqlc.arg(limite);

-- name: LerAtendimento :one
-- Cenários 5-7: sem linha de volta, o turno não é do tenant. versao nula = turno de antes da spec 024.
SELECT t.id, t.conversa_id, t.mensagem_gatilho_id, t.resultado, t.motivo, t.vetos, t.ferramentas,
       v.numero AS versao, t.iniciado_em, t.terminado_em
FROM turnos_agente t
LEFT JOIN versoes_agente v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id
WHERE t.tenant_id = sqlc.arg(tenant_id) AND t.id = sqlc.arg(id);

-- name: ResumoAtendimentos :one
-- Cenário 1, desde uma data: em andamento conta no total e fica fora das quatro contagens. agente: como em
-- ListarAtendimentos (spec 029).
SELECT count(*) AS total,
       count(*) FILTER (WHERE t.resultado = 'respondeu') AS respondeu,
       count(*) FILTER (WHERE t.resultado = 'passou') AS passou,
       count(*) FILTER (WHERE t.resultado = 'filtrado') AS filtrado,
       count(*) FILTER (WHERE t.resultado = 'falhou') AS falhou
FROM turnos_agente t
WHERE t.tenant_id = sqlc.arg(tenant_id) AND t.iniciado_em >= sqlc.arg(desde)::timestamptz
  AND (sqlc.narg(agente)::uuid IS NULL OR EXISTS (
       SELECT 1 FROM versoes_agente v
       WHERE v.tenant_id = t.tenant_id AND v.id = t.versao_id AND v.agente_id = sqlc.narg(agente)::uuid));

-- name: VetosDoResumo :many
-- Cenário 1: cada veto que barrou conta uma vez, o mais comum primeiro.
SELECT e.codigo::text AS codigo, count(*) AS vezes
FROM turnos_agente t, jsonb_array_elements_text(t.vetos) AS e (codigo)
WHERE t.tenant_id = sqlc.arg(tenant_id) AND t.iniciado_em >= sqlc.arg(desde)::timestamptz
  AND (sqlc.narg(agente)::uuid IS NULL OR EXISTS (
       SELECT 1 FROM versoes_agente v
       WHERE v.tenant_id = t.tenant_id AND v.id = t.versao_id AND v.agente_id = sqlc.narg(agente)::uuid))
GROUP BY e.codigo
ORDER BY vezes DESC, codigo;

-- name: PrimeiraRespostaDoResumo :one
-- Spec 052, cenário 1: do início do turno até a resposta, nos que responderam; sem nenhum, respondidos 0 e
-- média e mediana 0, que o caso de uso não mostra.
SELECT count(*) AS respondidos,
       COALESCE(avg(extract(epoch FROM t.terminado_em - t.iniciado_em)), 0)::float8 AS media,
       COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM t.terminado_em - t.iniciado_em)), 0)::float8 AS mediana
FROM turnos_agente t
WHERE t.tenant_id = sqlc.arg(tenant_id) AND t.iniciado_em >= sqlc.arg(desde)::timestamptz
  AND t.resultado = 'respondeu' AND t.terminado_em IS NOT NULL
  AND (sqlc.narg(agente)::uuid IS NULL OR EXISTS (
       SELECT 1 FROM versoes_agente v
       WHERE v.tenant_id = t.tenant_id AND v.id = t.versao_id AND v.agente_id = sqlc.narg(agente)::uuid));

-- name: VetosPorVersao :many
-- Spec 052, cenário 3: vetos dos turnos de cada versão, o mais comum primeiro; agente nulo = todos do tenant.
SELECT v.agente_id, v.numero, e.codigo::text AS codigo, count(*) AS vezes
FROM turnos_agente t
JOIN versoes_agente v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id,
     jsonb_array_elements_text(t.vetos) AS e (codigo)
WHERE t.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(agente)::uuid IS NULL OR v.agente_id = sqlc.narg(agente)::uuid)
GROUP BY v.agente_id, v.numero, e.codigo
ORDER BY vezes DESC, codigo;

-- name: FerramentasDoResumo :many
-- Cenário 1: cada chamada conta uma vez em vezes; falhas = as vezes em que a mesma ferramenta devolveu erro ao modelo.
WITH t AS (
    SELECT x.ferramentas, x.falhas_ferramentas FROM turnos_agente x
    WHERE x.tenant_id = sqlc.arg(tenant_id) AND x.iniciado_em >= sqlc.arg(desde)::timestamptz
      AND (sqlc.narg(agente)::uuid IS NULL OR EXISTS (
           SELECT 1 FROM versoes_agente v
           WHERE v.tenant_id = x.tenant_id AND v.id = x.versao_id AND v.agente_id = sqlc.narg(agente)::uuid))
), usadas AS (
    SELECT e.nome, count(*) AS vezes FROM t, jsonb_array_elements_text(t.ferramentas) AS e (nome) GROUP BY e.nome
), falhas AS (
    SELECT e.nome, count(*) AS falhas FROM t, jsonb_array_elements_text(t.falhas_ferramentas) AS e (nome) GROUP BY e.nome
)
SELECT u.nome::text AS nome, u.vezes, COALESCE(f.falhas, 0)::bigint AS falhas
FROM usadas u
LEFT JOIN falhas f ON f.nome = u.nome
ORDER BY u.vezes DESC, u.nome;

-- name: IDDoPapel :one
-- Só papel do sistema: os criados são muitos por tenant e se acham pelo id (AgentePorChave).
SELECT id FROM agentes WHERE tenant_id = @tenant_id AND papel = @papel AND papel <> 'criado';

-- name: AgendarRetorno :one
-- Spec 028, cenários 1 e 3: sem linha de volta, a conversa já tem um retorno vivo (409; VerRetornoVivo diz a data).
INSERT INTO retornos (tenant_id, conversa_id, motivo, prometido, para_quando, agendado_por_usuario)
VALUES (@tenant_id, @conversa_id, @motivo, @prometido, @para_quando, sqlc.narg(agendado_por_usuario))
ON CONFLICT (tenant_id, conversa_id) WHERE disparado_em IS NULL AND cancelado_em IS NULL DO NOTHING
RETURNING *;

-- name: RemarcarRetorno :one
-- Cenário 3: muda só o vivo; sem linha, não há retorno vivo (404) ou o disparo ganhou a corrida.
UPDATE retornos
SET motivo = @motivo, prometido = @prometido, para_quando = @para_quando, atualizado_em = now()
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND disparado_em IS NULL AND cancelado_em IS NULL
RETURNING *;

-- name: VerRetornoVivo :one
SELECT * FROM retornos
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND disparado_em IS NULL AND cancelado_em IS NULL;

-- name: CancelarRetorno :one
-- Cenários 9 e 12: cancelado_por_usuario nulo = o agente cancelou. Sem linha, não há vivo: o disparo ganhou a corrida.
UPDATE retornos
SET cancelado_em = now(), motivo_cancelamento = @motivo::text, cancelado_por_usuario = sqlc.narg(cancelado_por_usuario),
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND disparado_em IS NULL AND cancelado_em IS NULL
RETURNING *;

-- name: MarcarRetornoDisparado :one
-- Cenário 5, no job: só o vivo já vencido (um job antigo de retorno remarcado para depois não dispara). Sem linha, não dispara.
UPDATE retornos
SET disparado_em = now(), atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND disparado_em IS NULL AND cancelado_em IS NULL AND para_quando <= now()
RETURNING *;

-- name: CancelarRetornosDaConversa :many
-- Cenário 10 (equipe assumiu, opt-out, bloqueio): cancela o vivo, se houver, e devolve o que cancelou para o evento.
UPDATE retornos
SET cancelado_em = now(), motivo_cancelamento = @motivo::text, cancelado_por_usuario = sqlc.narg(cancelado_por_usuario),
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND disparado_em IS NULL AND cancelado_em IS NULL
RETURNING id, conversa_id;

-- name: CancelarRetornosDoContato :many
-- Spec 061, item 6: lead perdido cancela o vivo de todas as conversas do contato, na transação da perda.
UPDATE retornos r
SET cancelado_em = now(), motivo_cancelamento = @motivo::text, cancelado_por_usuario = sqlc.narg(cancelado_por_usuario),
    atualizado_em = now()
FROM conversas c
WHERE r.tenant_id = @tenant_id AND c.tenant_id = r.tenant_id AND c.id = r.conversa_id AND c.contato_id = @contato_id
  AND r.disparado_em IS NULL AND r.cancelado_em IS NULL
RETURNING r.id, r.conversa_id;

-- name: PerdaDaConversa :one
-- Spec 061, item 6: só leitura de contatos_funil (dono: funil), como contato/queries.sql. Sem linha: não está perdido.
SELECT f.perdido_em, f.motivo_perda::text AS motivo_perda
FROM conversas c
JOIN contatos_funil f ON f.tenant_id = c.tenant_id AND f.contato_id = c.contato_id
WHERE c.tenant_id = @tenant_id AND c.id = @conversa_id AND f.perdido_em IS NOT NULL;

-- name: ConversasComRetornoRecente :many
-- Cenário 11: das conversas da página, as que a automação "sem resposta" não cobra (retorno vivo ou disparado há < 24 h).
SELECT DISTINCT conversa_id FROM retornos
WHERE tenant_id = @tenant_id AND conversa_id = ANY (@conversa_ids::uuid[]) AND cancelado_em IS NULL
  AND (disparado_em IS NULL OR disparado_em > now() - interval '24 hours');

-- name: VerRetorno :one
-- O job do disparo lê o retorno em qualquer estado para decidir (cancelado, disparado, remarcado para depois).
SELECT * FROM retornos WHERE tenant_id = @tenant_id AND id = @id;

-- name: AbrirTurnoDoRetorno :one
-- Como AbrirTurno, com o retorno de gatilho: a retentativa do job retoma o turno aberto (mesma chave de envio).
-- Sem linha de volta (pgx.ErrNoRows): o turno do retorno já fechou.
INSERT INTO turnos_agente (tenant_id, conversa_id, retorno_id, versao_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(conversa_id), sqlc.arg(retorno_id), sqlc.narg(versao_id))
ON CONFLICT (tenant_id, retorno_id) DO UPDATE SET iniciado_em = turnos_agente.iniciado_em
    WHERE turnos_agente.terminado_em IS NULL
RETURNING id;

-- name: AbrirConsulta :one
-- Spec 021, cenários 1, 3 e 4: sem linha de volta, a conversa já tem consulta aberta (409; VerConsultaAberta diz qual).
-- O evento 'aberta' entra na mesma transação por InserirEventoConsulta.
INSERT INTO consultas (tenant_id, conversa_id, tipo, titulo, situacao, falta, origem, falas)
VALUES (@tenant_id, @conversa_id, @tipo, @titulo, @situacao, @falta, @origem, @falas)
ON CONFLICT (tenant_id, conversa_id) WHERE status IN ('aguardando_equipe', 'aguardando_cliente') DO NOTHING
RETURNING *;

-- name: VerConsultaAberta :one
SELECT * FROM consultas
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND status IN ('aguardando_equipe', 'aguardando_cliente');

-- name: VerConsulta :one
-- Em qualquer estado: transição sem linha de volta + consulta existente = 409; inexistente = 404.
SELECT * FROM consultas WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarConsultasDaConversa :many
-- Cenário 12: a aberta primeiro, depois as fechadas da mais nova para a mais velha. Eventos: ListarEventosDasConsultas.
SELECT * FROM consultas
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id
ORDER BY (status IN ('aguardando_equipe', 'aguardando_cliente')) DESC, aberta_em DESC, id DESC;

-- name: ListarEventosDasConsultas :many
-- Os eventos de várias consultas numa ida só (sem N+1); usuario_id vem como id: o nome sai do módulo usuario.
SELECT * FROM eventos_consulta
WHERE tenant_id = @tenant_id AND consulta_id = ANY (@consulta_ids::uuid[])
ORDER BY consulta_id, criado_em, id;

-- name: InserirEventoConsulta :one
-- Na transação da transição: abrir (aberta), responder (respondida, com acao e usuario_id), atualizar, fechar.
INSERT INTO eventos_consulta (tenant_id, consulta_id, tipo, quem, usuario_id, acao, texto)
VALUES (@tenant_id, @consulta_id, @tipo, @quem, sqlc.narg(usuario_id), sqlc.narg(acao), sqlc.narg(texto))
RETURNING id;

-- name: VerEventoConsulta :one
-- O job do turno da resposta (cenário 7) lê o evento e a consulta para montar a instrução.
SELECT e.id, e.consulta_id, e.tipo, e.quem, e.acao, e.texto, e.criado_em,
       c.conversa_id, c.titulo, c.falta, c.status
FROM eventos_consulta e
JOIN consultas c ON c.tenant_id = e.tenant_id AND c.id = e.consulta_id
WHERE e.tenant_id = @tenant_id AND e.id = @id;

-- name: ResponderConsulta :one
-- Cenários 5 e 6: só a que espera a equipe; status_novo é resolvida, aguardando_cliente ou assumida. Sem linha de
-- volta, outra resposta ganhou a corrida ou a consulta não espera a equipe (409).
UPDATE consultas
SET status = @status_novo::text,
    fechada_em = CASE WHEN @status_novo::text IN ('resolvida', 'assumida') THEN now() END
WHERE tenant_id = @tenant_id AND id = @id AND status = 'aguardando_equipe'
RETURNING *;

-- name: AtualizarConsulta :one
-- Cenário 8: o cliente respondeu o que faltava; volta a esperar a equipe e a espera recomeça, com novo ciclo de cobrança.
UPDATE consultas
SET status = 'aguardando_equipe', aguardando_desde = now(), cobrancas = 0
WHERE tenant_id = @tenant_id AND id = @id AND status = 'aguardando_cliente'
RETURNING *;

-- name: FecharConsulta :one
-- Cenário 11: o agente fecha a aberta; status_novo é cancelada ou resolvida (o CHECK de fechada_em barra os abertos).
UPDATE consultas
SET status = @status_novo::text, fechada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND status IN ('aguardando_equipe', 'aguardando_cliente')
RETURNING *;

-- name: FecharConsultasDaConversa :many
-- A conversa saiu do agente (assumir, passar, opt-out): a aberta fecha com o evento, na transação de quem chama.
WITH fechadas AS (
    UPDATE consultas c
    SET status = @status_novo::text, fechada_em = now()
    WHERE c.tenant_id = @tenant_id AND c.conversa_id = @conversa_id AND c.status IN ('aguardando_equipe', 'aguardando_cliente')
    RETURNING c.tenant_id, c.id
), eventos AS (
    INSERT INTO eventos_consulta (tenant_id, consulta_id, tipo, quem, usuario_id, texto)
    SELECT f.tenant_id, f.id, 'fechada', @quem::text, sqlc.narg(usuario_id)::uuid, @texto::text FROM fechadas f
)
SELECT id FROM fechadas;

-- name: CobrarConsultasParadas :many
-- Exceção ao filtro de tenant: job periódico de todos os escritórios (cenário 10); não devolve segredo.
-- A n-ésima cobrança vem n×24 h depois de aguardando_desde, no máximo 3; conta só cobrancas, nunca a data. A condição
-- é toda da linha: um job concorrente reavalia o WHERE na versão nova e não cobra duas vezes. O evento 'cobrada' entra
-- no mesmo comando.
WITH cobradas AS (
    UPDATE consultas
    SET cobrancas = cobrancas + 1
    WHERE status = 'aguardando_equipe' AND cobrancas < 3 AND aguardando_desde <= now() - interval '24 hours'
      AND aguardando_desde <= now() - (cobrancas + 1) * interval '24 hours'
    RETURNING tenant_id, id, conversa_id, titulo, cobrancas
), eventos AS (
    INSERT INTO eventos_consulta (tenant_id, consulta_id, tipo, quem)
    SELECT tenant_id, id, 'cobrada', 'sistema' FROM cobradas
)
SELECT tenant_id, id, conversa_id, titulo, cobrancas FROM cobradas;

-- name: AbrirTurnoDaConsulta :one
-- Como AbrirTurnoDoRetorno, com o evento da resposta de gatilho (cenário 7): a retentativa do job retoma o turno aberto.
-- Sem linha de volta (pgx.ErrNoRows): o turno dessa resposta já fechou.
INSERT INTO turnos_agente (tenant_id, conversa_id, evento_consulta_id, versao_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(conversa_id), sqlc.arg(evento_consulta_id), sqlc.narg(versao_id))
ON CONFLICT (tenant_id, evento_consulta_id) DO UPDATE SET iniciado_em = turnos_agente.iniciado_em
    WHERE turnos_agente.terminado_em IS NULL
RETURNING id;

-- name: AgentePorChave :one
-- Resolve a chave das rotas /v1/agentes/{papel}: papel do sistema pelo nome, agente criado pelo id (spec 029).
-- Sem linha de volta: a chave não existe no tenant.
SELECT id, papel, nome, arquivado_em FROM agentes
WHERE tenant_id = sqlc.arg(tenant_id)
  AND ((papel = sqlc.arg(papel) AND papel <> 'criado') OR (papel = 'criado' AND id = sqlc.narg(id)::uuid));

-- name: TravarCriados :exec
-- Primeiro comando da transação que cria ou duplica: serializa os criados do tenant, para o limite de 20 (cenário 8)
-- contar o que o outro acabou de gravar (Read Committed tira foto nova a cada comando). Solta no fim da transação.
SELECT pg_advisory_xact_lock(hashtextextended('agentes_criados:' || sqlc.arg(tenant_id)::uuid::text, 0));

-- name: CriarAgente :one
-- Cenários 1 e 8, depois de TravarCriados: nasce desligado, com a versão 1 publicada, num comando (os ids saem antes,
-- como em GarantirPapeis). Sem linha de volta: o tenant já tem max_criados não arquivados. Nome repetido entre os
-- não arquivados: 23505 em uq_agentes_nome.
WITH novo AS MATERIALIZED (
    SELECT uuidv7() AS agente_id, uuidv7() AS versao_id
    WHERE (SELECT count(*) FROM agentes c
           WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.papel = 'criado' AND c.arquivado_em IS NULL) < sqlc.arg(max_criados)::int
), criado AS (
    INSERT INTO agentes (id, tenant_id, papel, versao_publicada_id, nome, assunto, exemplos)
    SELECT n.agente_id, sqlc.arg(tenant_id), 'criado', n.versao_id, sqlc.arg(nome)::text, sqlc.arg(assunto)::text,
           sqlc.arg(exemplos)::text[]
    FROM novo n
    RETURNING id
), versao AS (
    INSERT INTO versoes_agente (id, tenant_id, agente_id, numero, status, instrucoes, palavras_passagem, publicada_em)
    SELECT n.versao_id, sqlc.arg(tenant_id), c.id, 1, 'publicada', sqlc.arg(instrucoes),
           COALESCE(sqlc.arg(palavras_passagem)::text[], '{}'), now()
    FROM criado c
    JOIN novo n ON n.agente_id = c.id
)
SELECT id FROM criado;

-- name: DuplicarAgente :one
-- Cenário 5, depois de TravarCriados: copia assunto, exemplos, onde atende e, da versão publicada, instruções e
-- palavras como versão 1 publicada; nasce desligado com o nome que o chamador montou. O material é do módulo
-- conhecimento (CopiarFontesDoAgente, na mesma transação). Sem linha de volta: a origem não é criado ativo do tenant
-- ou o tenant já tem max_criados; o chamador trava a origem antes (TravarCriado), então sobra o limite. Nome
-- repetido: 23505 em uq_agentes_nome.
WITH origem AS MATERIALIZED (
    SELECT a.tenant_id, a.id, a.assunto, a.exemplos, a.todos_os_numeros, a.atende_instagram, v.instrucoes,
           v.palavras_passagem, uuidv7() AS novo_id, uuidv7() AS versao_id
    FROM agentes a
    JOIN versoes_agente v ON v.tenant_id = a.tenant_id AND v.id = a.versao_publicada_id
    WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(id) AND a.papel = 'criado' AND a.arquivado_em IS NULL
      AND (SELECT count(*) FROM agentes c
           WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.papel = 'criado' AND c.arquivado_em IS NULL) < sqlc.arg(max_criados)::int
), novo AS (
    INSERT INTO agentes (id, tenant_id, papel, versao_publicada_id, nome, assunto, exemplos, todos_os_numeros,
                         atende_instagram)
    SELECT o.novo_id, o.tenant_id, 'criado', o.versao_id, sqlc.arg(nome)::text, o.assunto, o.exemplos, o.todos_os_numeros,
           o.atende_instagram
    FROM origem o
    RETURNING id
), versao AS (
    INSERT INTO versoes_agente (id, tenant_id, agente_id, numero, status, instrucoes, palavras_passagem, publicada_em)
    SELECT o.versao_id, o.tenant_id, o.novo_id, 1, 'publicada', o.instrucoes, o.palavras_passagem, now()
    FROM origem o
    JOIN novo ON novo.id = o.novo_id
), numeros AS (
    INSERT INTO agentes_numeros (tenant_id, agente_id, canal_whatsapp_id)
    SELECT n.tenant_id, o.novo_id, n.canal_whatsapp_id
    FROM agentes_numeros n
    JOIN origem o ON o.tenant_id = n.tenant_id AND o.id = n.agente_id
    JOIN novo ON novo.id = o.novo_id
)
SELECT id FROM novo;

-- name: EditarCadastro :one
-- Nome, do que trata e exemplos (cenário 1). Sem linha de volta: não é criado ativo do tenant. Nome repetido entre
-- os não arquivados: 23505 em uq_agentes_nome.
UPDATE agentes
SET nome = sqlc.arg(nome)::text, assunto = sqlc.arg(assunto)::text, exemplos = sqlc.arg(exemplos)::text[]
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND papel = 'criado' AND arquivado_em IS NULL
RETURNING id;

-- name: ArquivarAgente :one
-- Cenário 6: sai da escolha e desliga; nada é apagado. As conversas dele o módulo conversa solta
-- (SoltarConversasDoAgente, na mesma transação). Sem linha de volta: não é criado ativo do tenant.
UPDATE agentes
SET arquivado_em = now(), ligado = false
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND papel = 'criado' AND arquivado_em IS NULL
RETURNING id;

-- name: TravarCriado :one
-- Primeiro comando de quem muda um criado em vários comandos (números, duplicar): quem chega depois espera e lê o que
-- o primeiro gravou. Sem linha de volta: não é criado ativo do tenant (arquivado no meio também).
SELECT id FROM agentes
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND papel = 'criado' AND arquivado_em IS NULL
FOR UPDATE;

-- name: ContarNumerosAlheios :one
-- Cenário 7: quantos ids da lista não são canais_whatsapp do tenant (dono: whatsapp; só leitura, como o comConsulta
-- da caixa lê consultas).
SELECT count(*) FROM unnest(sqlc.arg(numeros)::uuid[]) AS u (numero)
WHERE NOT EXISTS (SELECT 1 FROM canais_whatsapp w WHERE w.tenant_id = sqlc.arg(tenant_id) AND w.id = u.numero);

-- name: DefinirOndeAtende :exec
-- Cenário 7, com a linha travada por TravarCriado.
UPDATE agentes SET todos_os_numeros = sqlc.arg(todos_os_numeros), atende_instagram = sqlc.arg(atende_instagram)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: ApagarNumerosDoAgente :exec
-- Cenário 7: a lista é trocada inteira, com a linha do agente travada por TravarCriado.
DELETE FROM agentes_numeros WHERE tenant_id = sqlc.arg(tenant_id) AND agente_id = sqlc.arg(agente_id);

-- name: LigarNumerosAoAgente :exec
-- Cenário 7, depois de ApagarNumerosDoAgente na mesma transação; os números já foram conferidos do tenant.
INSERT INTO agentes_numeros (tenant_id, agente_id, canal_whatsapp_id)
SELECT DISTINCT sqlc.arg(tenant_id)::uuid, sqlc.arg(agente_id)::uuid, u.numero
FROM unnest(sqlc.arg(numeros)::uuid[]) AS u (numero);

-- name: AgentesElegiveis :many
-- O roteador (cenários 9 e 10): criados ligados e não arquivados que atendem o canal da conversa. canal nulo = sem
-- filtro de número (o Testar). Instagram: todos_os_numeros ou atende_instagram; WhatsApp: todos ou o número ligado.
SELECT a.id, a.nome::text AS nome, a.assunto::text AS assunto, a.exemplos::text[] AS exemplos
FROM agentes a
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.papel = 'criado' AND a.ligado AND a.arquivado_em IS NULL
  AND (sqlc.narg(canal)::text IS NULL OR a.todos_os_numeros
       OR (sqlc.narg(canal)::text = 'instagram' AND a.atende_instagram)
       OR (sqlc.narg(canal)::text = 'whatsapp' AND EXISTS (
           SELECT 1 FROM agentes_numeros n
           WHERE n.tenant_id = a.tenant_id AND n.agente_id = a.id
             AND n.canal_whatsapp_id = sqlc.narg(canal_whatsapp_id)::uuid)))
ORDER BY lower(a.nome), a.id;

-- name: LerCriadoParaTurno :one
-- O que o turno do agente escolhido usa (cenário 13), como LerPapelParaTurno. Sem linha de volta: não é criado do tenant.
SELECT a.ligado, a.modo_assistido, (a.arquivado_em IS NOT NULL)::bool AS arquivado, a.nome::text AS nome, v.id AS versao_id,
       v.numero AS versao, v.instrucoes, v.palavras_passagem
FROM agentes a
JOIN versoes_agente v ON v.tenant_id = a.tenant_id AND v.id = a.versao_publicada_id
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(id) AND a.papel = 'criado';

-- name: GravarEscolhaDeAgente :execrows
-- Cenário 14, sem o texto do cliente: uma por turno; o job que repete não duplica (0 linhas = já gravada).
-- resultado: escolheu (agente obrigatório), abaixo (o candidato, opcional), nenhum ou falhou (sem agente);
-- confiança nula só em falhou.
INSERT INTO escolhas_de_agente (tenant_id, conversa_id, turno_id, agente_id, confianca, resultado)
VALUES (sqlc.arg(tenant_id), sqlc.arg(conversa_id), sqlc.arg(turno_id), sqlc.narg(agente_id), sqlc.narg(confianca),
        sqlc.arg(resultado))
ON CONFLICT (tenant_id, turno_id) DO NOTHING;

-- name: DefinirModoAssistido :one
-- Spec 053, cenário 8: liga ou desliga para todo o atendimento do agente; sem linha, não é agente do tenant (404).
UPDATE agentes SET modo_assistido = @modo_assistido
WHERE tenant_id = @tenant_id AND id = @id
RETURNING modo_assistido;

-- name: DescartarPendenteDaConversa :execrows
-- Spec 053, cenário 6: a mensagem nova do cliente descarta o pendente antigo antes do turno novo criar o dele.
UPDATE respostas_pendentes SET estado = 'descartada', decidido_em = now()
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND estado = 'pendente';

-- name: CriarRascunhoPendente :one
-- Spec 053, cenários 1 e 6: sem linha de volta, a conversa já tem um pendente ou o turno já gravou o dele.
INSERT INTO respostas_pendentes (tenant_id, conversa_id, turno_id, texto_original)
VALUES (@tenant_id, @conversa_id, @turno_id, @texto_original)
ON CONFLICT DO NOTHING
RETURNING *;

-- name: VerRascunhoPendente :one
SELECT * FROM respostas_pendentes
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id AND estado = 'pendente';

-- name: EditarRascunho :one
-- Spec 053, cenário 3: só o pendente; sem linha, já decidido (409) ou não existe (404).
UPDATE respostas_pendentes SET texto_editado = @texto_editado
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'pendente'
RETURNING *;

-- name: MarcarRascunhoEnviado :one
-- Spec 053, cenário 2: o update condicional decide o duplo clique; sem linha, outro já decidiu.
UPDATE respostas_pendentes
SET estado = CASE WHEN texto_editado IS NULL THEN 'enviada' ELSE 'editada_e_enviada' END,
    decidido_por_id = @decidido_por_id, decidido_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'pendente'
RETURNING *;

-- name: DescartarRascunho :one
-- Spec 053, cenário 4: nada é enviado; sem linha, outro já decidiu.
UPDATE respostas_pendentes SET estado = 'descartada', decidido_por_id = @decidido_por_id, decidido_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'pendente'
RETURNING *;

-- name: RascunhosPendentesVencidos :many
-- Exceção ao filtro de tenant: job periódico de todos os escritórios (spec 053, cenário 5); não devolve segredo.
SELECT id, tenant_id, conversa_id, criado_em FROM respostas_pendentes
WHERE estado = 'pendente' AND criado_em < @antes
ORDER BY criado_em;

-- name: MarcarTurnoRespondido :execrows
-- Spec 053, cenário 2: o turno represado vira respondido no envio; 0 linhas = não estava aguardando ou não é do tenant.
UPDATE turnos_agente SET resultado = 'respondeu'
WHERE tenant_id = @tenant_id AND id = @id AND resultado = 'aguardando_aprovacao';

-- name: LerIdentidadePublicada :one
-- Spec 062: o texto que entra no prompt de todo agente; pelo único parcial. Sem linha: o tenant não tem identidade.
SELECT versao, texto FROM identidades_escritorio
WHERE tenant_id = sqlc.arg(tenant_id) AND publicada;

-- name: ListarIdentidades :many
-- Spec 062: as 50 versões mais novas, com o nome de quem publicou.
SELECT i.versao, i.texto, i.publicada, i.criado_em, u.nome AS criado_por
FROM identidades_escritorio i
JOIN usuarios u ON u.tenant_id = i.tenant_id AND u.id = i.criado_por
WHERE i.tenant_id = sqlc.arg(tenant_id)
ORDER BY i.versao DESC
LIMIT 50;

-- name: BuscarIdentidade :one
-- Spec 062: o texto de uma versão (restaurar publica uma cópia dele).
SELECT versao, texto FROM identidades_escritorio
WHERE tenant_id = sqlc.arg(tenant_id) AND versao = sqlc.arg(versao);

-- name: DespublicarIdentidade :exec
-- Publicar, passo 1 de 2, na mesma transação que InserirIdentidadePublicada (o único parcial é checado por linha).
UPDATE identidades_escritorio SET publicada = false
WHERE tenant_id = sqlc.arg(tenant_id) AND publicada;

-- name: InserirIdentidadePublicada :one
-- Publicar, passo 2 de 2. Duas publicações simultâneas no tenant: a segunda falha no UNIQUE (tenant_id, versao).
INSERT INTO identidades_escritorio (tenant_id, versao, texto, publicada, criado_por)
SELECT sqlc.arg(tenant_id), coalesce(max(versao), 0) + 1, sqlc.arg(texto), true, sqlc.arg(criado_por)
FROM identidades_escritorio WHERE tenant_id = sqlc.arg(tenant_id)
RETURNING versao, criado_em;

-- name: AdvogadoDoContato :one
-- O advogado responsável pela pasta do contato; a ferramenta ler_horarios_livres usa o horário de trabalho dele.
SELECT cl.advogado_id FROM clientes_contatos cc
JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id
WHERE cc.tenant_id = sqlc.arg(tenant_id) AND cc.contato_id = sqlc.arg(contato_id) AND cl.arquivado_em IS NULL;

-- Spec 078: memória, ações e config do Caco.

-- name: InserirCacoAcao :one
-- Idempotente pela chave: repetida não insere e não retorna linha (pgx.ErrNoRows).
INSERT INTO caco_acoes (tenant_id, rodada_id, tipo, alvo, chave, resumo)
VALUES (sqlc.arg(tenant_id), sqlc.arg(rodada_id), sqlc.arg(tipo), sqlc.arg(alvo), sqlc.arg(chave), sqlc.arg(resumo))
ON CONFLICT (tenant_id, chave) DO NOTHING
RETURNING *;

-- name: ListarCacoAcoes :many
-- Espaço privado (055-A1): a ação sobre tarefa que a pessoa não vê não volta; a de tarefa que não existe mais, só com
-- ve_privado (gestor e admin). Nas ações que não são de tarefa e na criar_tarefa que não criou (proposta ou falha), o alvo
-- pode ser o id de uma. Até o PR 750 a rodada lia tarefa privada e podia citá-la no resumo: a criar_tarefa sem criado_id
-- de antes de 29/12/2026 segue só com ve_privado, menos a lida de documento (alvo doc:). Mesma regra na CacoAcaoVisivel.
SELECT a.* FROM caco_acoes a
WHERE a.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.arg(ve_privado)::boolean OR CASE WHEN a.tipo IN ('atribuir_responsavel', 'vincular_tarefa_a_pasta') OR a.tipo = 'criar_tarefa' AND (a.criado_id IS NOT NULL
        OR a.criada_em < timestamptz '2026-12-29 00:00-03' AND a.alvo NOT LIKE 'doc:%')
    THEN EXISTS (SELECT 1 FROM tarefas t
        LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
        LEFT JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
        WHERE t.tenant_id = a.tenant_id AND t.id = a.criado_id
          AND (e.privado IS NOT TRUE OR EXISTS (SELECT 1 FROM espacos_membros m
              WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = sqlc.arg(usuario_id))))
    ELSE NOT EXISTS (SELECT 1 FROM tarefas t
        JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
        JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
        WHERE t.tenant_id = a.tenant_id AND e.privado
          AND t.id = CASE WHEN a.alvo ~* '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$' THEN a.alvo::uuid END
          AND NOT EXISTS (SELECT 1 FROM espacos_membros m
              WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = sqlc.arg(usuario_id))) END)
ORDER BY a.criada_em DESC LIMIT sqlc.arg(limite);

-- name: DesfazerCacoAcao :one
UPDATE caco_acoes SET desfeita_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND desfeita_em IS NULL
RETURNING *;

-- name: CacoAcaoVisivel :one
-- A regra da ListarCacoAcoes para uma ação; inexistente, de outro tenant ou de tarefa que a pessoa não vê é falso.
SELECT EXISTS (SELECT 1 FROM caco_acoes a WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(id)
  AND (sqlc.arg(ve_privado)::boolean OR CASE WHEN a.tipo IN ('atribuir_responsavel', 'vincular_tarefa_a_pasta') OR a.tipo = 'criar_tarefa' AND (a.criado_id IS NOT NULL
        OR a.criada_em < timestamptz '2026-12-29 00:00-03' AND a.alvo NOT LIKE 'doc:%')
    THEN EXISTS (SELECT 1 FROM tarefas t
        LEFT JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
        LEFT JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
        WHERE t.tenant_id = a.tenant_id AND t.id = a.criado_id
          AND (e.privado IS NOT TRUE OR EXISTS (SELECT 1 FROM espacos_membros m
              WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = sqlc.arg(usuario_id))))
    ELSE NOT EXISTS (SELECT 1 FROM tarefas t
        JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
        JOIN espacos e ON e.tenant_id = l.tenant_id AND e.id = l.espaco_id
        WHERE t.tenant_id = a.tenant_id AND e.privado
          AND t.id = CASE WHEN a.alvo ~* '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$' THEN a.alvo::uuid END
          AND NOT EXISTS (SELECT 1 FROM espacos_membros m
              WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id AND m.usuario_id = sqlc.arg(usuario_id))) END))::boolean;

-- name: LerCacoConfig :one
-- Sem linha, os padrões da tabela (ligado, 7h às 20h).
SELECT coalesce(c.ligado, true)::boolean AS ligado, coalesce(c.hora_inicio, 7)::smallint AS hora_inicio,
       coalesce(c.hora_fim, 20)::smallint AS hora_fim, c.ultima_rodada_em,
       (c.suspenso_em IS NOT NULL)::boolean AS suspenso, c.suspenso_em, coalesce(c.teto_nivel, 2)::smallint AS teto_nivel
FROM (SELECT sqlc.arg(tenant_id)::uuid AS tenant_id) t
LEFT JOIN caco_config c ON c.tenant_id = t.tenant_id;

-- name: SalvarCacoConfig :exec
INSERT INTO caco_config (tenant_id, ligado, hora_inicio, hora_fim)
VALUES (sqlc.arg(tenant_id), sqlc.arg(ligado), sqlc.arg(hora_inicio), sqlc.arg(hora_fim))
ON CONFLICT (tenant_id) DO UPDATE
SET ligado = EXCLUDED.ligado, hora_inicio = EXCLUDED.hora_inicio, hora_fim = EXCLUDED.hora_fim;

-- name: MarcarCacoRodada :exec
INSERT INTO caco_config (tenant_id, ultima_rodada_em) VALUES (sqlc.arg(tenant_id), now())
ON CONFLICT (tenant_id) DO UPDATE SET ultima_rodada_em = EXCLUDED.ultima_rodada_em;

-- name: ListarTenantsCacoLigado :many
-- Tenants com a rodada ligada (sem linha de config = ligado). Fora do tenant de propósito: o job agenda por tenant.
SELECT t.id AS tenant_id, coalesce(c.hora_inicio, 7)::smallint AS hora_inicio,
       coalesce(c.hora_fim, 20)::smallint AS hora_fim, c.ultima_rodada_em
FROM tenants t LEFT JOIN caco_config c ON c.tenant_id = t.id
WHERE coalesce(c.ligado, true) AND c.suspenso_em IS NULL;

-- name: SuspenderCaco :exec
-- Spec 092: suspender de novo mantém a hora e o autor da primeira suspensão.
INSERT INTO caco_config (tenant_id, suspenso_em, suspenso_por) VALUES (sqlc.arg(tenant_id), now(), sqlc.arg(usuario_id))
ON CONFLICT (tenant_id) DO UPDATE SET suspenso_em = coalesce(caco_config.suspenso_em, now()),
    suspenso_por = coalesce(caco_config.suspenso_por, EXCLUDED.suspenso_por);

-- name: RetomarCaco :exec
INSERT INTO caco_config (tenant_id, retomado_por, motivo_retomada) VALUES (sqlc.arg(tenant_id), sqlc.arg(usuario_id), sqlc.arg(motivo))
ON CONFLICT (tenant_id) DO UPDATE SET suspenso_em = NULL, retomado_por = EXCLUDED.retomado_por,
    motivo_retomada = EXCLUDED.motivo_retomada;

-- name: GravarCacoCriado :exec
-- Spec 078: guarda o que a ação criou (tarefa ou pendência) para o Desfazer.
UPDATE caco_acoes SET criado_id = sqlc.narg(criado_id), cliente_id = sqlc.narg(cliente_id)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: CacoResponsavel :one
-- Spec 078: quem recebe os avisos da rodada (o admin ativo mais antigo).
SELECT id FROM usuarios WHERE tenant_id = sqlc.arg(tenant_id) AND papel = 'admin' AND ativo ORDER BY criado_em LIMIT 1;

-- name: InserirCacoAcaoFeita :one
-- Spec 084: ação do Caco pedida no chat, já feita; guarda o criado, o cliente (100) e o responsável anterior para o Desfazer.
INSERT INTO caco_acoes (tenant_id, rodada_id, tipo, alvo, chave, resumo, criado_id, cliente_id, responsavel_anterior)
VALUES (sqlc.arg(tenant_id), uuidv7(), sqlc.arg(tipo), sqlc.arg(alvo), 'chat:' || uuidv7()::text, sqlc.arg(resumo),
        sqlc.narg(criado_id), sqlc.narg(cliente_id), sqlc.narg(responsavel_anterior))
RETURNING id;

-- name: ItensDoAvisoDoCaco :many
-- Aviso diário do Caco: prazos em aberto até @limite (vencidos inclusos), processos ativos sem movimentação há mais
-- de 30 dias e pendências da Controladoria abertas há mais de 7 dias, cada um com o responsável (advogado da pasta
-- ou, sem ele, o admin ativo mais antigo). @completo = false traz só os prazos (a passada de urgentes).
WITH adm AS (
    SELECT us.id FROM usuarios us WHERE us.tenant_id = sqlc.arg(tenant_id) AND us.papel = 'admin' AND us.ativo ORDER BY us.criado_em LIMIT 1
), itens AS (
    SELECT p.id AS ref_id, p.contato_id, p.numero_cnj AS rotulo,
           CASE WHEN pz.data_limite < sqlc.arg(hoje)::date THEN 'vencido' ELSE 'vencendo' END AS tipo, pz.data_limite AS data
    FROM prazos pz
    JOIN movimentacoes m ON m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
    JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
    WHERE pz.tenant_id = sqlc.arg(tenant_id) AND pz.cumprido_em IS NULL AND pz.data_limite <= sqlc.arg(limite)::date
    UNION ALL
    SELECT p.id, p.contato_id, p.numero_cnj, 'parado', u.ultima
    FROM processos p
    LEFT JOIN LATERAL (SELECT max(m.data_movimento)::date AS ultima FROM movimentacoes m
                       WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id) u ON true
    WHERE sqlc.arg(completo)::bool AND p.tenant_id = sqlc.arg(tenant_id) AND p.situacao = 'ativo'
      AND COALESCE(u.ultima, (p.criado_em AT TIME ZONE 'America/Sao_Paulo')::date) < sqlc.arg(hoje)::date - 30
), donos AS (
    SELECT i.ref_id, i.rotulo, i.tipo, i.data, (SELECT c.advogado_id FROM clientes_contatos cc
        JOIN clientes c ON c.tenant_id = cc.tenant_id AND c.id = cc.cliente_id
        WHERE cc.tenant_id = sqlc.arg(tenant_id) AND cc.contato_id = i.contato_id AND c.advogado_id IS NOT NULL
        ORDER BY c.criado_em LIMIT 1) AS advogado_id
    FROM itens i
    UNION ALL
    SELECT pc.cliente_id, pc.tipo, 'pendencia', (pc.criado_em AT TIME ZONE 'America/Sao_Paulo')::date, c.advogado_id
    FROM pendencias_cliente pc JOIN clientes c ON c.tenant_id = pc.tenant_id AND c.id = pc.cliente_id
    WHERE sqlc.arg(completo)::bool AND pc.tenant_id = sqlc.arg(tenant_id) AND pc.resolvida_em IS NULL
      AND pc.criado_em < now() - interval '7 days'
)
SELECT COALESCE(d.advogado_id, (SELECT id FROM adm))::uuid AS usuario_id, d.ref_id::uuid AS ref_id,
       d.rotulo::text AS rotulo, d.tipo::text AS tipo, d.data::date AS data
FROM donos d
WHERE COALESCE(d.advogado_id, (SELECT id FROM adm)) IS NOT NULL
ORDER BY 1, d.data, d.ref_id
LIMIT 2000;

-- name: LerConsultaEstruturada :one
-- Spec 094: a chave da consulta estruturada; sem linha de config, desligada.
SELECT coalesce((SELECT c.consulta_estruturada FROM caco_config c WHERE c.tenant_id = sqlc.arg(tenant_id)), false)::boolean;

-- name: TrocarConsultaEstruturada :one
-- Spec 094: liga ou desliga a chave (upsert, repetir é idempotente) e devolve o valor gravado.
INSERT INTO caco_config (tenant_id, consulta_estruturada) VALUES (sqlc.arg(tenant_id), sqlc.arg(ligada))
ON CONFLICT (tenant_id) DO UPDATE SET consulta_estruturada = EXCLUDED.consulta_estruturada
RETURNING consulta_estruturada;

-- name: ConsultasAguardandoEquipe :many
-- Spec 110: as consultas que esperam resposta da equipe, a espera maior primeiro. Lê conversas e contatos (dono: conversa
-- e contato) só para o nome e quem assumiu, como a caixa.
SELECT q.conversa_id, q.aguardando_desde, ct.nome AS contato, c.assumida_por
FROM consultas q
JOIN conversas c ON c.tenant_id = q.tenant_id AND c.id = q.conversa_id
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
WHERE q.tenant_id = @tenant_id AND q.status = 'aguardando_equipe'
ORDER BY q.aguardando_desde, q.id;

-- name: RetornosVivosAte :many
-- Spec 110: os retornos prometidos ainda não disparados nem cancelados, com hora antes de ate (vencidos incluídos).
SELECT r.conversa_id, r.para_quando, ct.nome AS contato, COALESCE(c.assumida_por, r.agendado_por_usuario)::uuid AS responsavel_id
FROM retornos r
JOIN conversas c ON c.tenant_id = r.tenant_id AND c.id = r.conversa_id
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
WHERE r.tenant_id = @tenant_id AND r.disparado_em IS NULL AND r.cancelado_em IS NULL AND r.para_quando < @ate
ORDER BY r.para_quando, r.id;
