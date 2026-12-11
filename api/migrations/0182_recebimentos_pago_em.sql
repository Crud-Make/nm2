-- Data em que o recebimento passou a pago (gráfico previsto x recebido); os já pagos herdam atualizado_em.

-- +goose Up
ALTER TABLE recebimentos ADD COLUMN pago_em timestamptz;
UPDATE recebimentos SET pago_em = atualizado_em WHERE status = 'pago';

-- +goose Down
ALTER TABLE recebimentos DROP COLUMN pago_em;
