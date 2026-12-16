-- Spec 078 ("Dados"). Dono: agente (Caco). FKs compostas com tenant.

-- +goose Up
-- usuario_id NULL = memória do escritório.
CREATE TABLE caco_memorias (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    usuario_id         uuid,
    tipo               text        NOT NULL CHECK (tipo IN ('fato', 'preferencia', 'combinado', 'pendencia')),
    texto              text        NOT NULL CHECK (btrim(texto) <> '' AND char_length(texto) <= 500),
    cliente_id         uuid,
    origem_mensagem_id uuid,
    criada_em          timestamptz NOT NULL DEFAULT now(),
    atualizada_em      timestamptz NOT NULL DEFAULT now(),
    esquecida_em       timestamptz,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE SET NULL (cliente_id)
);
CREATE INDEX idx_caco_memorias_tenant_id_usuario_id ON caco_memorias (tenant_id, usuario_id, atualizada_em DESC)
    WHERE esquecida_em IS NULL;
CREATE INDEX idx_caco_memorias_tenant_id_cliente_id ON caco_memorias (tenant_id, cliente_id)
    WHERE esquecida_em IS NULL AND cliente_id IS NOT NULL;

-- chave tipo:alvo:dia: a mesma ação para a mesma coisa não se repete no dia.
CREATE TABLE caco_acoes (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    id          uuid        NOT NULL DEFAULT uuidv7(),
    rodada_id   uuid        NOT NULL,
    tipo        text        NOT NULL CHECK (btrim(tipo) <> ''),
    alvo        text        NOT NULL DEFAULT '',
    chave       text        NOT NULL CHECK (btrim(chave) <> ''),
    resumo      text        NOT NULL DEFAULT '',
    desfeita_em timestamptz,
    criada_em   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, chave)
);
CREATE INDEX idx_caco_acoes_tenant_id_criada_em ON caco_acoes (tenant_id, criada_em DESC);

CREATE TABLE caco_config (
    tenant_id        uuid        PRIMARY KEY REFERENCES tenants (id),
    ligado           boolean     NOT NULL DEFAULT true,
    hora_inicio      smallint    NOT NULL DEFAULT 7 CHECK (hora_inicio BETWEEN 0 AND 23),
    hora_fim         smallint    NOT NULL DEFAULT 20 CHECK (hora_fim BETWEEN 1 AND 24),
    ultima_rodada_em timestamptz,
    CHECK (hora_inicio < hora_fim)
);

-- +goose Down
DROP TABLE caco_config;
DROP TABLE caco_acoes;
DROP TABLE caco_memorias;
