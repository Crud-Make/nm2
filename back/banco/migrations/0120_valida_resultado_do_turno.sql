-- Valida o CHECK que a 0119 criou NOT VALID: SHARE UPDATE EXCLUSIVE, a escrita em turnos_agente segue.

-- +goose Up
ALTER TABLE turnos_agente VALIDATE CONSTRAINT turnos_agente_resultado_check;

-- +goose Down
-- Nada a desfazer: a 0119 desfaz o CHECK.
