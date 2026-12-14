-- +goose Up
-- Pesquisa profunda do MinutoNM (spec 066-E): plano, buscas e relatório com fontes que o advogado revisa e anexa à minuta.
CREATE TABLE pesquisas_profundas (
    id                 uuid          PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid          NOT NULL REFERENCES tenants (id),
    pergunta           text          NOT NULL CHECK (char_length(pergunta) BETWEEN 3 AND 2000),
    sigilosa           boolean       NOT NULL DEFAULT false,
    estado             text          NOT NULL DEFAULT 'planejando'
        CHECK (estado IN ('planejando', 'pesquisando', 'escrevendo', 'concluida', 'falhou')),
    plano              text[]        NOT NULL DEFAULT '{}' CHECK (cardinality(plano) <= 8),
    passos_feitos      integer       NOT NULL DEFAULT 0 CHECK (passos_feitos BETWEEN 0 AND 8),
    relatorio          text          NOT NULL DEFAULT '' CHECK (char_length(relatorio) <= 60000),
    fontes             jsonb,
    web_indisponivel   boolean       NOT NULL DEFAULT false,
    motivo_falha       text          NOT NULL DEFAULT '',
    tokens_entrada     integer       NOT NULL DEFAULT 0,
    tokens_saida       integer       NOT NULL DEFAULT 0,
    custo_centavos     numeric(12,4) NOT NULL DEFAULT 0,
    chave_idempotencia uuid          NOT NULL,
    criado_por         uuid          NOT NULL,
    criado_em          timestamptz   NOT NULL DEFAULT now(),
    atualizado_em      timestamptz   NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);

CREATE INDEX ix_pesquisas_profundas_dono ON pesquisas_profundas (tenant_id, criado_por, criado_em DESC);

ALTER TABLE minutas
    ADD COLUMN pesquisa_profunda_id uuid,
    ADD CONSTRAINT minutas_pesquisa_profunda_fk FOREIGN KEY (tenant_id, pesquisa_profunda_id)
        REFERENCES pesquisas_profundas (tenant_id, id);

-- +goose Down
ALTER TABLE minutas DROP COLUMN pesquisa_profunda_id;
DROP TABLE pesquisas_profundas;
