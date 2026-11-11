-- Dono: módulo agente (spec 028). Valida a FK e o CHECK que a 0062 criou NOT VALID e cria o índice único do turno do
-- retorno (o ON CONFLICT de AbrirTurnoDoRetorno). Cada comando na própria transação: VALIDATE varre a tabela só com
-- SHARE UPDATE EXCLUSIVE e o índice CONCURRENTLY não trava a escrita; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE turnos_agente VALIDATE CONSTRAINT turnos_agente_retorno_fk;
ALTER TABLE turnos_agente VALIDATE CONSTRAINT turnos_agente_gatilho_ou_retorno;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_turnos_agente_tenant_id_retorno_id ON turnos_agente (tenant_id, retorno_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS uq_turnos_agente_tenant_id_retorno_id;
