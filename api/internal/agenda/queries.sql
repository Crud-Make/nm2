-- name: ConectarAgenda :exec
-- Conectar de novo troca o token e volta ao calendário principal até o admin escolher outro (spec 006, cenário 2).
INSERT INTO agendas_google (tenant_id, token_cifrado, status, conectada_por)
VALUES (sqlc.arg(tenant_id), sqlc.arg(token_cifrado), 'conectada', sqlc.arg(conectada_por))
ON CONFLICT (tenant_id) DO UPDATE
SET token_cifrado = excluded.token_cifrado, status = 'conectada', conectada_por = excluded.conectada_por,
    conectada_em = now(), calendario_id = 'primary', calendario_nome = 'Principal';

-- name: BuscarAgenda :one
SELECT tenant_id, calendario_id, calendario_nome, token_cifrado, status, conectada_por, conectada_em
FROM agendas_google WHERE tenant_id = sqlc.arg(tenant_id);

-- name: DesconectarAgenda :execrows
UPDATE agendas_google SET status = 'desconectada'
WHERE tenant_id = sqlc.arg(tenant_id) AND status = 'conectada';

-- name: EscolherCalendario :execrows
UPDATE agendas_google SET calendario_id = sqlc.arg(calendario_id), calendario_nome = sqlc.arg(calendario_nome)
WHERE tenant_id = sqlc.arg(tenant_id) AND status = 'conectada';

-- name: InserirReuniao :one
-- Mesma chave não insere de novo: sem linha (pgx.ErrNoRows), o caso de uso busca pela chave.
-- Outra reunião já marcada na conversa viola uq_reunioes_tenant_id_conversa_id_marcada (23505): vira 409.
INSERT INTO reunioes (tenant_id, conversa_id, evento_google_id, link, inicio, fim, marcada_por, chave_idempotencia)
VALUES (sqlc.arg(tenant_id), sqlc.arg(conversa_id), sqlc.arg(evento_google_id), sqlc.arg(link), sqlc.arg(inicio),
        sqlc.arg(fim), sqlc.arg(marcada_por), sqlc.arg(chave_idempotencia))
ON CONFLICT (tenant_id, chave_idempotencia) DO NOTHING
RETURNING *;

-- name: BuscarReuniaoPorChave :one
SELECT * FROM reunioes
WHERE tenant_id = sqlc.arg(tenant_id) AND chave_idempotencia = sqlc.arg(chave_idempotencia);

-- name: BuscarReuniao :one
SELECT * FROM reunioes WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: ListarReunioesDaConversa :many
SELECT * FROM reunioes
WHERE tenant_id = sqlc.arg(tenant_id) AND conversa_id = sqlc.arg(conversa_id)
ORDER BY inicio DESC
LIMIT 20;

-- name: DesmarcarReuniao :one
-- Só desmarca o que está marcado: repetir não muda nada e volta sem linha (pgx.ErrNoRows).
UPDATE reunioes SET status = 'desmarcada', desmarcada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND status = 'marcada'
RETURNING *;

-- name: BuscarReuniaoFutura :one
-- "Futura" pelo relógio do módulo (m.agora), o mesmo da regra de marcar; o now() do banco divergia nos testes.
SELECT * FROM reunioes
WHERE tenant_id = sqlc.arg(tenant_id) AND conversa_id = sqlc.arg(conversa_id) AND status = 'marcada' AND fim > sqlc.arg(agora)::timestamptz;

-- name: AtualizarHorarioReuniao :execrows
-- Cenário 14: o escritório mudou a hora no Google; só reunião ainda marcada.
UPDATE reunioes SET inicio = sqlc.arg(inicio), fim = sqlc.arg(fim)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND status = 'marcada';

-- name: AvisarConversa :exec
-- Mesmo aviso do módulo conversa: a tela da conversa relê o card da reunião.
SELECT pg_notify('conversas', json_build_object(
           'tenantId', sqlc.arg(tenant_id)::uuid, 'conversaId', sqlc.arg(conversa_id)::uuid, 'tipo', sqlc.arg(tipo)::text)::text);

-- name: ConversaExiste :one
SELECT EXISTS (SELECT 1 FROM conversas WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id));

-- name: TravarConversa :exec
-- Serializa duas marcações da mesma conversa até o fim da transação (a regra "uma reunião futura" é do caso de uso).
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(conversa_id)::text, 0));

-- name: TemReuniaoAte :one
-- Guarda da automação (spec 018, item 9): reunião marcada que começa até o limite e ainda não acabou.
SELECT EXISTS (
    SELECT 1 FROM reunioes
    WHERE tenant_id = sqlc.arg(tenant_id) AND conversa_id = sqlc.arg(conversa_id) AND status = 'marcada'
      AND fim > now() AND inicio <= sqlc.arg(ate)::timestamptz
);

-- name: BuscarConfigAgendamento :one
-- Sem linha (pgx.ErrNoRows): o caso de uso usa os padrões da spec 047.
SELECT * FROM config_agendamento WHERE tenant_id = sqlc.arg(tenant_id);

-- name: SalvarConfigAgendamento :one
INSERT INTO config_agendamento (tenant_id, endereco, nome_escritorio, dias_semana, abre, fecha, pausa_inicio, pausa_fim,
                                preferido, duracao_min, antecedencia_min, horizonte_dias, template_confirmacao, atualizado_por)
VALUES (sqlc.arg(tenant_id), sqlc.arg(endereco), sqlc.arg(nome_escritorio), sqlc.arg(dias_semana), sqlc.arg(abre),
        sqlc.arg(fecha), sqlc.narg(pausa_inicio), sqlc.narg(pausa_fim), sqlc.arg(preferido), sqlc.arg(duracao_min),
        sqlc.arg(antecedencia_min), sqlc.arg(horizonte_dias), sqlc.narg(template_confirmacao), sqlc.arg(atualizado_por))
ON CONFLICT (tenant_id) DO UPDATE
SET endereco = excluded.endereco, nome_escritorio = excluded.nome_escritorio, dias_semana = excluded.dias_semana,
    abre = excluded.abre, fecha = excluded.fecha, pausa_inicio = excluded.pausa_inicio, pausa_fim = excluded.pausa_fim,
    preferido = excluded.preferido, duracao_min = excluded.duracao_min, antecedencia_min = excluded.antecedencia_min,
    horizonte_dias = excluded.horizonte_dias, template_confirmacao = excluded.template_confirmacao,
    atualizado_por = excluded.atualizado_por, atualizado_em = now()
RETURNING *;

-- name: CriarLinkAgendamento :one
-- Conversa de outro escritório ou de outro contato não grava (sem linha: pgx.ErrNoRows vira 404).
INSERT INTO links_agendamento (tenant_id, token_hash, contato_id, conversa_id, criado_por)
SELECT sqlc.arg(tenant_id), sqlc.arg(token_hash), sqlc.arg(contato_id), sqlc.narg(conversa_id), sqlc.arg(criado_por)
WHERE sqlc.narg(conversa_id)::uuid IS NULL OR EXISTS (
    SELECT 1 FROM conversas
    WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.narg(conversa_id)::uuid AND contato_id = sqlc.arg(contato_id))
RETURNING *;

-- name: BuscarLinkPorToken :one
-- Exceção ao filtro de tenant (rota pública, spec 047): o tenant sai do link achado pelo sha256 do token.
-- Devolve o link com o primeiro nome do contato; nenhum segredo.
SELECT l.tenant_id, l.id, l.contato_id, l.conversa_id, l.expira_em, l.usado_em, l.atendimento_id,
       split_part(btrim(coalesce(c.nome, '')), ' ', 1)::text AS primeiro_nome
FROM links_agendamento l
JOIN contatos c ON c.tenant_id = l.tenant_id AND c.id = l.contato_id
WHERE l.token_hash = sqlc.arg(token_hash);

-- name: TravarAgendaTenant :exec
-- Serializa as reservas do escritório até o fim da transação (spec 047, "Lock da reserva").
SELECT pg_advisory_xact_lock(hashtextextended('agenda:' || sqlc.arg(tenant_id)::uuid::text, 0));

-- name: ListarOcupados :many
-- Tudo que ocupa a agenda do escritório em [de, ate): atendimentos e reuniões marcados, tarefas abertas com prazo
-- (duração do atendimento) e audiências agendadas (2 h, agenda_publica.sql:4-7 do NM ONE).
SELECT a.inicio, a.fim FROM atendimentos_marcados a
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.status = 'marcado' AND a.inicio < sqlc.arg(ate) AND a.fim > sqlc.arg(de)
UNION ALL
SELECT r.inicio, r.fim FROM reunioes r
WHERE r.tenant_id = sqlc.arg(tenant_id) AND r.status = 'marcada' AND r.inicio < sqlc.arg(ate) AND r.fim > sqlc.arg(de)
UNION ALL
SELECT t.prazo, t.prazo + make_interval(mins => sqlc.arg(duracao_min)::int) FROM tarefas t
WHERE t.tenant_id = sqlc.arg(tenant_id) AND t.status <> 'concluida' AND t.prazo < sqlc.arg(ate)
  AND t.prazo + make_interval(mins => sqlc.arg(duracao_min)::int) > sqlc.arg(de)
UNION ALL
SELECT au.data_hora, au.data_hora + interval '2 hours' FROM audiencias au
WHERE au.tenant_id = sqlc.arg(tenant_id) AND au.status = 'agendada' AND au.data_hora < sqlc.arg(ate)
  AND au.data_hora + interval '2 hours' > sqlc.arg(de)
ORDER BY inicio;

-- name: InserirAtendimentoMarcado :one
-- Sobreposição que escapar do lock viola ex_atendimentos_marcados_sobreposicao (23P01): vira horario_ocupado.
INSERT INTO atendimentos_marcados (tenant_id, contato_id, responsavel_id, inicio, fim, modalidade, tarefa_id, link_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(contato_id), sqlc.narg(responsavel_id), sqlc.arg(inicio), sqlc.arg(fim),
        sqlc.arg(modalidade), sqlc.narg(tarefa_id), sqlc.arg(link_id))
RETURNING *;

-- name: MarcarLinkUsado :execrows
-- Só link ainda válido: 0 linhas = já usado ou expirado (o caso de uso desfaz a transação).
UPDATE links_agendamento SET usado_em = now(), atendimento_id = sqlc.arg(atendimento_id)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND usado_em IS NULL AND expira_em > now();

-- name: BuscarAtendimentoMarcado :one
SELECT inicio, fim, modalidade FROM atendimentos_marcados
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: ResponsavelPadrao :one
-- contatos não tem responsável: o atendimento cai no admin ativo mais antigo (spec 047, regra 6).
SELECT id FROM usuarios
WHERE tenant_id = sqlc.arg(tenant_id) AND papel = 'admin' AND ativo
ORDER BY criado_em, id
LIMIT 1;

-- name: ListarReunioesDoPeriodo :many
-- Reuniões marcadas do escritório num período, com o nome do cliente (spec 063, agente da equipe); cliente vazio: todas.
SELECT r.id, r.conversa_id, r.inicio, r.fim, r.link, ct.nome AS cliente, c.assumida_por
FROM reunioes r
JOIN conversas c ON c.tenant_id = r.tenant_id AND c.id = r.conversa_id
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
WHERE r.tenant_id = sqlc.arg(tenant_id) AND r.status = 'marcada'
  AND r.inicio >= sqlc.arg(de) AND r.inicio < sqlc.arg(ate)
  AND strpos(nome_normalizado(ct.nome), nome_normalizado(sqlc.arg(cliente)::text)) > 0
ORDER BY r.inicio
LIMIT 50;

-- name: BuscarConversasPorCliente :many
-- A conversa mais recente de cada contato cujo nome contém o texto dito (spec 063): mais de um, quem pediu escolhe.
SELECT DISTINCT ON (ct.id) ct.id AS contato_id, ct.nome, c.id AS conversa_id
FROM contatos ct
JOIN conversas c ON c.tenant_id = ct.tenant_id AND c.contato_id = ct.id
WHERE ct.tenant_id = sqlc.arg(tenant_id) AND strpos(nome_normalizado(ct.nome), nome_normalizado(sqlc.arg(nome)::text)) > 0
ORDER BY ct.id, c.ultima_mensagem_em DESC
LIMIT 5;

-- name: ListarDisponibilidadeUsuario :many
SELECT dia_semana, de, ate FROM disponibilidades_usuario
WHERE tenant_id = sqlc.arg(tenant_id) AND usuario_id = sqlc.arg(usuario_id)
ORDER BY dia_semana, de;

-- name: ApagarDisponibilidadeUsuario :exec
DELETE FROM disponibilidades_usuario WHERE tenant_id = sqlc.arg(tenant_id) AND usuario_id = sqlc.arg(usuario_id);

-- name: InserirDisponibilidadeUsuario :exec
INSERT INTO disponibilidades_usuario (tenant_id, usuario_id, dia_semana, de, ate)
VALUES (sqlc.arg(tenant_id), sqlc.arg(usuario_id), sqlc.arg(dia_semana), sqlc.arg(de), sqlc.arg(ate));

-- name: UsuarioDoTenant :one
SELECT EXISTS (SELECT 1 FROM usuarios WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id));
