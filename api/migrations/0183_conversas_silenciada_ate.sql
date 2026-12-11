-- Silenciar por tempo (NM ONE, ItemConversa.tsx:234-240: 8 h, 1 semana, sempre); nulo = sempre. Vence na leitura, sem job.

-- +goose Up
ALTER TABLE conversas ADD COLUMN silenciada_ate timestamptz;

-- +goose Down
ALTER TABLE conversas DROP COLUMN silenciada_ate;
