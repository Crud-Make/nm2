-- Spec 092 (regra 4, "Dados"). Dono: orquestrador. O registro do Caco ganha o resultado negada (acesso por área ou
-- ordem dentro de conteúdo barrados) e o motivo dele.

-- +goose Up
ALTER TABLE consultas_agente_interno DROP CONSTRAINT consultas_agente_interno_resultado_check,
    ADD CONSTRAINT consultas_agente_interno_resultado_check CHECK (resultado IN ('ok', 'erro', 'recusada', 'negada')),
    ADD COLUMN motivo text;

-- +goose Down
DELETE FROM consultas_agente_interno WHERE resultado = 'negada';
ALTER TABLE consultas_agente_interno DROP COLUMN motivo, DROP CONSTRAINT consultas_agente_interno_resultado_check,
    ADD CONSTRAINT consultas_agente_interno_resultado_check CHECK (resultado IN ('ok', 'erro', 'recusada'));
