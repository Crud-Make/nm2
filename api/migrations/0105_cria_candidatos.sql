-- Spec 048 parte a ("Dados"). Dono: recrutamento. Candidato a vaga do escritório e o status do processo seletivo.

-- +goose Up
CREATE TABLE candidatos (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    nome           text        NOT NULL CHECK (btrim(nome) <> ''),
    email          text,
    whatsapp_e164  text        NOT NULL CHECK (whatsapp_e164 ~ '^\+55\d{10,11}$'),
    vaga           text        NOT NULL CHECK (btrim(vaga) <> ''),
    notas          text        NOT NULL DEFAULT '',
    status         text        NOT NULL DEFAULT 'registrado'
                               CHECK (status IN ('registrado', 'agendado', 'entrevistado', 'aprovado', 'rejeitado')),
    decidido_por   uuid,
    decidido_em    timestamptz,
    responsavel_id uuid,
    criado_por     uuid, -- NULL = o agente de IA cadastrou (ferramenta cadastrar_candidato)
    criado_em      timestamptz NOT NULL DEFAULT now(),
    atualizado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, decidido_por) REFERENCES usuarios (tenant_id, id),
    FOREIGN KEY (tenant_id, responsavel_id) REFERENCES usuarios (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_candidatos_tenant_id_status_criado_em ON candidatos (tenant_id, status, criado_em DESC);

-- +goose Down
DROP TABLE candidatos;
