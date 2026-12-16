-- O pedido do agente da equipe aceita o domínio email (caixa do Gmail ao vivo).

-- +goose Up
ALTER TABLE pedidos_agente_interno
    DROP CONSTRAINT pedidos_agente_interno_dominio_check,
    ADD CONSTRAINT pedidos_agente_interno_dominio_check
        CHECK (dominio IN ('financeiro', 'analise', 'tarefas', 'agenda', 'processos', 'comercial', 'atendimento',
                           'ensino', 'acervo', 'email', 'nenhum'))
        NOT VALID;
ALTER TABLE pedidos_agente_interno VALIDATE CONSTRAINT pedidos_agente_interno_dominio_check;

-- +goose Down
ALTER TABLE pedidos_agente_interno
    DROP CONSTRAINT pedidos_agente_interno_dominio_check,
    ADD CONSTRAINT pedidos_agente_interno_dominio_check
        CHECK (dominio IN ('financeiro', 'analise', 'tarefas', 'agenda', 'processos', 'comercial', 'atendimento',
                           'ensino', 'acervo', 'nenhum'))
        NOT VALID;
