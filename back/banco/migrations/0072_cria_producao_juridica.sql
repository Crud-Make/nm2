-- Spec 034-A ("Dados"). Dono: producao. Modelos do escritório, favoritos por pessoa e documentos gerados.
-- FKs compostas com tenant_id garantem no banco que modelo, cliente, processo e autor são do mesmo escritório; o
-- SET NULL (coluna) apaga só a referência e mantém o tenant_id (excluir modelo deixa os documentos, comportamento 10).

-- +goose Up
CREATE TABLE modelos_producao (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    tipo           text        NOT NULL CHECK (tipo IN ('peticao', 'documento')),
    area           text,
    categoria      text        NOT NULL CHECK (char_length(btrim(categoria)) BETWEEN 1 AND 80),
    nome           text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 160),
    descricao      text,
    palavras_chave text,
    conteudo       text        NOT NULL DEFAULT '' CHECK (char_length(conteudo) <= 200000),
    autor_id       uuid,
    criado_em      timestamptz NOT NULL DEFAULT now(),
    atualizado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id)
);
CREATE INDEX idx_modelos_producao_tenant_id_tipo_nome ON modelos_producao (tenant_id, tipo, nome, id);

-- Favoritar de novo não duplica: a PK resolve com ON CONFLICT DO NOTHING (cenário 32).
CREATE TABLE favoritos_producao (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    modelo_id  uuid        NOT NULL,
    usuario_id uuid        NOT NULL,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, modelo_id, usuario_id),
    FOREIGN KEY (tenant_id, modelo_id) REFERENCES modelos_producao (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_favoritos_producao_tenant_id_usuario_id ON favoritos_producao (tenant_id, usuario_id);

-- versao sobe a cada gravação: o PUT com versão velha muda 0 linhas e vira 409 (cenário 34).
CREATE TABLE documentos_producao (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    modelo_id          uuid,
    tipo               text        NOT NULL CHECK (tipo IN ('peticao', 'documento')),
    nome               text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 160),
    cliente_id         uuid,
    processo_id        uuid,
    movimentacao_id    uuid,
    conteudo           text        NOT NULL CHECK (char_length(conteudo) <= 200000),
    status             text        NOT NULL DEFAULT 'rascunho' CHECK (status IN ('rascunho', 'finalizado')),
    versao             integer     NOT NULL DEFAULT 1,
    autor_id           uuid,
    chave_idempotencia text,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, modelo_id) REFERENCES modelos_producao (tenant_id, id) ON DELETE SET NULL (modelo_id),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE SET NULL (cliente_id),
    FOREIGN KEY (tenant_id, processo_id) REFERENCES processos (tenant_id, id) ON DELETE SET NULL (processo_id),
    FOREIGN KEY (tenant_id, movimentacao_id) REFERENCES movimentacoes (tenant_id, id) ON DELETE SET NULL (movimentacao_id),
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id)
);
CREATE INDEX idx_documentos_producao_tenant_id_tipo_atualizado_em
    ON documentos_producao (tenant_id, tipo, atualizado_em DESC, id DESC);
CREATE INDEX idx_documentos_producao_tenant_id_cliente_id ON documentos_producao (tenant_id, cliente_id);
-- Gerar documento com o mesmo Idempotency-Key devolve o mesmo (cenário 32).
CREATE UNIQUE INDEX idx_documentos_producao_tenant_id_chave_idempotencia
    ON documentos_producao (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL;

-- +goose Down
DROP TABLE documentos_producao;
DROP TABLE favoritos_producao;
DROP TABLE modelos_producao;
