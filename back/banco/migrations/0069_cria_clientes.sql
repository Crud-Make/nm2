-- Spec 031-A ("Dados"). Dono: controladoria. A pasta do cliente e a ligação com os contatos (0..n, decisão 19).
-- Excluir pasta arquiva (decisão 12): a lista só lê arquivado_em IS NULL, por isso os índices são parciais.
-- O processo continua ligado ao contato (spec 026); a pasta chega aos processos por clientes_contatos.

-- +goose Up
CREATE TABLE clientes (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    nome               text        NOT NULL CHECK (btrim(nome) <> ''),
    cpf_cnpj           text,
    nascimento         date,
    telefone           text,
    email              text,
    rg                 text,
    estado_civil       text,
    profissao          text,
    endereco           text,
    cep                text,
    area               text        CHECK (area IN ('civel', 'criminal', 'trabalhista', 'previdenciario',
                                                   'administrativo', 'consultoria_juridica')),
    status             text        NOT NULL DEFAULT 'falta_documento'
        CHECK (status IN ('falta_documento', 'em_andamento', 'pronto_para_protocolo', 'feito_protocolo',
                          'concluido', 'acompanhar')),
    advogado_id        uuid,
    estagiario_id      uuid,
    numero_contrato    text,
    palavras_chave     text,
    titulo             text,
    descricao          text,
    prazo_estimado     date,
    urgencia           text        NOT NULL DEFAULT 'normal'
        CHECK (urgencia IN ('sem_pressa', 'normal', 'alta', 'urgente')),
    chave_idempotencia text,
    arquivado_em       timestamptz,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, advogado_id) REFERENCES usuarios (tenant_id, id),
    FOREIGN KEY (tenant_id, estagiario_id) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_clientes_tenant_id_nome ON clientes (tenant_id, nome, id) WHERE arquivado_em IS NULL;
CREATE INDEX idx_clientes_tenant_id_status ON clientes (tenant_id, status) WHERE arquivado_em IS NULL;
CREATE INDEX idx_clientes_tenant_id_advogado_id ON clientes (tenant_id, advogado_id) WHERE arquivado_em IS NULL;
-- Criar pasta com o mesmo Idempotency-Key devolve a mesma pasta (cenário 43).
CREATE UNIQUE INDEX idx_clientes_tenant_id_chave_idempotencia ON clientes (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;

-- Um contato fica em no máximo uma pasta.
CREATE TABLE clientes_contatos (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    cliente_id uuid        NOT NULL,
    contato_id uuid        NOT NULL,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, cliente_id, contato_id),
    UNIQUE (tenant_id, contato_id),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id)
);

-- +goose Down
DROP TABLE clientes_contatos;
DROP TABLE clientes;
