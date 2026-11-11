-- Spec 033-B ("Dados"). Dono: audiencia. Testemunhas da audiência e o histórico de contatos de cada uma.
-- FKs compostas com tenant_id: audiência, testemunha e autor são sempre do mesmo escritório (cenário 13).
-- Remover a audiência ou a testemunha apaga o que pende dela (cenário 18). Contato só se acrescenta (cenário 17).
-- chave_idempotencia: repetir o Idempotency-Key devolve o mesmo registro (cenário 32).

-- +goose Up
CREATE TABLE testemunhas_audiencia (
    id                  uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id           uuid        NOT NULL REFERENCES tenants (id),
    audiencia_id        uuid        NOT NULL,
    nome                text        NOT NULL CHECK (btrim(nome) <> ''),
    cpf                 text,
    telefone            text,
    endereco            text,
    email               text,
    relacao_com_cliente text,
    o_que_conhece       text,
    disponibilidade     text,
    forma_participacao  text        CHECK (forma_participacao IN ('presencial', 'videochamada', 'outro')),
    status              text        NOT NULL DEFAULT 'nao_contatada' CHECK (status IN ('nao_contatada', 'contatada',
                                        'aguardando_confirmacao', 'confirmada', 'nao_podera_comparecer')),
    observacoes         text,
    chave_idempotencia  text,
    criado_por          uuid        NOT NULL,
    criado_em           timestamptz NOT NULL DEFAULT now(),
    atualizado_em       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, audiencia_id) REFERENCES audiencias (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_testemunhas_audiencia_tenant_id_audiencia_id ON testemunhas_audiencia (tenant_id, audiencia_id);
CREATE UNIQUE INDEX idx_testemunhas_audiencia_tenant_id_chave_idempotencia
    ON testemunhas_audiencia (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL;

CREATE TABLE contatos_testemunha (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    testemunha_id      uuid        NOT NULL,
    tipo               text        NOT NULL CHECK (tipo IN ('whatsapp', 'ligacao', 'presencial', 'email', 'outro')),
    resumo             text        NOT NULL CHECK (btrim(resumo) <> ''),
    chave_idempotencia text,
    criado_por         uuid        NOT NULL,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, testemunha_id) REFERENCES testemunhas_audiencia (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_contatos_testemunha_tenant_id_testemunha_id
    ON contatos_testemunha (tenant_id, testemunha_id, criado_em DESC);
CREATE UNIQUE INDEX idx_contatos_testemunha_tenant_id_chave_idempotencia
    ON contatos_testemunha (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL;

-- +goose Down
DROP TABLE contatos_testemunha;
DROP TABLE testemunhas_audiencia;
