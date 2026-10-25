-- Dono: módulo captacao (spec 017). Destinos que recebem os eventos do escritório e o histórico de cada entrega.
-- Poucos destinos por escritório: o índice por tenant acha os destinos, e o filtro do evento roda sobre eles
-- (GIN junto do tenant_id pediria a extensão btree_gin, peça nova sem ganho nesse volume).
-- falhando_desde marca a primeira falha depois do último sucesso: base da pausa automática de 24 h (item 13).

-- +goose Up
CREATE TABLE destinos_webhook (
    id                       uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id                uuid        NOT NULL REFERENCES tenants (id),
    nome                     text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 80),
    url                      text        NOT NULL CHECK (url LIKE 'https://%'),
    eventos                  text[]      NOT NULL CHECK (cardinality(eventos) > 0),
    segredo_cifrado          bytea       NOT NULL,
    segredo_anterior_cifrado bytea,
    segredo_anterior_ate     timestamptz,
    ativo                    boolean     NOT NULL DEFAULT true,
    pausado_motivo           text,
    falhando_desde           timestamptz,
    ultima_entrega_em        timestamptz,
    criado_em                timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);
CREATE INDEX idx_destinos_webhook_tenant_id ON destinos_webhook (tenant_id);

CREATE TABLE entregas_webhook (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL,
    destino_id         uuid        NOT NULL,
    id_entrega         uuid        NOT NULL,
    evento             text        NOT NULL,
    corpo              jsonb       NOT NULL,
    status             text        NOT NULL DEFAULT 'pendente' CHECK (status IN ('pendente', 'entregue', 'falhou', 'parada')),
    tentativas         integer     NOT NULL DEFAULT 0,
    ultimo_status_http integer,
    ultimo_erro        text,
    criada_em          timestamptz NOT NULL DEFAULT now(),
    entregue_em        timestamptz,
    FOREIGN KEY (tenant_id, destino_id) REFERENCES destinos_webhook (tenant_id, id) ON DELETE CASCADE,
    UNIQUE (destino_id, id_entrega)
);
CREATE INDEX idx_entregas_webhook_tenant_id_destino_id_criada_em ON entregas_webhook (tenant_id, destino_id, criada_em DESC, id DESC);

-- +goose Down
DROP TABLE entregas_webhook;
DROP TABLE destinos_webhook;
