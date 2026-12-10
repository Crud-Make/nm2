-- +goose Up
-- Custos da plataforma (do NM ONE): o gasto da IA por dia e por função, os custos lançados pelo admin e os cartões
-- da conta. Cartão só como registro: apelido, bandeira, 4 últimos dígitos e vencimento; o número nunca entra.
CREATE TABLE consumo_ia_diario (
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    dia date NOT NULL,
    funcao text NOT NULL,
    centavos float8 NOT NULL DEFAULT 0,
    PRIMARY KEY (tenant_id, dia, funcao)
);

CREATE TABLE cartoes_conta (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    apelido text NOT NULL CHECK (length(apelido) BETWEEN 1 AND 60),
    bandeira text CHECK (length(bandeira) <= 30),
    ultimos4 text CHECK (ultimos4 ~ '^[0-9]{4}$'),
    vencimento text CHECK (vencimento ~ '^(0[1-9]|1[0-2])/[0-9]{2}$'),
    ativo boolean NOT NULL DEFAULT true,
    observacao text CHECK (length(observacao) <= 300),
    criado_em timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);

CREATE TABLE custos_plataforma (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    servico text NOT NULL CHECK (length(servico) BETWEEN 1 AND 80),
    ativo boolean NOT NULL DEFAULT true,
    valor numeric(12, 2) CHECK (valor >= 0),
    moeda text NOT NULL CHECK (moeda IN ('BRL', 'USD')),
    ciclo text NOT NULL CHECK (ciclo IN ('mensal', 'anual', 'consumo')),
    dia_cobranca smallint CHECK (dia_cobranca BETWEEN 1 AND 31),
    mes_cobranca smallint CHECK (mes_cobranca BETWEEN 1 AND 12),
    cartao_id uuid,
    observacao text CHECK (length(observacao) <= 500),
    criado_em timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, cartao_id) REFERENCES cartoes_conta (tenant_id, id) ON DELETE SET NULL (cartao_id)
);
CREATE INDEX custos_plataforma_tenant ON custos_plataforma (tenant_id);
CREATE INDEX cartoes_conta_tenant ON cartoes_conta (tenant_id);

-- +goose Down
DROP TABLE custos_plataforma;
DROP TABLE cartoes_conta;
DROP TABLE consumo_ia_diario;
