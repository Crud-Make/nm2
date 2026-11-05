-- Spec 055-A1 ("contrato e dados fixados"). Dono: tarefa. ClickNM: espaços → pastas → listas, status com grupo por
-- nó (lista própria → pasta própria → espaço) e templates de status; a tarefa da 045 ganha lista e status.
-- ordem é índice fracionário em texto comparado byte a byte (COLLATE "C"): a chave nova fica entre a anterior e a
-- seguinte sem renumerar ninguém.
-- status_tarefa tem um dono só (espaço, pasta, lista ou template); dono e nome_chave são gerados para a unicidade
-- do nome sem diferenciar maiúscula ser uma constraint adiável: trocar o nome de dois status na mesma transação
-- não esbarra no meio do caminho.
-- chave_idempotencia (decisão 003): o POST repetido com a mesma Idempotency-Key devolve o item já criado.
-- tarefas ganha colunas nulas sem default (sem reescrever a tabela). O status da tarefa sai só pelo mapa (RESTRICT).

-- +goose Up
CREATE TABLE espacos (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    nome          text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 100),
    cor           text        NOT NULL DEFAULT '#6b7280' CHECK (cor ~ '^#[0-9a-f]{6}$'),
    icone         text        CHECK (char_length(icone) <= 40),
    privado       boolean     NOT NULL DEFAULT false,
    padrao        boolean     NOT NULL DEFAULT false,
    ordem         text        COLLATE "C" NOT NULL CHECK (ordem <> ''),
    criado_por    uuid,
    chave_idempotencia uuid,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por)
);
CREATE UNIQUE INDEX idx_espacos_padrao ON espacos (tenant_id) WHERE padrao;
CREATE INDEX idx_espacos_ordem ON espacos (tenant_id, ordem);
CREATE UNIQUE INDEX idx_espacos_chave_idempotencia ON espacos (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;

CREATE TABLE espacos_membros (
    tenant_id  uuid NOT NULL REFERENCES tenants (id),
    espaco_id  uuid NOT NULL,
    usuario_id uuid NOT NULL,
    PRIMARY KEY (tenant_id, espaco_id, usuario_id),
    FOREIGN KEY (tenant_id, espaco_id) REFERENCES espacos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
-- Espaços de que o usuário é membro (árvore) e o cascade ao apagar o usuário.
CREATE INDEX idx_espacos_membros_usuario ON espacos_membros (tenant_id, usuario_id);

CREATE TABLE pastas (
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    id              uuid        NOT NULL DEFAULT uuidv7(),
    espaco_id       uuid        NOT NULL,
    nome            text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 100),
    cor             text        NOT NULL DEFAULT '#6b7280' CHECK (cor ~ '^#[0-9a-f]{6}$'),
    ordem           text        COLLATE "C" NOT NULL CHECK (ordem <> ''),
    status_proprios boolean     NOT NULL DEFAULT false,
    chave_idempotencia uuid,
    criado_em       timestamptz NOT NULL DEFAULT now(),
    atualizado_em   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, espaco_id, id),
    FOREIGN KEY (tenant_id, espaco_id) REFERENCES espacos (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_pastas_ordem ON pastas (tenant_id, espaco_id, ordem);
CREATE UNIQUE INDEX idx_pastas_chave_idempotencia ON pastas (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;

CREATE TABLE listas (
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    id              uuid        NOT NULL DEFAULT uuidv7(),
    espaco_id       uuid        NOT NULL,
    pasta_id        uuid,
    nome            text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 100),
    cor             text        NOT NULL DEFAULT '#6b7280' CHECK (cor ~ '^#[0-9a-f]{6}$'),
    ordem           text        COLLATE "C" NOT NULL CHECK (ordem <> ''),
    status_proprios boolean     NOT NULL DEFAULT false,
    entrada         boolean     NOT NULL DEFAULT false,
    chave_idempotencia uuid,
    criado_em       timestamptz NOT NULL DEFAULT now(),
    atualizado_em   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, espaco_id) REFERENCES espacos (tenant_id, id) ON DELETE CASCADE,
    -- A pasta é do mesmo espaço da lista (garantido pelo banco).
    FOREIGN KEY (tenant_id, espaco_id, pasta_id) REFERENCES pastas (tenant_id, espaco_id, id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX idx_listas_entrada ON listas (tenant_id) WHERE entrada;
CREATE INDEX idx_listas_ordem ON listas (tenant_id, espaco_id, pasta_id, ordem);
CREATE UNIQUE INDEX idx_listas_chave_idempotencia ON listas (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;

CREATE TABLE modelos_status (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    id         uuid        NOT NULL DEFAULT uuidv7(),
    nome       text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 60),
    de_fabrica boolean     NOT NULL DEFAULT false,
    chave_idempotencia uuid,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, nome)
);
CREATE UNIQUE INDEX idx_modelos_status_chave_idempotencia ON modelos_status (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;

CREATE TABLE status_tarefa (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    id         uuid        NOT NULL DEFAULT uuidv7(),
    espaco_id  uuid,
    pasta_id   uuid,
    lista_id   uuid,
    modelo_id  uuid,
    dono       uuid        NOT NULL GENERATED ALWAYS AS (coalesce(espaco_id, pasta_id, lista_id, modelo_id)) STORED,
    nome       text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 40),
    nome_chave text        NOT NULL GENERATED ALWAYS AS (lower(nome)) STORED,
    cor        text        NOT NULL DEFAULT '#6b7280' CHECK (cor ~ '^#[0-9a-f]{6}$'),
    grupo      text        NOT NULL CHECK (grupo IN ('nao_iniciado', 'ativo', 'fechado')),
    ordem      integer     NOT NULL CHECK (ordem >= 0),
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    CHECK (num_nonnulls(espaco_id, pasta_id, lista_id, modelo_id) = 1),
    UNIQUE (tenant_id, dono, nome_chave) DEFERRABLE INITIALLY DEFERRED,
    FOREIGN KEY (tenant_id, espaco_id) REFERENCES espacos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, pasta_id) REFERENCES pastas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, lista_id) REFERENCES listas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, modelo_id) REFERENCES modelos_status (tenant_id, id) ON DELETE CASCADE
);
-- Status em vigor do nó (lido por dono) e o cascade de cada dono.
CREATE INDEX idx_status_tarefa_dono ON status_tarefa (tenant_id, dono, ordem);
CREATE INDEX idx_status_tarefa_espaco ON status_tarefa (tenant_id, espaco_id) WHERE espaco_id IS NOT NULL;
CREATE INDEX idx_status_tarefa_pasta ON status_tarefa (tenant_id, pasta_id) WHERE pasta_id IS NOT NULL;
CREATE INDEX idx_status_tarefa_lista ON status_tarefa (tenant_id, lista_id) WHERE lista_id IS NOT NULL;
CREATE INDEX idx_status_tarefa_modelo ON status_tarefa (tenant_id, modelo_id) WHERE modelo_id IS NOT NULL;

-- Os 4 de fábrica (spec 055-A1). Primeiro de cada = nao_iniciado, último = fechado, o resto ativo. Uma fonte só: a
-- migration e o módulo tarefa (escritório novo, na primeira leitura da árvore) chamam a mesma função; repetir não
-- faz nada (o template que já existe não ganha status).
-- +goose StatementBegin
CREATE FUNCTION semear_modelos_status(p_tenant uuid) RETURNS void LANGUAGE sql AS $$
    WITH fabrica (modelo, nome, grupo, cor, ordem) AS (
        VALUES
            ('Simples', 'A fazer', 'nao_iniciado', '#6b7280', 0),
            ('Simples', 'Em andamento', 'ativo', '#3b82f6', 1),
            ('Simples', 'Concluído', 'fechado', '#22c55e', 2),
            ('Kanban', 'Backlog', 'nao_iniciado', '#6b7280', 0),
            ('Kanban', 'A fazer', 'ativo', '#a855f7', 1),
            ('Kanban', 'Em andamento', 'ativo', '#3b82f6', 2),
            ('Kanban', 'Revisão', 'ativo', '#f59e0b', 3),
            ('Kanban', 'Concluído', 'fechado', '#22c55e', 4),
            ('Jurídico', 'A fazer', 'nao_iniciado', '#6b7280', 0),
            ('Jurídico', 'Em andamento', 'ativo', '#3b82f6', 1),
            ('Jurídico', 'Revisão', 'ativo', '#f59e0b', 2),
            ('Jurídico', 'Protocolado', 'ativo', '#a855f7', 3),
            ('Jurídico', 'Concluído', 'fechado', '#22c55e', 4),
            ('Atendimento', 'Novo', 'nao_iniciado', '#6b7280', 0),
            ('Atendimento', 'Em atendimento', 'ativo', '#3b82f6', 1),
            ('Atendimento', 'Aguardando cliente', 'ativo', '#f59e0b', 2),
            ('Atendimento', 'Resolvido', 'fechado', '#22c55e', 3)
    ),
    novos AS (
        INSERT INTO modelos_status (tenant_id, nome, de_fabrica)
        SELECT DISTINCT p_tenant, f.modelo, true FROM fabrica f
        ON CONFLICT (tenant_id, nome) DO NOTHING
        RETURNING id, nome
    )
    INSERT INTO status_tarefa (tenant_id, modelo_id, nome, grupo, cor, ordem)
    SELECT p_tenant, n.id, f.nome, f.grupo, f.cor, f.ordem
    FROM novos n
    JOIN fabrica f ON f.modelo = n.nome
$$;
-- +goose StatementEnd

SELECT semear_modelos_status(id) FROM tenants;

ALTER TABLE tarefas
    ADD COLUMN lista_id uuid,
    ADD COLUMN status_id uuid,
    ADD FOREIGN KEY (tenant_id, lista_id) REFERENCES listas (tenant_id, id) ON DELETE SET NULL (lista_id),
    ADD CONSTRAINT tarefas_status_fk FOREIGN KEY (tenant_id, status_id) REFERENCES status_tarefa (tenant_id, id)
        ON DELETE RESTRICT;
CREATE INDEX idx_tarefas_lista_status ON tarefas (tenant_id, lista_id, status_id);
-- Sem este, apagar um status (o RESTRICT) varreria tarefas.
CREATE INDEX idx_tarefas_status_id ON tarefas (tenant_id, status_id) WHERE status_id IS NOT NULL;

-- +goose Down
DROP INDEX idx_tarefas_status_id;
DROP INDEX idx_tarefas_lista_status;
ALTER TABLE tarefas DROP COLUMN status_id, DROP COLUMN lista_id;
DROP FUNCTION semear_modelos_status(uuid);
DROP TABLE status_tarefa;
DROP TABLE modelos_status;
DROP TABLE listas;
DROP TABLE pastas;
DROP TABLE espacos_membros;
DROP TABLE espacos;
