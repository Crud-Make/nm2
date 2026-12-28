-- name: GarantirInstancia :one
-- Reconectar reusa a instância e o segredo já gravados.
INSERT INTO evolution_instancias (tenant_id, nome_instancia, segredo_webhook)
VALUES ($1, $2, $3)
ON CONFLICT (tenant_id) DO UPDATE SET estado = 'pareando'
RETURNING nome_instancia, segredo_webhook;

-- name: Instancia :one
SELECT nome_instancia, numero, estado FROM evolution_instancias WHERE tenant_id = $1;

-- name: InstanciaDoSegredo :one
SELECT tenant_id, nome_instancia FROM evolution_instancias WHERE segredo_webhook = $1;

-- name: GravarEstado :exec
UPDATE evolution_instancias SET estado = sqlc.arg(estado), numero = coalesce(nullif(sqlc.arg(numero)::text, ''), numero)
WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ApagarInstancia :exec
DELETE FROM evolution_instancias WHERE tenant_id = $1;

-- name: RegistrarUsoCelular :exec
-- Uma linha por telefone, sem o 9º dígito; a hora só anda para a frente: aviso atrasado não apaga um uso mais novo.
INSERT INTO evolution_uso_celular (tenant_id, telefone, usado_em)
VALUES (sqlc.arg(tenant_id), regexp_replace(sqlc.arg(telefone)::text, '^(55\d\d)9(\d{8})$', '\1\2'), sqlc.arg(usado_em))
ON CONFLICT (tenant_id, telefone) DO UPDATE SET usado_em = GREATEST(evolution_uso_celular.usado_em, EXCLUDED.usado_em);
