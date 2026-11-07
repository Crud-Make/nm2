-- Spec 055-H ("contrato e dados fixados"). Dono: tarefa. Metas do ClickNM, separadas das metas_financeiras da 0117
-- (A DEFINIR 3): pasta, meta com número sequencial por tenant, donos, alvos (número, sim/não, moeda e tarefas) e o
-- histórico das atualizações do alvo manual. O progresso é calculado na leitura. A ordem (pasta e alvo) é um inteiro
-- a partir de 0, como no contrato; a cor da meta é opcional (nula = sem cor).
-- metas_contador (decisão 003): o número sai de um upsert com trava na linha do tenant (ON CONFLICT DO UPDATE ...
-- RETURNING), nunca de max()+1; duas metas ao mesmo tempo esperam uma pela outra e não repetem o número. A meta que
-- falha na inserção desfaz o incremento junto (mesmo comando).
-- metas_alvos: o CHECK de forma amarra as colunas ao tipo. Número e moeda têm início, alvo e atual (moeda com o código
-- ISO em unidade); sim/não tem feito; tarefas tem lista_id (todas da lista) ou, nulo, as escolhidas em
-- metas_alvos_tarefas. A lista apagada deixa o alvo com lista_id nulo (vira o das escolhidas, sem nenhuma).
-- chave_idempotencia (decisão 003): o POST repetido com a mesma Idempotency-Key devolve o já criado; sem chave fica
-- NULL, e NULLs não colidem no UNIQUE.
-- importacoes_mapa: o CHECK de tipo ganha meta_pasta, meta e meta_alvo, NOT VALID e validado em seguida, sem o lock
-- exclusivo durante a varredura (sql-altertable.md:162 e :180), como na 0139.

-- +goose Up
CREATE TABLE metas_contador (
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    ultimo    int  NOT NULL CHECK (ultimo > 0),
    PRIMARY KEY (tenant_id)
);

CREATE TABLE metas_pastas (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    nome               text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 80),
    ordem              int         NOT NULL CHECK (ordem >= 0),
    chave_idempotencia uuid,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX uq_metas_pastas_chave_idempotencia ON metas_pastas (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;
CREATE INDEX idx_metas_pastas_ordem ON metas_pastas (tenant_id, ordem);

CREATE TABLE metas (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    numero             int         NOT NULL CHECK (numero > 0),
    pasta_id           uuid,
    nome               text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 120),
    descricao          text        NOT NULL DEFAULT '' CHECK (char_length(descricao) <= 2000),
    cor                text        CHECK (cor ~ '^#[0-9a-f]{6}$'),
    prazo              date,
    privada            boolean     NOT NULL DEFAULT false,
    criado_por         uuid,
    chave_idempotencia uuid,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    arquivada_em       timestamptz,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, numero),
    FOREIGN KEY (tenant_id, pasta_id) REFERENCES metas_pastas (tenant_id, id) ON DELETE SET NULL (pasta_id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por)
);
CREATE UNIQUE INDEX uq_metas_chave_idempotencia ON metas (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;
-- As metas da pasta (e o SET NULL ao apagá-la).
CREATE INDEX idx_metas_pasta ON metas (tenant_id, pasta_id) WHERE pasta_id IS NOT NULL;
-- Sem este, apagar a pessoa (o SET NULL) varreria metas.
CREATE INDEX idx_metas_criado_por ON metas (tenant_id, criado_por) WHERE criado_por IS NOT NULL;

CREATE TABLE metas_donos (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    meta_id    uuid        NOT NULL,
    usuario_id uuid        NOT NULL,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, meta_id, usuario_id),
    FOREIGN KEY (tenant_id, meta_id) REFERENCES metas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
-- A meta privada que a pessoa vê por ser dona (e o cascade ao apagar a pessoa).
CREATE INDEX idx_metas_donos_usuario ON metas_donos (tenant_id, usuario_id);

CREATE TABLE metas_alvos (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    meta_id            uuid        NOT NULL,
    nome               text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 120),
    tipo               text        NOT NULL CHECK (tipo IN ('numero', 'sim_nao', 'moeda', 'tarefas')),
    ordem              int         NOT NULL CHECK (ordem >= 0),
    inicio             numeric,
    alvo               numeric,
    atual              numeric,
    unidade            text        CHECK (char_length(unidade) <= 20),
    feito              boolean,
    lista_id           uuid,
    chave_idempotencia uuid,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    CONSTRAINT metas_alvos_forma_check CHECK (
        CASE tipo
            WHEN 'numero' THEN inicio IS NOT NULL AND alvo IS NOT NULL AND atual IS NOT NULL
                AND feito IS NULL AND lista_id IS NULL
            WHEN 'moeda' THEN inicio IS NOT NULL AND alvo IS NOT NULL AND atual IS NOT NULL
                AND unidade IS NOT NULL AND unidade ~ '^[A-Z]{3}$' AND feito IS NULL AND lista_id IS NULL
            WHEN 'sim_nao' THEN feito IS NOT NULL
                AND inicio IS NULL AND alvo IS NULL AND atual IS NULL AND unidade IS NULL AND lista_id IS NULL
            WHEN 'tarefas' THEN inicio IS NULL AND alvo IS NULL AND atual IS NULL AND unidade IS NULL AND feito IS NULL
        END),
    FOREIGN KEY (tenant_id, meta_id) REFERENCES metas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, lista_id) REFERENCES listas (tenant_id, id) ON DELETE SET NULL (lista_id)
);
CREATE UNIQUE INDEX uq_metas_alvos_chave_idempotencia ON metas_alvos (tenant_id, meta_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;
-- Os alvos da meta na ordem (e o cascade ao apagá-la).
CREATE INDEX idx_metas_alvos_meta ON metas_alvos (tenant_id, meta_id, ordem);
-- Sem este, apagar a lista (o SET NULL) varreria metas_alvos.
CREATE INDEX idx_metas_alvos_lista ON metas_alvos (tenant_id, lista_id) WHERE lista_id IS NOT NULL;

CREATE TABLE metas_alvos_tarefas (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    alvo_id   uuid        NOT NULL,
    tarefa_id uuid        NOT NULL,
    criado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, alvo_id, tarefa_id),
    FOREIGN KEY (tenant_id, alvo_id) REFERENCES metas_alvos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE
);
-- Sem este, apagar a tarefa (o cascade) varreria metas_alvos_tarefas.
CREATE INDEX idx_metas_alvos_tarefas_tarefa ON metas_alvos_tarefas (tenant_id, tarefa_id);

CREATE TABLE metas_alvos_historico (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    alvo_id            uuid        NOT NULL,
    atual              numeric,
    feito              boolean,
    nota               text        CHECK (char_length(nota) <= 1000),
    usuario_id         uuid,
    chave_idempotencia uuid,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    CHECK ((atual IS NULL) <> (feito IS NULL)),
    FOREIGN KEY (tenant_id, alvo_id) REFERENCES metas_alvos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (usuario_id)
);
CREATE UNIQUE INDEX uq_metas_alvos_historico_chave_idempotencia
    ON metas_alvos_historico (tenant_id, alvo_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL;
-- O histórico do alvo, do mais novo para o mais antigo (e o cascade ao apagá-lo).
CREATE INDEX idx_metas_alvos_historico_alvo ON metas_alvos_historico (tenant_id, alvo_id, criado_em);
-- Sem este, apagar a pessoa (o SET NULL) varreria metas_alvos_historico.
CREATE INDEX idx_metas_alvos_historico_usuario ON metas_alvos_historico (tenant_id, usuario_id)
    WHERE usuario_id IS NOT NULL;

ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo', 'meta_pasta', 'meta',
                        'meta_alvo'))
        NOT VALID;
ALTER TABLE importacoes_mapa VALIDATE CONSTRAINT importacoes_mapa_tipo_check;

-- +goose Down
-- O mapa das metas sai junto com as tabelas, para o CHECK antigo caber.
DELETE FROM importacoes_mapa WHERE tipo IN ('meta_pasta', 'meta', 'meta_alvo');
ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo'));
DROP TABLE metas_alvos_historico;
DROP TABLE metas_alvos_tarefas;
DROP TABLE metas_alvos;
DROP TABLE metas_donos;
DROP TABLE metas;
DROP TABLE metas_pastas;
DROP TABLE metas_contador;
