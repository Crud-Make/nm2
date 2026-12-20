-- +goose Up
-- Spec 092: interrupção de emergência do Caco por tenant e teto de autonomia (nível 1 a 4).
ALTER TABLE caco_config
    ADD COLUMN teto_nivel      smallint NOT NULL DEFAULT 2 CHECK (teto_nivel BETWEEN 1 AND 4),
    ADD COLUMN suspenso_em     timestamptz,
    ADD COLUMN suspenso_por    uuid,
    ADD COLUMN retomado_por    uuid,
    ADD COLUMN motivo_retomada text;

-- +goose Down
ALTER TABLE caco_config
    DROP COLUMN teto_nivel, DROP COLUMN suspenso_em, DROP COLUMN suspenso_por,
    DROP COLUMN retomado_por, DROP COLUMN motivo_retomada;
