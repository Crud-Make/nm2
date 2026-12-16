-- Escrita de ferramenta do Caco feita uma vez por pedido: o job repetido (PR #608) devolve o resultado gravado sem
-- escrever de novo. chave = pedido_id:ferramenta:sha256 dos argumentos normalizados. Fora de caco_acoes porque ela é
-- a lista de ações da tela e o Desfazer.
-- +goose Up
CREATE TABLE caco_ferramentas_feitas (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    chave     text        NOT NULL CHECK (btrim(chave) <> ''),
    resultado jsonb       NOT NULL,
    criada_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, chave)
);

-- +goose Down
DROP TABLE caco_ferramentas_feitas;
