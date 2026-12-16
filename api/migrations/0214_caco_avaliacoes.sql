-- Avaliação (👍/👎) das respostas do Caco no chat. Dono: orquestrador (Caco).
-- A correção e o acerto viram memória do Caco (caco_memorias tipo correcao/acerto).

-- +goose Up
CREATE TABLE caco_avaliacoes (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    mensagem_id   uuid        NOT NULL,
    usuario_id    uuid        NOT NULL,
    nota          smallint    NOT NULL CHECK (nota IN (-1, 1)),
    motivo        text        CHECK (char_length(motivo) <= 300),
    criada_em     timestamptz NOT NULL DEFAULT now(),
    atualizada_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, mensagem_id, usuario_id),
    FOREIGN KEY (tenant_id, mensagem_id) REFERENCES chat_mensagens (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_caco_avaliacoes_tenant_id_usuario_id ON caco_avaliacoes (tenant_id, usuario_id);

ALTER TABLE caco_memorias
    DROP CONSTRAINT caco_memorias_tipo_check,
    ADD CONSTRAINT caco_memorias_tipo_check
        CHECK (tipo IN ('fato', 'preferencia', 'combinado', 'pendencia', 'correcao', 'acerto')) NOT VALID;
ALTER TABLE caco_memorias VALIDATE CONSTRAINT caco_memorias_tipo_check;

-- +goose Down
UPDATE caco_memorias SET esquecida_em = now(), tipo = 'fato' WHERE tipo IN ('correcao', 'acerto');
ALTER TABLE caco_memorias
    DROP CONSTRAINT caco_memorias_tipo_check,
    ADD CONSTRAINT caco_memorias_tipo_check CHECK (tipo IN ('fato', 'preferencia', 'combinado', 'pendencia'));
DROP TABLE caco_avaliacoes;
