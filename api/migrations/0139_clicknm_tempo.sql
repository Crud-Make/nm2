-- Spec 055-G ("contrato e dados fixados"). Dono: tarefa. Controle de tempo: o cronômetro e o lançamento manual
-- (tempo_lancamentos), a estimativa por responsável (tarefas_estimativas) e o tipo tempo no mapa da importação (055-K).
-- Cronômetro ativo = fim nulo (e duracao_seg nula): um por pessoa no escritório, pelo índice único parcial; iniciar
-- outro para o anterior na mesma transação. O CHECK (fim IS NULL) = (duracao_seg IS NULL) amarra os dois.
-- chave_idempotencia (decisão 003): o POST repetido com a mesma Idempotency-Key na mesma tarefa devolve o já lançado;
-- sem chave fica NULL, e NULLs não colidem no UNIQUE. Cada tag (1 a 40) é conferida no Go; o banco limita a 10.
-- importacoes_mapa: o CHECK de tipo ganha tempo, NOT VALID e validado em seguida, sem o lock exclusivo durante a
-- varredura (sql-altertable.md:162 e :180), como na 0138.

-- +goose Up
CREATE TABLE tempo_lancamentos (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    tarefa_id          uuid        NOT NULL,
    usuario_id         uuid        NOT NULL,
    inicio             timestamptz NOT NULL,
    fim                timestamptz,
    duracao_seg        int         CHECK (duracao_seg BETWEEN 60 AND 86400),
    faturavel          boolean     NOT NULL DEFAULT false,
    notas              text        CHECK (char_length(notas) <= 1000),
    tags               text[]      NOT NULL DEFAULT '{}' CHECK (cardinality(tags) <= 10),
    origem             text        NOT NULL DEFAULT 'pessoa' CHECK (origem IN ('pessoa', 'importacao')),
    criado_por         uuid,
    chave_idempotencia uuid,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, tarefa_id, chave_idempotencia),
    CHECK (fim IS NULL OR fim > inicio),
    CHECK ((fim IS NULL) = (duracao_seg IS NULL)),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por)
);
-- Um cronômetro ativo por pessoa no escritório.
CREATE UNIQUE INDEX uq_tempo_lancamentos_ativo ON tempo_lancamentos (tenant_id, usuario_id) WHERE fim IS NULL;
-- Lançamentos e totais da tarefa (e o cascade ao apagá-la).
CREATE INDEX idx_tempo_lancamentos_tarefa ON tempo_lancamentos (tenant_id, tarefa_id);
-- Folha da pessoa na semana (e o cascade ao apagar a pessoa).
CREATE INDEX idx_tempo_lancamentos_usuario_inicio ON tempo_lancamentos (tenant_id, usuario_id, inicio);

CREATE TABLE tarefas_estimativas (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    tarefa_id  uuid        NOT NULL,
    usuario_id uuid        NOT NULL,
    minutos    int         NOT NULL CHECK (minutos BETWEEN 1 AND 100000),
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, tarefa_id, usuario_id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
-- Sem este, apagar a pessoa (o cascade) varreria tarefas_estimativas.
CREATE INDEX idx_tarefas_estimativas_usuario ON tarefas_estimativas (tenant_id, usuario_id);

ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo'))
        NOT VALID;
ALTER TABLE importacoes_mapa VALIDATE CONSTRAINT importacoes_mapa_tipo_check;

-- +goose Down
-- O mapa do tempo sai junto com os lançamentos, para o CHECK antigo caber.
DELETE FROM importacoes_mapa WHERE tipo = 'tempo';
ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa'));
DROP TABLE tarefas_estimativas;
DROP TABLE tempo_lancamentos;
