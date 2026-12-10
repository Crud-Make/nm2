-- Dono: módulo processo. Várias caixas por escritório (NM ONE, EmailsDeMovimentacao.tsx): cada advogado encaminha os
-- avisos do tribunal para o Outlook conectado; o remetente do encaminhamento diz de qual caixa (e de quem) veio.

-- +goose Up
CREATE TABLE caixas_movimentacao (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    nome           text        NOT NULL,
    email_origem   text        NOT NULL CHECK (email_origem = lower(email_origem)),
    responsavel_id uuid        REFERENCES usuarios (id) ON DELETE SET NULL,
    ativa          boolean     NOT NULL DEFAULT true,
    criado_em      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, email_origem)
);

ALTER TABLE movimentacoes ADD COLUMN caixa_id uuid REFERENCES caixas_movimentacao (id) ON DELETE SET NULL;
CREATE INDEX idx_movimentacoes_tenant_id_caixa_id ON movimentacoes (tenant_id, caixa_id);

-- +goose Down
ALTER TABLE movimentacoes DROP COLUMN caixa_id;
DROP TABLE caixas_movimentacao;
