-- Spec 095 ("Dados"). Dono: painel. Etiqueta de prioridade do informe no quadro; os que já existem ficam normal.

-- +goose Up
ALTER TABLE informes ADD COLUMN prioridade text NOT NULL DEFAULT 'normal'
    CHECK (prioridade IN ('extremamente_urgente', 'urgente', 'normal', 'pode_esperar'));

-- +goose Down
ALTER TABLE informes DROP COLUMN prioridade;
