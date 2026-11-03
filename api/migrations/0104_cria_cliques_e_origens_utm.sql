-- Spec 047 B2 ("Dados"). Dono: captacao. Cliques no /track e a primeira origem de cada contato.
-- A origem é a primeira: o módulo grava com ON CONFLICT DO NOTHING e nunca atualiza.

-- +goose Up
CREATE TABLE cliques_utm (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid        NOT NULL,
    link_id    uuid        NOT NULL,
    ip_hash    bytea       NOT NULL,
    clicado_em timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, link_id) REFERENCES links_utm (tenant_id, id)
);
CREATE INDEX idx_cliques_utm_tenant_id_link_id_clicado_em ON cliques_utm (tenant_id, link_id, clicado_em);

CREATE TABLE origens_contato (
    tenant_id    uuid        NOT NULL,
    contato_id   uuid        NOT NULL,
    link_id      uuid        NOT NULL,
    utm_source   text        NOT NULL,
    utm_medium   text,
    utm_campaign text,
    utm_term     text,
    utm_content  text,
    capturado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, contato_id),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    FOREIGN KEY (tenant_id, link_id) REFERENCES links_utm (tenant_id, id)
);

-- +goose Down
DROP TABLE origens_contato;
DROP TABLE cliques_utm;
