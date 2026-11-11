-- Spec 038-C ("Dados"). Dono: financeiro. Meta do período com as tarefas da equipe e os dados do PIX e o modelo da
-- cobrança (uma linha por escritório). Vêm de financeiro_metas, financeiro_meta_tarefas e financeiro_config do NM ONE.
-- A meta vale por período e início (o primeiro dia do mês ou a segunda-feira); o upsert usa o UNIQUE.

-- +goose Up
CREATE TABLE metas_financeiras (
    tenant_id           uuid        NOT NULL REFERENCES tenants (id),
    id                  uuid        NOT NULL DEFAULT uuidv7(),
    periodo             text        NOT NULL CHECK (periodo IN ('mensal', 'semanal')),
    inicio              date        NOT NULL,
    valor_alvo_centavos bigint      NOT NULL CHECK (valor_alvo_centavos > 0),
    observacao          text        CHECK (char_length(observacao) <= 2000),
    criado_por          uuid,
    criado_em           timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, periodo, inicio),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por)
);
-- Cobre a FK (tenant_id, criado_por) para o DELETE de usuário.
CREATE INDEX idx_metas_financeiras_tenant_id_criado_por ON metas_financeiras (tenant_id, criado_por)
    WHERE criado_por IS NOT NULL;

CREATE TABLE tarefas_meta (
    tenant_id               uuid        NOT NULL REFERENCES tenants (id),
    id                      uuid        NOT NULL DEFAULT uuidv7(),
    meta_id                 uuid        NOT NULL,
    responsavel_id          uuid,
    descricao               text        NOT NULL CHECK (char_length(btrim(descricao)) BETWEEN 1 AND 500),
    valor_esperado_centavos bigint      CHECK (valor_esperado_centavos >= 0),
    concluida               boolean     NOT NULL DEFAULT false,
    concluida_em            timestamptz,
    ordem                   integer     NOT NULL DEFAULT 0,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, meta_id) REFERENCES metas_financeiras (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, responsavel_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (responsavel_id)
);
CREATE INDEX idx_tarefas_meta_tenant_id_meta_id ON tarefas_meta (tenant_id, meta_id, ordem);
-- Cobre a FK (tenant_id, responsavel_id) para o DELETE de usuário.
CREATE INDEX idx_tarefas_meta_tenant_id_responsavel_id ON tarefas_meta (tenant_id, responsavel_id)
    WHERE responsavel_id IS NOT NULL;

-- A chave PIX de recebimento é dado público do escritório (vai no texto da cobrança): texto puro (spec 038, item 22).
CREATE TABLE config_financeiro (
    tenant_id       uuid        PRIMARY KEY REFERENCES tenants (id),
    escritorio_nome text        CHECK (char_length(escritorio_nome) <= 200),
    pix_tipo        text        CHECK (pix_tipo IN ('CNPJ', 'CPF', 'E-mail', 'Telefone', 'Chave aleatória')),
    pix_chave       text        CHECK (char_length(pix_chave) <= 200),
    pix_favorecido  text        CHECK (char_length(pix_favorecido) <= 200),
    pix_banco       text        CHECK (char_length(pix_banco) <= 200),
    modelo_cobranca text        CHECK (char_length(modelo_cobranca) <= 4000),
    atualizado_por  uuid,
    atualizado_em   timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, atualizado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (atualizado_por)
);

-- +goose Down
DROP TABLE config_financeiro;
DROP TABLE tarefas_meta;
DROP TABLE metas_financeiras;
