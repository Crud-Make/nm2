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
