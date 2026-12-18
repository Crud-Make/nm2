-- Spec 089 ("Dados", item 7). Dono: orquestrador. Cada ferramenta que o agente interno de fato executou; só insert,
-- nunca a pergunta (spec 022). FK composta com tenant: usuarios tem UNIQUE (tenant_id, id).

-- +goose Up
CREATE TABLE consultas_agente_interno (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    id         uuid        NOT NULL DEFAULT uuidv7(),
    usuario_id uuid,
    ferramenta text        NOT NULL,
    resultado  text        NOT NULL CHECK (resultado IN ('ok', 'erro', 'recusada')),
    itens      integer     NOT NULL DEFAULT 0 CHECK (itens >= 0),
    fontes     text[]      NOT NULL DEFAULT '{}',
    criada_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (usuario_id)
);
-- As últimas do tenant (GET /v1/agente-interno/consultas).
CREATE INDEX idx_consultas_agente_interno_tenant_id_criada_em ON consultas_agente_interno (tenant_id, criada_em DESC);
-- FK com SET NULL: índice para o apagar do usuário não varrer a tabela.
CREATE INDEX idx_consultas_agente_interno_tenant_id_usuario_id
    ON consultas_agente_interno (tenant_id, usuario_id) WHERE usuario_id IS NOT NULL;

-- +goose Down
DROP TABLE consultas_agente_interno;
