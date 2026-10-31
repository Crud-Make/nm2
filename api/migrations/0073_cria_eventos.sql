-- Spec 043-A ("Dados"). Dono: plataforma/eventos. Fato publicado uma vez por (tenant, nome, chave); a distribuição
-- aos assinantes fica nos jobs do River.

-- +goose Up
CREATE TABLE eventos (
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    id             uuid        NOT NULL DEFAULT uuidv7(),
    nome           text        NOT NULL CHECK (nome ~ '^[a-z_]+\.[a-z_]+\.v[0-9]+$'),
    chave          text        NOT NULL,
    dados          jsonb       NOT NULL DEFAULT '{}',
    criado_em      timestamptz NOT NULL DEFAULT now(),
    distribuido_em timestamptz,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, nome, chave)
);
-- Limpeza diária de todos os tenants por data (job eventos.limpar).
CREATE INDEX idx_eventos_criado_em ON eventos (criado_em);

-- +goose Down
DROP TABLE eventos;
