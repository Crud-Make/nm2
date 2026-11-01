-- Spec 037-A ("Dados"). Dono: marketing.
-- Uma indicação por contato (cenário 7): o UNIQUE barra a segunda e o INSERT … ON CONFLICT DO NOTHING vira 409.
-- Contato de outro escritório não entra (cenário 10): as FKs são compostas com o tenant.
-- registrado_por nulo com registrado_pelo_agente = agente (cenário 23); chave_idempotencia é o Idempotency-Key (21).

-- +goose Up
CREATE TABLE indicacoes (
    tenant_id              uuid        NOT NULL REFERENCES tenants (id),
    id                     uuid        NOT NULL DEFAULT uuidv7(),
    indicado_contato_id    uuid        NOT NULL,
    indicador_contato_id   uuid,
    indicador_nome         text        CHECK (char_length(btrim(indicador_nome)) BETWEEN 1 AND 120),
    tipo_indicador         text        NOT NULL DEFAULT 'cliente'
                           CHECK (tipo_indicador IN ('cliente', 'familiar', 'profissional', 'sindicato', 'outro')),
    observacao             text        CHECK (char_length(observacao) <= 500),
    registrado_por         uuid,
    registrado_pelo_agente boolean     NOT NULL DEFAULT false,
    chave_idempotencia     uuid,
    registrado_em          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, indicado_contato_id),
    UNIQUE (tenant_id, chave_idempotencia),
    CHECK (indicador_contato_id IS NOT NULL OR indicador_nome IS NOT NULL),
    CHECK (indicador_contato_id <> indicado_contato_id),
    FOREIGN KEY (tenant_id, indicado_contato_id) REFERENCES contatos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, indicador_contato_id) REFERENCES contatos (tenant_id, id)
        ON DELETE SET NULL (indicador_contato_id),
    FOREIGN KEY (tenant_id, registrado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (registrado_por)
);
CREATE INDEX idx_indicacoes_indicador ON indicacoes (tenant_id, indicador_contato_id);
CREATE INDEX idx_indicacoes_registrado_em ON indicacoes (tenant_id, registrado_em DESC);
-- Sem este, apagar usuário varreria a tabela para o SET NULL.
CREATE INDEX idx_indicacoes_registrado_por ON indicacoes (tenant_id, registrado_por);

-- +goose Down
DROP TABLE indicacoes;
