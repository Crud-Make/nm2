-- Spec 038-A ("Dados"). Dono: financeiro. Dinheiro em centavos inteiros (bigint), nunca numeric nem float.
-- Contato por FK composta (tenant_id, contato_id): contatos tem UNIQUE (tenant_id, id) desde a 0041; usuarios, desde a 0030.
-- chave_idempotencia: o Idempotency-Key da criação; sem chave fica NULL, e NULLs não colidem no UNIQUE.

-- +goose Up
CREATE TABLE honorarios (
    tenant_id            uuid        NOT NULL REFERENCES tenants (id),
    id                   uuid        NOT NULL DEFAULT uuidv7(),
    contato_id           uuid        NOT NULL,
    descricao            text        NOT NULL CHECK (char_length(btrim(descricao)) BETWEEN 1 AND 500),
    valor_total_centavos bigint      NOT NULL CHECK (valor_total_centavos > 0),
    forma                text        NOT NULL CHECK (forma IN ('avista', 'parcelado', 'exito')),
    situacao             text        NOT NULL DEFAULT 'ativo' CHECK (situacao IN ('ativo', 'quitado', 'cancelado')),
    observacao           text        CHECK (char_length(observacao) <= 2000),
    chave_idempotencia   text,
    criado_por           uuid,
    criado_em            timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por)
);
CREATE INDEX idx_honorarios_criado ON honorarios (tenant_id, criado_em DESC);
CREATE INDEX idx_honorarios_contato ON honorarios (tenant_id, contato_id);

CREATE TABLE parcelas_honorario (
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    id             uuid        NOT NULL DEFAULT uuidv7(),
    honorario_id   uuid        NOT NULL,
    numero         integer     NOT NULL CHECK (numero BETWEEN 1 AND 120),
    valor_centavos bigint      NOT NULL CHECK (valor_centavos > 0),
    vencimento     date        NOT NULL,
    situacao       text        NOT NULL DEFAULT 'aberta' CHECK (situacao IN ('aberta', 'paga', 'cancelada')),
    pago_em        timestamptz,
    baixado_por    uuid,
    cobrado_em     timestamptz,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, honorario_id, numero),
    CHECK ((situacao = 'paga') = (pago_em IS NOT NULL)),
    FOREIGN KEY (tenant_id, honorario_id) REFERENCES honorarios (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, baixado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (baixado_por)
);
CREATE INDEX idx_parcelas_honorario_vencimento ON parcelas_honorario (tenant_id, vencimento) WHERE situacao = 'aberta';
CREATE INDEX idx_parcelas_honorario_pago ON parcelas_honorario (tenant_id, pago_em) WHERE situacao = 'paga';
-- Sem este, apagar um usuário varreria as parcelas para o SET NULL.
CREATE INDEX idx_parcelas_honorario_baixado_por ON parcelas_honorario (tenant_id, baixado_por);

-- +goose Down
DROP TABLE parcelas_honorario;
DROP TABLE honorarios;
