-- Spec 055-F ("contrato e dados fixados", corte F1). Dono: tarefa. Formulário público de uma lista: cada envio cria uma
-- tarefa nela (origem formulario).
-- formularios: perguntas e config em jsonb, conferidas no Go (o banco só garante o formato e o limite de 50 perguntas).
-- token: 32 bytes aleatórios em base64url sem padding (43 caracteres), gerado no Go; único entre todos os tenants,
-- porque a rota pública acha o formulário só pelo token. publicado_em nulo = despublicado, e nasce nulo. Apagar é
-- apagado_em (o token de apagado não abre). chave_idempotencia (decisão 003): o POST repetido com a mesma
-- Idempotency-Key devolve o formulário já criado; sem chave fica NULL, e NULLs não colidem no UNIQUE.
-- formularios_envios: um por envio aceito, para o limite por IP. ip_hash é o HMAC-SHA256 do tenant e do IP (32 bytes),
-- com chave derivada do segredo do servidor; o IP puro não é gravado e o envio sai depois de 24 h. A tarefa apagada
-- deixa o envio com tarefa_id nulo.
-- tarefas: o CHECK de origem ganha formulario, NOT VALID e validado em seguida, sem o lock exclusivo durante a
-- varredura (sql-altertable.md:162 e :180), como na 0138.

-- +goose Up
CREATE TABLE formularios (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    lista_id      uuid        NOT NULL,
    nome          text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 120),
    descricao     text        NOT NULL DEFAULT '' CHECK (char_length(descricao) <= 2000),
    perguntas     jsonb       NOT NULL DEFAULT '[]'
        CHECK (jsonb_typeof(perguntas) = 'array' AND jsonb_array_length(perguntas) <= 50),
    config        jsonb       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(config) = 'object'),
    token         text        NOT NULL CHECK (token ~ '^[A-Za-z0-9_-]{43}$'),
    publicado_em  timestamptz,
    criado_por    uuid,
    chave_idempotencia uuid,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    apagado_em    timestamptz,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, lista_id) REFERENCES listas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por)
);
-- A rota pública: o token sozinho, sem tenant.
CREATE UNIQUE INDEX uq_formularios_token ON formularios (token);
CREATE UNIQUE INDEX uq_formularios_chave_idempotencia ON formularios (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;
-- Os formulários da lista e o cascade ao apagar a lista.
CREATE INDEX idx_formularios_lista ON formularios (tenant_id, lista_id, criado_em);
-- Sem este, apagar a pessoa (o SET NULL) varreria formularios.
CREATE INDEX idx_formularios_criado_por ON formularios (tenant_id, criado_por) WHERE criado_por IS NOT NULL;

CREATE TABLE formularios_envios (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    formulario_id uuid        NOT NULL,
    tarefa_id     uuid,
    ip_hash       bytea       NOT NULL CHECK (octet_length(ip_hash) = 32),
    criado_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, formulario_id) REFERENCES formularios (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE SET NULL (tarefa_id)
);
-- O limite por IP na janela (e o cascade ao apagar o formulário).
CREATE INDEX idx_formularios_envios_ip ON formularios_envios (tenant_id, formulario_id, ip_hash, criado_em);
-- Sem este, apagar a tarefa (o SET NULL) varreria formularios_envios.
CREATE INDEX idx_formularios_envios_tarefa ON formularios_envios (tenant_id, tarefa_id) WHERE tarefa_id IS NOT NULL;

ALTER TABLE tarefas
    DROP CONSTRAINT tarefas_origem_check,
    ADD CONSTRAINT tarefas_origem_check
        CHECK (origem IN ('pessoa', 'agente_tarefas', 'agente_processos', 'orquestrador', 'recorrencia', 'importacao',
                          'formulario'))
        NOT VALID;
ALTER TABLE tarefas VALIDATE CONSTRAINT tarefas_origem_check;

-- +goose Down
-- As vindas de formulário voltam para pessoa, para o CHECK antigo caber (como a importacao no Down da 0138).
UPDATE tarefas SET origem = 'pessoa' WHERE origem = 'formulario';
ALTER TABLE tarefas
    DROP CONSTRAINT tarefas_origem_check,
    ADD CONSTRAINT tarefas_origem_check
        CHECK (origem IN ('pessoa', 'agente_tarefas', 'agente_processos', 'orquestrador', 'recorrencia', 'importacao'));
DROP TABLE formularios_envios;
DROP TABLE formularios;
