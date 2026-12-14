-- Playbook por etapa do funil (como PlaybookManager do NM ONE). Dono: funil. O agente de atendimento recebe o da etapa do contato.

-- +goose Up
CREATE TABLE playbooks_etapa (
    tenant_id         uuid        NOT NULL REFERENCES tenants (id),
    etapa_id          uuid        NOT NULL,
    objetivo          text        NOT NULL DEFAULT '' CHECK (char_length(objetivo) <= 1000),
    dicas             text        NOT NULL DEFAULT '' CHECK (char_length(dicas) <= 8000),
    topicos_proibidos text[]      NOT NULL DEFAULT '{}' CHECK (cardinality(topicos_proibidos) <= 50),
    atualizado_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, etapa_id),
    FOREIGN KEY (tenant_id, etapa_id) REFERENCES etapas_funil (tenant_id, id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE playbooks_etapa;
