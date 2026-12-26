-- Spec 094 ("Dados", "Chave liga/desliga"). Chave da consulta estruturada do Caco por escritório (dono: caco), começa
-- desligada; e o domínio registros no pedido do agente da equipe (dono: orquestrador).
-- A lista do CHECK é a da 0198 mais os domínios que o orquestrador já grava hoje e a 0198 não tinha (controladoria,
-- leis, jurisprudencia: interno.go:43-45, interno_classificar.go:60, cmd/nm/explicar_documento.go:135) e registros.

-- +goose Up
ALTER TABLE caco_config ADD COLUMN IF NOT EXISTS consulta_estruturada boolean NOT NULL DEFAULT false;

ALTER TABLE pedidos_agente_interno
    DROP CONSTRAINT IF EXISTS pedidos_agente_interno_dominio_check,
    ADD CONSTRAINT pedidos_agente_interno_dominio_check
        CHECK (dominio IN ('financeiro', 'analise', 'tarefas', 'agenda', 'processos', 'comercial', 'atendimento',
                           'ensino', 'acervo', 'email', 'controladoria', 'leis', 'jurisprudencia', 'registros',
                           'nenhum'))
        NOT VALID;
ALTER TABLE pedidos_agente_interno VALIDATE CONSTRAINT pedidos_agente_interno_dominio_check;

-- +goose Down
-- Nada a desfazer (decisão 034; rules/banco.md, só para frente): a chave fica e desligá-la é o rollback; voltar o
-- CHECK quebraria pedidos já gravados com registros, controladoria, leis ou jurisprudencia.
SELECT 1;
