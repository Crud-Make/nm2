-- Previsão de término da audiência (spec 081, item 1): a agenda ocupa só do início ao fim. Opcional; sem fim a tela
-- usa a duração padrão. Dono: audiencia.

-- +goose Up
ALTER TABLE audiencias ADD COLUMN data_hora_fim timestamptz,
    ADD CONSTRAINT audiencias_data_hora_fim_check
        CHECK (data_hora_fim IS NULL OR (data_hora_fim > data_hora AND data_hora_fim <= data_hora + interval '12 hours'));

-- +goose Down
ALTER TABLE audiencias DROP CONSTRAINT audiencias_data_hora_fim_check, DROP COLUMN data_hora_fim;
