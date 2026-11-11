-- Spec 055-J ("sprints, contrato e dados fixados"). Dono: tarefa. Uma sprint é uma lista dentro da pasta de sprints
-- (a pasta que tem sprints_config). sprints_config leva o espaco_id para o UNIQUE (tenant_id, espaco_id): ativar Sprints
-- duas vezes, mesmo ao mesmo tempo, fica com uma config e uma pasta só (ON CONFLICT DO NOTHING; quem perde lê a que
-- ficou). A FK composta para pastas garante que a pasta é do espaço e leva a config junto quando a pasta some.
-- As colunas de sprint em listas são todas nulas (lista comum) ou todas preenchidas, e só em lista com pasta; a previsão
-- travada e a hora dela andam juntas e só em lista de sprint. Uma só 'atual' por pasta e um número por pasta pelos
-- índices únicos parciais (o segundo deixa o job e "próxima" idempotentes por ON CONFLICT). O tipo de aviso
-- sprint_fechou não precisa de migration: o tipo de aviso é validado no Go (0045), não por CHECK.

-- +goose Up
CREATE TABLE sprints_config (
    tenant_id         uuid        NOT NULL REFERENCES tenants (id),
    pasta_id          uuid        NOT NULL,
    espaco_id         uuid        NOT NULL,
    duracao_semanas   smallint    NOT NULL DEFAULT 1 CHECK (duracao_semanas BETWEEN 1 AND 4),
    dia_inicio        smallint    NOT NULL DEFAULT 1 CHECK (dia_inicio BETWEEN 0 AND 6),
    modelo_nome       text        NOT NULL DEFAULT 'Sprint {N} ({INICIO} – {FIM})'
                      CHECK (char_length(btrim(modelo_nome)) BETWEEN 1 AND 80),
    medida            text        NOT NULL DEFAULT 'estimativa' CHECK (medida IN ('estimativa', 'pontos')),
    pular_nao_uteis   boolean     NOT NULL DEFAULT false,
    ao_fechar         text        NOT NULL DEFAULT 'perguntar' CHECK (ao_fechar IN ('perguntar', 'mover', 'manter')),
    painel_por_sprint boolean     NOT NULL DEFAULT false,
    criado_em         timestamptz NOT NULL DEFAULT now(),
    atualizado_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, pasta_id),
    UNIQUE (tenant_id, espaco_id),
    FOREIGN KEY (tenant_id, espaco_id, pasta_id) REFERENCES pastas (tenant_id, espaco_id, id) ON DELETE CASCADE
);

ALTER TABLE listas
    ADD COLUMN sprint_numero       int  CHECK (sprint_numero >= 1),
    ADD COLUMN sprint_inicio       date,
    ADD COLUMN sprint_fim          date,
    ADD COLUMN sprint_estado       text CHECK (sprint_estado IN ('futura', 'atual', 'fechada')),
    ADD COLUMN previsao_travada    numeric CHECK (previsao_travada >= 0),
    ADD COLUMN previsao_travada_em timestamptz,
    -- Idempotency-Key do "Criar próxima sprint": a mesma chave devolve a sprint já criada.
    ADD COLUMN sprint_chave        text,
    ADD CONSTRAINT listas_sprint_tudo_ou_nada CHECK (
        num_nulls(sprint_numero, sprint_inicio, sprint_fim, sprint_estado) IN (0, 4)
        AND (sprint_numero IS NULL OR pasta_id IS NOT NULL)),
    ADD CONSTRAINT listas_sprint_datas CHECK (sprint_inicio <= sprint_fim),
    ADD CONSTRAINT listas_previsao_travada CHECK (
        (previsao_travada IS NULL) = (previsao_travada_em IS NULL)
        AND (previsao_travada IS NULL OR sprint_numero IS NOT NULL));
CREATE UNIQUE INDEX uq_listas_sprint_atual ON listas (tenant_id, pasta_id) WHERE sprint_estado = 'atual';
CREATE UNIQUE INDEX uq_listas_sprint_numero ON listas (tenant_id, pasta_id, sprint_numero)
    WHERE sprint_numero IS NOT NULL;
CREATE UNIQUE INDEX uq_listas_sprint_chave ON listas (tenant_id, pasta_id, sprint_chave)
    WHERE sprint_chave IS NOT NULL;

-- +goose Down
DROP INDEX uq_listas_sprint_chave;
DROP INDEX uq_listas_sprint_numero;
DROP INDEX uq_listas_sprint_atual;
-- As sprints continuam como listas comuns (as tarefas ficam); só os dados de sprint somem.
ALTER TABLE listas
    DROP CONSTRAINT listas_previsao_travada,
    DROP CONSTRAINT listas_sprint_datas,
    DROP CONSTRAINT listas_sprint_tudo_ou_nada,
    DROP COLUMN sprint_chave,
    DROP COLUMN previsao_travada_em,
    DROP COLUMN previsao_travada,
    DROP COLUMN sprint_estado,
    DROP COLUMN sprint_fim,
    DROP COLUMN sprint_inicio,
    DROP COLUMN sprint_numero;
DROP TABLE sprints_config;
