-- Spec 039-D ("Dados"). Dono: bi. Quem foi contatado no pós-venda e em qual ocasião (pos_venda.sql:40-78 do NM ONE).
-- Contato registrado não muda (pos_venda.sql:91-95): o módulo só insere. A ocasião é calculada no Go.

-- +goose Up
CREATE TABLE pos_venda_contatos (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    cliente_id     uuid        NOT NULL,
    motivo         text        NOT NULL CHECK (motivo IN ('aniversario', 'beneficio', 'marco', 'outro')),
    ocasiao        text        NOT NULL CHECK (btrim(ocasiao) <> ''),
    canal          text        NOT NULL DEFAULT 'whatsapp' CHECK (canal IN ('whatsapp', 'ligacao', 'presencial', 'outro')),
    observacao     text,
    registrado_por uuid        NOT NULL,
    registrado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, cliente_id, ocasiao),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id),
    FOREIGN KEY (tenant_id, registrado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_pos_venda_contatos_tenant_id_registrado_em ON pos_venda_contatos (tenant_id, registrado_em DESC);

-- +goose Down
DROP TABLE pos_venda_contatos;
