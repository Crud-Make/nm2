-- Spec 107 ("Dados"), decisão 039. Dono: orquestrador. Cada pesquisa na internet que o Caco começou: quem, quando,
-- resultado, buscas, endereços usados, tempo e custo. Nunca o tema nem a pergunta. A chave é o pedido: uma por pergunta.
-- usuario_id é o do pedido, que some junto com a pessoa; por isso só o pedido tem FK.

-- +goose Up
CREATE TABLE pesquisas_web_caco (
    tenant_id      uuid          NOT NULL REFERENCES tenants (id),
    pedido_id      uuid          NOT NULL,
    usuario_id     uuid          NOT NULL,
    resultado      text          NOT NULL DEFAULT 'iniciada'
        CHECK (resultado IN ('iniciada', 'ok', 'sem_fonte', 'falhou', 'demorou', 'desligada')),
    buscas         integer       NOT NULL DEFAULT 0 CHECK (buscas >= 0),
    enderecos      text[]        NOT NULL DEFAULT '{}',
    dur_ms         integer       NOT NULL DEFAULT 0 CHECK (dur_ms >= 0),
    custo_centavos numeric(12,4) NOT NULL DEFAULT 0 CHECK (custo_centavos >= 0),
    criada_em      timestamptz   NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, pedido_id),
    FOREIGN KEY (tenant_id, pedido_id) REFERENCES pedidos_agente_interno (tenant_id, id) ON DELETE CASCADE
);
-- A conta do dia de cada escritório (até 100).
CREATE INDEX idx_pesquisas_web_caco_tenant_id_criada_em ON pesquisas_web_caco (tenant_id, criada_em DESC);

-- +goose Down
DROP TABLE pesquisas_web_caco;
