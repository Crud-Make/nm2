-- Spec 055-E0 ("contrato e dados fixados"). Dono: automacao. O alvo da regra e da execução passa a ser conversa ou
-- tarefa. Sem alvo_id e sem backfill: o id do alvo é conversa_id ou tarefa_id, conforme alvo_tipo (o default cobre as
-- linhas de hoje, todas de conversa). escopo: só da regra de tarefa (nó, tarefas/subtarefas e fontes); conversa
-- grava '{}'. fonte: quem causou o fato da execução; o motor de conversa grava o default.
-- Os CHECKs e a FK entram NOT VALID e são validados em seguida, como na 0135; a migration roda numa
-- transação só, então o ADD COLUMN segura o lock da tabela até o commit (tabelas pequenas).

-- +goose Up
ALTER TABLE regras_automacao
    ADD COLUMN alvo_tipo text  NOT NULL DEFAULT 'conversa',
    ADD COLUMN escopo    jsonb NOT NULL DEFAULT '{}',
    ADD CONSTRAINT regras_automacao_alvo_tipo_check CHECK (alvo_tipo IN ('conversa', 'tarefa')) NOT VALID,
    ADD CONSTRAINT regras_automacao_escopo_check CHECK (jsonb_typeof(escopo) = 'object') NOT VALID;
ALTER TABLE regras_automacao VALIDATE CONSTRAINT regras_automacao_alvo_tipo_check;
ALTER TABLE regras_automacao VALIDATE CONSTRAINT regras_automacao_escopo_check;

ALTER TABLE execucoes_automacao
    ADD COLUMN alvo_tipo text NOT NULL DEFAULT 'conversa',
    ADD COLUMN tarefa_id uuid,
    ADD COLUMN fonte     text NOT NULL DEFAULT 'sistema',
    ADD CONSTRAINT execucoes_automacao_alvo_tipo_check CHECK (alvo_tipo IN ('conversa', 'tarefa')) NOT VALID,
    ADD CONSTRAINT execucoes_automacao_alvo_check CHECK (
        (alvo_tipo = 'conversa' AND tarefa_id IS NULL)
        OR (alvo_tipo = 'tarefa' AND conversa_id IS NULL AND tarefa_id IS NOT NULL)) NOT VALID,
    ADD CONSTRAINT execucoes_automacao_tarefa_fk FOREIGN KEY (tenant_id, tarefa_id)
        REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE NOT VALID;
ALTER TABLE execucoes_automacao VALIDATE CONSTRAINT execucoes_automacao_alvo_tipo_check;
ALTER TABLE execucoes_automacao VALIDATE CONSTRAINT execucoes_automacao_alvo_check;
ALTER TABLE execucoes_automacao VALIDATE CONSTRAINT execucoes_automacao_tarefa_fk;
-- A Atividade da tarefa e o cascade ao apagar a tarefa.
CREATE INDEX idx_execucoes_automacao_tenant_id_tarefa_id_criada_em
    ON execucoes_automacao (tenant_id, tarefa_id, criada_em DESC) WHERE tarefa_id IS NOT NULL;

-- +goose Down
-- As execuções e regras de tarefa não cabem no modelo antigo, que só conhecia conversa.
DELETE FROM execucoes_automacao WHERE alvo_tipo = 'tarefa';
DELETE FROM regras_automacao WHERE alvo_tipo = 'tarefa';
DROP INDEX idx_execucoes_automacao_tenant_id_tarefa_id_criada_em;
ALTER TABLE execucoes_automacao
    DROP CONSTRAINT execucoes_automacao_tarefa_fk,
    DROP CONSTRAINT execucoes_automacao_alvo_check,
    DROP CONSTRAINT execucoes_automacao_alvo_tipo_check,
    DROP COLUMN fonte,
    DROP COLUMN tarefa_id,
    DROP COLUMN alvo_tipo;
ALTER TABLE regras_automacao
    DROP CONSTRAINT regras_automacao_escopo_check,
    DROP CONSTRAINT regras_automacao_alvo_tipo_check,
    DROP COLUMN escopo,
    DROP COLUMN alvo_tipo;
