-- Banco de teses do escritório (spec 066-B): o advogado guarda a tese (área da lista area_direito), a IA recebe as
-- relevantes ao gerar a minuta e o advogado insere no editor. Busca por palavras (português) sobre título, texto e
-- fundamentos.

-- +goose Up
CREATE TABLE teses_minuta (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    titulo        text        NOT NULL CHECK (char_length(titulo) BETWEEN 1 AND 200),
    area          text        NOT NULL CHECK (char_length(area) BETWEEN 1 AND 60),
    texto         text        NOT NULL CHECK (char_length(texto) BETWEEN 1 AND 20000),
    fundamentos   text        NOT NULL DEFAULT '' CHECK (char_length(fundamentos) <= 4000),
    criado_por    uuid        NOT NULL,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    busca         tsvector    GENERATED ALWAYS AS (
        to_tsvector('portuguese', titulo || ' ' || texto || ' ' || fundamentos)) STORED,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);

CREATE INDEX teses_minuta_tenant_area_idx ON teses_minuta (tenant_id, area);
CREATE INDEX teses_minuta_busca_idx ON teses_minuta USING gin (busca);

-- +goose Down
DROP TABLE teses_minuta;
