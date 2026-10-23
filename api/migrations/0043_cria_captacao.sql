-- Dono: módulo captacao (spec 011, parte A). O token da URL pública é a chave de busca da fonte.
-- A chegada guarda o que o formulário mandou (campos) e vale por 365 dias.

-- +goose Up
CREATE TABLE fontes_de_lead (
    id               uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id        uuid        NOT NULL REFERENCES tenants (id),
    nome             text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 80),
    token            text        NOT NULL UNIQUE,
    segredo_cifrado  bytea,
    template_id      uuid,
    ia_chama         boolean     NOT NULL DEFAULT false,
    redirecionar_para text,
    ativa            boolean     NOT NULL DEFAULT true,
    criada_em        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);

CREATE TABLE chegadas_de_lead (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    fonte_id    uuid        NOT NULL,
    resultado   text        NOT NULL CHECK (resultado IN ('criado', 'repetido', 'recusado')),
    motivo      text,
    id_externo  text,
    telefone    text,
    contato_id  uuid,
    campos      jsonb       NOT NULL DEFAULT '{}',
    recebida_em timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, fonte_id) REFERENCES fontes_de_lead (tenant_id, id),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id)
);
CREATE UNIQUE INDEX uq_chegadas_de_lead_fonte_id_id_externo ON chegadas_de_lead (fonte_id, id_externo)
    WHERE resultado = 'criado' AND id_externo IS NOT NULL;
CREATE INDEX idx_chegadas_de_lead_fonte_id_telefone_recebida_em ON chegadas_de_lead (fonte_id, telefone, recebida_em)
    WHERE resultado = 'criado' AND telefone IS NOT NULL;
CREATE INDEX idx_chegadas_de_lead_tenant_id_fonte_id_id ON chegadas_de_lead (tenant_id, fonte_id, id DESC);

-- +goose Down
DROP TABLE chegadas_de_lead;
DROP TABLE fontes_de_lead;
