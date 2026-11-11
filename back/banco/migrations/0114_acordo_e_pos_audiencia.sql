-- Spec 033-C ("Dados"). Dono: audiencia. Acordo e pós-audiência como colunas de audiencias.
-- Todas nulas e sem padrão: o ALTER não reescreve a tabela. numeric(14,2) guarda 2 casas; nunca negativo; mín ≤ máx.

-- +goose Up
ALTER TABLE audiencias
    ADD COLUMN possui_proposta_acordo      boolean,
    ADD COLUMN cliente_autoriza_negociacao boolean,
    ADD COLUMN valor_minimo_acordo         numeric(14, 2) CHECK (valor_minimo_acordo >= 0),
    ADD COLUMN valor_maximo_acordo         numeric(14, 2) CHECK (valor_maximo_acordo >= 0),
    ADD COLUMN observacoes_acordo          text,
    ADD COLUMN resultado                   text,
    ADD COLUMN houve_acordo                boolean,
    ADD COLUMN proxima_providencia         text,
    ADD COLUMN prazo_proxima_providencia   date,
    ADD COLUMN observacoes_pos             text,
    ADD CONSTRAINT audiencias_acordo_minimo_ate_maximo CHECK (valor_minimo_acordo <= valor_maximo_acordo);

-- +goose Down
ALTER TABLE audiencias
    DROP CONSTRAINT audiencias_acordo_minimo_ate_maximo,
    DROP COLUMN possui_proposta_acordo,
    DROP COLUMN cliente_autoriza_negociacao,
    DROP COLUMN valor_minimo_acordo,
    DROP COLUMN valor_maximo_acordo,
    DROP COLUMN observacoes_acordo,
    DROP COLUMN resultado,
    DROP COLUMN houve_acordo,
    DROP COLUMN proxima_providencia,
    DROP COLUMN prazo_proxima_providencia,
    DROP COLUMN observacoes_pos;
