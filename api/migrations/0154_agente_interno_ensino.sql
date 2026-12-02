-- Spec 064: o pedido do agente da equipe aceita o domínio ensino (ensinar o manual do atendimento).

-- +goose Up
ALTER TABLE pedidos_agente_interno
    DROP CONSTRAINT pedidos_agente_interno_dominio_check,
    ADD CONSTRAINT pedidos_agente_interno_dominio_check
        CHECK (dominio IN ('financeiro', 'analise', 'tarefas', 'agenda', 'processos', 'comercial', 'atendimento',
                           'ensino', 'nenhum'))
        NOT VALID;
ALTER TABLE pedidos_agente_interno VALIDATE CONSTRAINT pedidos_agente_interno_dominio_check;

-- +goose Down
ALTER TABLE pedidos_agente_interno
    DROP CONSTRAINT pedidos_agente_interno_dominio_check,
    ADD CONSTRAINT pedidos_agente_interno_dominio_check
        CHECK (dominio IN ('financeiro', 'analise', 'tarefas', 'agenda', 'processos', 'comercial', 'atendimento',
                           'nenhum'))
        NOT VALID;
