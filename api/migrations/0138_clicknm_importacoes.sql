-- Spec 055-K ("contrato e dados fixados"). Dono: tarefa. Importar do ClickUp: a importação (job do River em fases, com
-- cursor e progresso gravados na mesma transação dos dados) e o mapa de cada id externo para o id no NM, que torna a
-- importação idempotente: rodar de novo atualiza pelo mapa, nunca duplica.
-- token_cifrado: o token pessoal do ClickUp cifrado com plataforma/cifra (tenant como dado associado); nulo depois que
-- o gestor o apaga. Uma importação ativa por escritório: índice único parcial em estado na_fila|rodando (o segundo
-- POST falha com 23505 e vira 409). chave_idempotencia (decisão 003): o POST repetido com a mesma Idempotency-Key
-- devolve a importação já criada; sem chave fica NULL, e NULLs não colidem no UNIQUE.
-- O mapa não tem FK para o id interno (aponta para tabelas diferentes conforme o tipo); a query de importar confere
-- se a linha ainda existe e recria quando foi apagada no NM.
-- tarefas: o CHECK de origem ganha importacao, NOT VALID e validado em seguida, sem o lock exclusivo durante a
-- varredura (sql-altertable.md:162 e :180), como na 0135.

-- +goose Up
CREATE TABLE importacoes (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    fonte              text        NOT NULL CHECK (fonte IN ('clickup')),
    workspace_id       text        NOT NULL CHECK (btrim(workspace_id) <> ''),
    workspace_nome     text        NOT NULL,
    token_cifrado      bytea,
    estado             text        NOT NULL DEFAULT 'na_fila' CHECK (estado IN ('na_fila', 'rodando', 'concluida', 'falhou')),
    motivo             text        CHECK (btrim(motivo) <> ''),
    cursor             jsonb,
    progresso          jsonb       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(progresso) = 'object'),
    relatorio          jsonb,
    criada_por         uuid,
    chave_idempotencia uuid,
    iniciada_em        timestamptz,
    concluida_em       timestamptz,
    criada_em          timestamptz NOT NULL DEFAULT now(),
    atualizada_em      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    CHECK (motivo IS NULL OR estado = 'falhou'),
    CHECK ((estado = 'concluida') = (concluida_em IS NOT NULL)),
    FOREIGN KEY (tenant_id, criada_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criada_por)
);
-- Uma ativa por escritório.
CREATE UNIQUE INDEX uq_importacoes_ativa ON importacoes (tenant_id) WHERE estado IN ('na_fila', 'rodando');
CREATE UNIQUE INDEX uq_importacoes_chave_idempotencia ON importacoes (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;
-- GET /importacoes: as do escritório, mais nova primeiro.
CREATE INDEX idx_importacoes_criada ON importacoes (tenant_id, criada_em DESC);

CREATE TABLE importacoes_mapa (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    fonte         text        NOT NULL CHECK (fonte IN ('clickup')),
    tipo          text        NOT NULL CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag',
                                                       'tarefa', 'checklist', 'item_checklist', 'comentario', 'anexo',
                                                       'tipo_tarefa')),
    id_externo    text        NOT NULL CHECK (id_externo <> ''),
    id_interno    uuid        NOT NULL,
    importacao_id uuid        NOT NULL,
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, fonte, tipo, id_externo),
    FOREIGN KEY (tenant_id, importacao_id) REFERENCES importacoes (tenant_id, id)
);

ALTER TABLE tarefas
    DROP CONSTRAINT tarefas_origem_check,
    ADD CONSTRAINT tarefas_origem_check
        CHECK (origem IN ('pessoa', 'agente_tarefas', 'agente_processos', 'orquestrador', 'recorrencia', 'importacao'))
        NOT VALID;
ALTER TABLE tarefas VALIDATE CONSTRAINT tarefas_origem_check;

-- +goose Down
-- As importadas voltam para pessoa, para o CHECK antigo caber (como a recorrencia no Down da 0135).
UPDATE tarefas SET origem = 'pessoa' WHERE origem = 'importacao';
ALTER TABLE tarefas
    DROP CONSTRAINT tarefas_origem_check,
    ADD CONSTRAINT tarefas_origem_check
        CHECK (origem IN ('pessoa', 'agente_tarefas', 'agente_processos', 'orquestrador', 'recorrencia'));
DROP TABLE importacoes_mapa;
DROP TABLE importacoes;
