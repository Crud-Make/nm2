-- Spec 055-C ("contrato e dados fixados"). Dono: tarefa. Campos personalizados do ClickNM: o campo é do espaço, da
-- pasta, da lista ou do escritório (os três donos nulos), vale no nó e abaixo dele, e o "Adicionar existente" o põe
-- numa lista (campos_listas). O valor de cada tarefa é JSON conferido no back por tipo; a votação guarda quem votou.
-- Lixeira: apagado_em (Restaurar zera); o campo na lixeira guarda os valores. O nome é único por dono sem diferenciar
-- maiúscula, só entre os não apagados; o campo do escritório não tem dono, por isso o índice trata os nulos como
-- iguais (NULLS NOT DISTINCT, indexes-unique.md:15). chave_idempotencia (decisão 003): o POST repetido com a mesma
-- Idempotency-Key devolve o campo já criado (como espacos, 0125). Tudo com tenant_id primeiro e FK composta; tabelas novas, sem
-- tocar nas que existem.

-- +goose Up
CREATE TABLE campos (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    nome          text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 100),
    tipo          text        NOT NULL CHECK (tipo IN ('texto', 'texto_longo', 'numero', 'moeda', 'data',
                                                       'lista_suspensa', 'etiquetas', 'caixa', 'email', 'telefone',
                                                       'url', 'pessoas', 'arquivos', 'avaliacao', 'progresso', 'local',
                                                       'formula', 'relacao', 'votacao')),
    config        jsonb       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(config) = 'object'),
    descricao     text        CHECK (char_length(descricao) <= 500),
    obrigatorio   boolean     NOT NULL DEFAULT false,
    espaco_id     uuid,
    pasta_id      uuid,
    lista_id      uuid,
    ordem         text        COLLATE "C" CHECK (ordem <> ''),
    apagado_em    timestamptz,
    criado_por    uuid,
    chave_idempotencia uuid,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    CHECK (num_nonnulls(espaco_id, pasta_id, lista_id) <= 1),
    FOREIGN KEY (tenant_id, espaco_id) REFERENCES espacos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, pasta_id) REFERENCES pastas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, lista_id) REFERENCES listas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por)
);
-- Campos de cada nível (os em vigor numa lista) e o cascade de cada dono.
CREATE INDEX idx_campos_espaco ON campos (tenant_id, espaco_id) WHERE espaco_id IS NOT NULL;
CREATE INDEX idx_campos_pasta ON campos (tenant_id, pasta_id) WHERE pasta_id IS NOT NULL;
CREATE INDEX idx_campos_lista ON campos (tenant_id, lista_id) WHERE lista_id IS NOT NULL;
CREATE UNIQUE INDEX uq_campos_nome ON campos (tenant_id, (coalesce(espaco_id, pasta_id, lista_id)), lower(nome))
    NULLS NOT DISTINCT WHERE apagado_em IS NULL;
CREATE UNIQUE INDEX idx_campos_chave_idempotencia ON campos (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;

CREATE TABLE campos_listas (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    campo_id  uuid        NOT NULL,
    lista_id  uuid        NOT NULL,
    ordem     text        COLLATE "C" CHECK (ordem <> ''),
    criado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, campo_id, lista_id),
    FOREIGN KEY (tenant_id, campo_id) REFERENCES campos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, lista_id) REFERENCES listas (tenant_id, id) ON DELETE CASCADE
);
-- Os acrescentados a uma lista (campos em vigor) e o cascade da lista.
CREATE INDEX idx_campos_listas_lista ON campos_listas (tenant_id, lista_id);

CREATE TABLE tarefas_campos_valores (
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    tarefa_id      uuid        NOT NULL,
    campo_id       uuid        NOT NULL,
    valor          jsonb       NOT NULL,
    atualizado_por uuid,
    atualizado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, tarefa_id, campo_id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, campo_id) REFERENCES campos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, atualizado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (atualizado_por)
);
-- Contar os valores do campo (apagar), limpar a opção removida e o cascade do campo.
CREATE INDEX idx_tarefas_campos_valores_campo ON tarefas_campos_valores (tenant_id, campo_id);

CREATE TABLE campos_votos (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    campo_id   uuid        NOT NULL,
    tarefa_id  uuid        NOT NULL,
    usuario_id uuid        NOT NULL,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, campo_id, tarefa_id, usuario_id),
    FOREIGN KEY (tenant_id, campo_id) REFERENCES campos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
-- Os votos da tarefa (ficha) e o cascade dela.
CREATE INDEX idx_campos_votos_tarefa ON campos_votos (tenant_id, tarefa_id);

-- +goose Down
DROP TABLE campos_votos;
DROP TABLE tarefas_campos_valores;
DROP TABLE campos_listas;
DROP TABLE campos;
