-- Spec 115, item 12b e "Dados", decisão 039. Dono: orquestrador. As pesquisas na internet da Produção Jurídica e do MinutoNM,
-- uma linha por chamada ao provedor. termos são os que ele diz ter buscado, já tarjados; nunca o pedido, os fatos do caso nem
-- o texto da página. usuario_id nulo é o próprio agente; a linha some junto com a pessoa, como na pesquisas_web_caco.

-- +goose Up
CREATE TABLE pesquisas_web_documentos (
    tenant_id      uuid          NOT NULL REFERENCES tenants (id),
    id             uuid          NOT NULL DEFAULT uuidv7(),
    usuario_id     uuid,
    origem         text          NOT NULL CHECK (origem IN ('producao', 'minutonm')),
    onde           text          NOT NULL CHECK (char_length(onde) BETWEEN 1 AND 60),
    termos         text[]        NOT NULL DEFAULT '{}' CHECK (cardinality(termos) <= 10),
    resultado      text          NOT NULL CHECK (resultado IN ('ok', 'sem_fonte', 'falhou', 'demorou', 'desligada')),
    buscas         integer       NOT NULL DEFAULT 0 CHECK (buscas >= 0),
    enderecos      text[]        NOT NULL DEFAULT '{}' CHECK (cardinality(enderecos) <= 20),
    dur_ms         integer       NOT NULL DEFAULT 0 CHECK (dur_ms >= 0),
    custo_centavos numeric(12,4) NOT NULL DEFAULT 0 CHECK (custo_centavos >= 0),
    criada_em      timestamptz   NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
-- A lista da direção: as mais novas do escritório.
CREATE INDEX idx_pesquisas_web_documentos_tenant_id_criada_em ON pesquisas_web_documentos (tenant_id, criada_em DESC);
-- Sem este, apagar a pessoa (o CASCADE) varreria a tabela.
CREATE INDEX idx_pesquisas_web_documentos_usuario ON pesquisas_web_documentos (tenant_id, usuario_id);

-- +goose Down
DROP TABLE pesquisas_web_documentos;
