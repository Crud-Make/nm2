-- Spec 038-E ("Dados"). Dono: financeiro. Benefício do INSS (administrativo) e RPV/precatório (judicial) que o escritório
-- espera receber; vem de recebimentos_previdenciarios do NM ONE (20260730_recebimentos_previdenciarios.sql).
-- Dinheiro em centavos inteiros (bigint). FKs compostas por tenant: clientes (0069), processos (0060) e usuarios (0030)
-- têm UNIQUE (tenant_id, id). Prazo e valor aguardando são calculados na leitura, nunca gravados (itens 33 e 34).
--
-- O bi lê esta tabela (benefício e marco, spec 039-D) só por SELECT, filtrando tenant_id:
--   tipo = 'administrativo' com data_deferimento (data de concessão) e status <> 'cancelado' é benefício deferido;
--   status (aguardando/pago/cancelado) e situacao_atual (texto livre) dizem onde está;
--   a pasta concluída sai por join em clientes (cliente_id, status = 'concluido');
--   o contato sai por join em clientes_contatos (tenant_id, cliente_id).
-- O índice (tenant_id, tipo, data_deferimento) cobre essa leitura do bi.

-- +goose Up
CREATE TABLE recebimentos (
    tenant_id                uuid        NOT NULL REFERENCES tenants (id),
    id                       uuid        NOT NULL DEFAULT uuidv7(),
    tipo                     text        NOT NULL CHECK (tipo IN ('administrativo', 'judicial')),
    tipo_pagamento           text        CHECK (tipo_pagamento IN ('rpv', 'precatorio')),
    cliente_id               uuid        NOT NULL,
    processo_id              uuid,
    numero_beneficio         text        CHECK (char_length(numero_beneficio) <= 60),
    tipo_beneficio           text        CHECK (char_length(tipo_beneficio) <= 200),
    data_deferimento         date,
    data_prevista_pagamento  date,
    valor_mensal_centavos    bigint      CHECK (valor_mensal_centavos >= 0),
    valor_atrasados_centavos bigint      CHECK (valor_atrasados_centavos >= 0),
    numero_processo          text        CHECK (char_length(numero_processo) <= 60),
    tribunal                 text        CHECK (char_length(tribunal) <= 200),
    vara                     text        CHECK (char_length(vara) <= 200),
    data_expedicao           date,
    data_migracao_rpv        date,
    prazo_esperado_dias      integer     NOT NULL DEFAULT 60 CHECK (prazo_esperado_dias > 0),
    valor_centavos           bigint      CHECK (valor_centavos >= 0),
    banco_responsavel        text        CHECK (char_length(banco_responsavel) <= 200),
    situacao_atual           text        CHECK (char_length(situacao_atual) <= 500),
    status                   text        NOT NULL DEFAULT 'aguardando' CHECK (status IN ('aguardando', 'pago', 'cancelado')),
    responsavel_id           uuid,
    observacoes              text        CHECK (char_length(observacoes) <= 2000),
    chave_idempotencia       text,
    criado_por               uuid,
    criado_em                timestamptz NOT NULL DEFAULT now(),
    atualizado_em            timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, processo_id) REFERENCES processos (tenant_id, id) ON DELETE SET NULL (processo_id),
    FOREIGN KEY (tenant_id, responsavel_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (responsavel_id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por)
);
-- A lista filtra por status e ordena pela data prevista (item 33); por cliente na ficha.
CREATE INDEX idx_recebimentos_status_prevista ON recebimentos (tenant_id, status, data_prevista_pagamento);
CREATE INDEX idx_recebimentos_cliente ON recebimentos (tenant_id, cliente_id);
CREATE INDEX idx_recebimentos_deferimento ON recebimentos (tenant_id, tipo, data_deferimento);
-- Sem estes, apagar processo ou usuário varreria a tabela para o SET NULL.
CREATE INDEX idx_recebimentos_processo ON recebimentos (tenant_id, processo_id);
CREATE INDEX idx_recebimentos_responsavel ON recebimentos (tenant_id, responsavel_id);
CREATE INDEX idx_recebimentos_criado_por ON recebimentos (tenant_id, criado_por);

-- +goose Down
DROP TABLE recebimentos;
