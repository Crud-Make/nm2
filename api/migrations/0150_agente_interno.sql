-- Spec 057-A ("Contrato e dados fixados", Dados). Donos: chat (chat_conversas, chat_mensagens), tarefa (tarefas) e
-- orquestrador (pedidos_agente_interno, propostas_agente_interno).
-- chat_conversas: tipo agente é a conversa da pessoa com o agente da equipe, uma por pessoa (índice único parcial em
-- criado_por); nome 'Agente da equipe', então o CHECK de nome continua valendo.
-- chat_mensagens: do_agente marca a resposta do agente (autor nulo); proposta_id aponta o cartão de tarefa, sem FK
-- porque a proposta é do orquestrador.
-- tarefas: o CHECK de origem ganha agente_interno, NOT VALID e validado em seguida, como na 0142.
-- pedidos_agente_interno: auditoria da decisão 017, um por mensagem (UNIQUE (tenant_id, mensagem_id) é a
-- idempotência do job). Nunca o texto da pergunta: só ids, domínio, resultado, nomes das ferramentas e custo.
-- dominio e resultado nascem nulos e são gravados ao fechar. conversa_id e mensagem_id sem FK: são do chat.
-- propostas_agente_interno: o cartão de tarefa que só quem pediu decide. tarefa_id sem FK: a tarefa é do módulo
-- tarefa. A aberta há 7 dias vira expirada na limpeza diária (todos os tenants, índice parcial em criada_em).

-- +goose Up
ALTER TABLE chat_conversas
    DROP CONSTRAINT chat_conversas_tipo_check,
    ADD CONSTRAINT chat_conversas_tipo_check CHECK (tipo IN ('direta', 'grupo', 'canal', 'agente'));
CREATE UNIQUE INDEX uq_chat_conversas_agente ON chat_conversas (tenant_id, criado_por) WHERE tipo = 'agente';

ALTER TABLE chat_mensagens
    ADD COLUMN do_agente   boolean NOT NULL DEFAULT false,
    ADD COLUMN proposta_id uuid,
    ADD CONSTRAINT chat_mensagens_agente_sem_autor CHECK (NOT do_agente OR autor_id IS NULL);

ALTER TABLE tarefas
    DROP CONSTRAINT tarefas_origem_check,
    ADD CONSTRAINT tarefas_origem_check
        CHECK (origem IN ('pessoa', 'agente_tarefas', 'agente_processos', 'orquestrador', 'recorrencia', 'importacao',
                          'formulario', 'agente_interno'))
        NOT VALID;
ALTER TABLE tarefas VALIDATE CONSTRAINT tarefas_origem_check;

CREATE TABLE pedidos_agente_interno (
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    id             uuid        NOT NULL DEFAULT uuidv7(),
    usuario_id     uuid        NOT NULL,
    conversa_id    uuid        NOT NULL,
    mensagem_id    uuid        NOT NULL,
    dominio        text        CHECK (dominio IN ('financeiro', 'analise', 'tarefas', 'nenhum')),
    resultado      text        CHECK (resultado IN ('respondeu', 'propos', 'criou', 'fora_do_escopo', 'falhou')),
    ferramentas    text[]      NOT NULL DEFAULT '{}',
    custo_centavos integer     NOT NULL DEFAULT 0 CHECK (custo_centavos >= 0),
    criada_em      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, mensagem_id),
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
-- Sem este, apagar a pessoa (o CASCADE) varreria a tabela.
CREATE INDEX idx_pedidos_agente_interno_usuario ON pedidos_agente_interno (tenant_id, usuario_id);

CREATE TABLE propostas_agente_interno (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    id          uuid        NOT NULL DEFAULT uuidv7(),
    pedido_id   uuid        NOT NULL,
    usuario_id  uuid        NOT NULL,
    conversa_id uuid        NOT NULL,
    status      text        NOT NULL DEFAULT 'aberta' CHECK (status IN ('aberta', 'aceita', 'recusada', 'expirada')),
    rascunho    jsonb       NOT NULL CHECK (jsonb_typeof(rascunho) = 'object'),
    faltando    text[]      NOT NULL DEFAULT '{}' CHECK (faltando <@ ARRAY['descricao', 'responsavel', 'prazo']),
    tarefa_id   uuid,
    criada_em   timestamptz NOT NULL DEFAULT now(),
    decidida_em timestamptz,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, pedido_id) REFERENCES pedidos_agente_interno (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE,
    CHECK ((status = 'aberta') = (decidida_em IS NULL)),
    CHECK ((status = 'aceita') = (tarefa_id IS NOT NULL))
);
-- Os cascades de pedido e de pessoa.
CREATE INDEX idx_propostas_agente_interno_pedido ON propostas_agente_interno (tenant_id, pedido_id);
CREATE INDEX idx_propostas_agente_interno_usuario ON propostas_agente_interno (tenant_id, usuario_id);
-- A expiração diária, de todos os tenants: só as abertas.
CREATE INDEX idx_propostas_agente_interno_abertas ON propostas_agente_interno (criada_em) WHERE status = 'aberta';

-- +goose Down
DROP TABLE propostas_agente_interno;
DROP TABLE pedidos_agente_interno;

-- As vindas do agente interno voltam para pessoa, para o CHECK antigo caber (como a 0142).
UPDATE tarefas SET origem = 'pessoa' WHERE origem = 'agente_interno';
ALTER TABLE tarefas
    DROP CONSTRAINT tarefas_origem_check,
    ADD CONSTRAINT tarefas_origem_check
        CHECK (origem IN ('pessoa', 'agente_tarefas', 'agente_processos', 'orquestrador', 'recorrencia', 'importacao',
                          'formulario'));

ALTER TABLE chat_mensagens
    DROP CONSTRAINT chat_mensagens_agente_sem_autor,
    DROP COLUMN proposta_id,
    DROP COLUMN do_agente;

-- A conversa do agente some com as mensagens e participantes (CASCADE da 0081), para o CHECK antigo caber.
DELETE FROM chat_conversas WHERE tipo = 'agente';
DROP INDEX uq_chat_conversas_agente;
ALTER TABLE chat_conversas
    DROP CONSTRAINT chat_conversas_tipo_check,
    ADD CONSTRAINT chat_conversas_tipo_check CHECK (tipo IN ('direta', 'grupo', 'canal'));
