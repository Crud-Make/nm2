-- Senha do segundo cérebro (spec 065): uma por escritório, só com hash argon2id; o dono é quem definiu primeiro.
-- Destravar libera o manual e a base de conhecimento por 30 min para aquela sessão.

-- +goose Up
CREATE TABLE cerebro_senhas (
    tenant_id     uuid        PRIMARY KEY REFERENCES tenants (id),
    usuario_id    uuid        NOT NULL,
    senha_hash    text        NOT NULL,
    criada_em     timestamptz NOT NULL DEFAULT now(),
    atualizada_em timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id)
);

CREATE TABLE cerebro_destravas (
    sessao_id uuid        PRIMARY KEY REFERENCES sessoes (id) ON DELETE CASCADE,
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    expira_em timestamptz NOT NULL
);

-- +goose Down
DROP TABLE cerebro_destravas;
DROP TABLE cerebro_senhas;
