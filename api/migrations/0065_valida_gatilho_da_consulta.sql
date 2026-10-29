-- Dono: módulo agente (spec 021). Valida a FK e o CHECK que a 0064 criou NOT VALID e cria o índice único do turno da
-- resposta da consulta (o ON CONFLICT de AbrirTurnoDaConsulta). Cada comando na própria transação: VALIDATE varre a
-- tabela só com SHARE UPDATE EXCLUSIVE e o índice CONCURRENTLY não trava a escrita; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE turnos_agente VALIDATE CONSTRAINT turnos_agente_evento_consulta_fk;
ALTER TABLE turnos_agente VALIDATE CONSTRAINT turnos_agente_um_gatilho;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_turnos_agente_tenant_id_evento_consulta_id
    ON turnos_agente (tenant_id, evento_consulta_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS uq_turnos_agente_tenant_id_evento_consulta_id;
