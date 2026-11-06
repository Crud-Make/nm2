-- Spec 055-D ("contrato e dados fixados"). Dono: tarefa. Visualizações do ClickNM (Lista e Quadro): presas a um
-- espaço, a uma pasta, a uma lista ou ao escritório (os três donos nulos). A config (filtros, agrupar, ordenar,
-- colunas, cartão) é JSON validado no back; a consulta das tarefas é montada em Go (decisão 025).
-- Uma padrão por dono: índice único parcial com os três donos e NULLS NOT DISTINCT (o escritório tem os três nulos;
-- indexes-unique.md:15), que separa também o tipo de dono. "Minhas tarefas" (minhas) é do escritório e uma por
-- usuário. chave_idempotencia (decisão 003): o POST repetido com a mesma Idempotency-Key devolve a já criada; as
-- padrões da lista usam uma chave tirada do id da lista, para criar sem corrida (ON CONFLICT).
-- status_tarefa ganha o limite de tarefas em andamento (item 23): coluna nula sem default, sem reescrever a tabela.

-- +goose Up
CREATE TABLE visualizacoes (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    tipo               text        NOT NULL CHECK (tipo IN ('lista', 'quadro')),
    nome               text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 60),
    espaco_id          uuid,
    pasta_id           uuid,
    lista_id           uuid,
    config             jsonb       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(config) = 'object'),
    privada            boolean     NOT NULL DEFAULT false,
    protegida          boolean     NOT NULL DEFAULT false,
    fixada             boolean     NOT NULL DEFAULT false,
    padrao             boolean     NOT NULL DEFAULT false,
    salvar_sozinho     boolean     NOT NULL DEFAULT false,
    minhas             boolean     NOT NULL DEFAULT false,
    criada_por         uuid,
    ordem              text        COLLATE "C" CHECK (ordem <> ''),
    chave_idempotencia uuid,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    CHECK (num_nonnulls(espaco_id, pasta_id, lista_id) <= 1),
    -- "Minhas tarefas" é a visualização do escritório.
    CHECK (NOT minhas OR num_nonnulls(espaco_id, pasta_id, lista_id) = 0),
    FOREIGN KEY (tenant_id, espaco_id) REFERENCES espacos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, pasta_id) REFERENCES pastas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, lista_id) REFERENCES listas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, criada_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criada_por)
);
-- As visualizações de cada nó (a barra) e o cascade de cada dono.
CREATE INDEX idx_visualizacoes_espaco ON visualizacoes (tenant_id, espaco_id) WHERE espaco_id IS NOT NULL;
CREATE INDEX idx_visualizacoes_pasta ON visualizacoes (tenant_id, pasta_id) WHERE pasta_id IS NOT NULL;
CREATE INDEX idx_visualizacoes_lista ON visualizacoes (tenant_id, lista_id) WHERE lista_id IS NOT NULL;
-- As do escritório ("Todas as tarefas").
CREATE INDEX idx_visualizacoes_escritorio ON visualizacoes (tenant_id)
    WHERE espaco_id IS NULL AND pasta_id IS NULL AND lista_id IS NULL;
-- O SET NULL ao apagar o usuário.
CREATE INDEX idx_visualizacoes_criada_por ON visualizacoes (tenant_id, criada_por) WHERE criada_por IS NOT NULL;
CREATE UNIQUE INDEX uq_visualizacoes_padrao ON visualizacoes (tenant_id, espaco_id, pasta_id, lista_id)
    NULLS NOT DISTINCT WHERE padrao;
CREATE UNIQUE INDEX uq_visualizacoes_minhas ON visualizacoes (tenant_id, criada_por) WHERE minhas;
CREATE UNIQUE INDEX idx_visualizacoes_chave_idempotencia ON visualizacoes (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;

ALTER TABLE status_tarefa ADD COLUMN limite_andamento integer CHECK (limite_andamento BETWEEN 1 AND 999);

-- +goose Down
ALTER TABLE status_tarefa DROP COLUMN limite_andamento;
DROP TABLE visualizacoes;
