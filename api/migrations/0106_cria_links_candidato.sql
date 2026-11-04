-- Spec 048 parte a ("Dados"). Dono: recrutamento. Link de uso único para o candidato enviar a assinatura.
-- Só o hash do token fica no banco; o uso é marcado por UPDATE condicional (usado_em IS NULL e não vencido).

-- +goose Up
CREATE TABLE links_candidato (
    id           uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id    uuid        NOT NULL REFERENCES tenants (id),
    candidato_id uuid        NOT NULL,
    token_hash   bytea       NOT NULL UNIQUE,
    expira_em    timestamptz NOT NULL DEFAULT now() + interval '7 days',
    usado_em     timestamptz,
    criado_em    timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, candidato_id) REFERENCES candidatos (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_links_candidato_tenant_id_candidato_id ON links_candidato (tenant_id, candidato_id);

-- +goose Down
DROP TABLE links_candidato;
