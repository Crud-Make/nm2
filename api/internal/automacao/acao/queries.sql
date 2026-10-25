-- name: ReservarEnvioContato :one
-- Item 11: passa só se o último envio de automação ao contato foi há mais de 24 h. Sem linha (pgx.ErrNoRows): pular.
INSERT INTO ultimo_envio_automacao AS u (tenant_id, contato_id, enviado_em)
VALUES (sqlc.arg(tenant_id), sqlc.arg(contato_id), now())
ON CONFLICT (tenant_id, contato_id) DO UPDATE SET enviado_em = excluded.enviado_em
WHERE u.enviado_em <= now() - interval '24 hours'
RETURNING enviado_em;

-- name: DesfazerReservaEnvio :execrows
-- A mensagem não saiu: devolve a vez ao contato, só se a reserva ainda é a desta execução.
DELETE FROM ultimo_envio_automacao
WHERE tenant_id = sqlc.arg(tenant_id) AND contato_id = sqlc.arg(contato_id) AND enviado_em = sqlc.arg(enviado_em);
