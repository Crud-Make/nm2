-- Spec 063 ("Dados"). Dono: orquestrador. A proposta do agente interno passa a ter tipo ("tarefa.criar" ou
-- "<dominio>.<acao>") e resumo (o que o cartão mostra); o pedido aceita os quatro domínios novos.

-- +goose Up
ALTER TABLE propostas_agente_interno
    ADD COLUMN tipo   text NOT NULL DEFAULT 'tarefa.criar' CHECK (char_length(tipo) BETWEEN 1 AND 60),
    ADD COLUMN resumo text NOT NULL DEFAULT '' CHECK (char_length(resumo) <= 2000),
    -- A ação aceita não cria tarefa: tarefa_id só na tarefa.criar aceita.
    DROP CONSTRAINT propostas_agente_interno_check1,
    ADD CONSTRAINT propostas_agente_interno_check1
        CHECK ((status = 'aceita' AND tipo = 'tarefa.criar') = (tarefa_id IS NOT NULL));

ALTER TABLE pedidos_agente_interno
    DROP CONSTRAINT pedidos_agente_interno_dominio_check,
    ADD CONSTRAINT pedidos_agente_interno_dominio_check
        CHECK (dominio IN ('financeiro', 'analise', 'tarefas', 'agenda', 'processos', 'comercial', 'atendimento',
                           'nenhum'))
        NOT VALID;
ALTER TABLE pedidos_agente_interno VALIDATE CONSTRAINT pedidos_agente_interno_dominio_check;

-- +goose Down
-- As propostas de ação saem; os pedidos dos domínios novos ficam sem domínio, para o CHECK antigo caber.
DELETE FROM propostas_agente_interno WHERE tipo <> 'tarefa.criar';
UPDATE pedidos_agente_interno SET dominio = NULL
WHERE dominio IN ('agenda', 'processos', 'comercial', 'atendimento');
ALTER TABLE pedidos_agente_interno
    DROP CONSTRAINT pedidos_agente_interno_dominio_check,
    ADD CONSTRAINT pedidos_agente_interno_dominio_check
        CHECK (dominio IN ('financeiro', 'analise', 'tarefas', 'nenhum'));
ALTER TABLE propostas_agente_interno
    DROP CONSTRAINT propostas_agente_interno_check1,
    ADD CONSTRAINT propostas_agente_interno_check1 CHECK ((status = 'aceita') = (tarefa_id IS NOT NULL)),
    DROP COLUMN resumo,
    DROP COLUMN tipo;
