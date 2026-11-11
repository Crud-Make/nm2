-- Spec 041 ("Dados"). Dono: chat. Chat interno da equipe; nenhuma mensagem sai para cliente.
-- A RLS do NM ONE vira regra na query: toda leitura e escrita junta chat_participantes com o usuário da sessão.
-- Vínculos por FK composta (tenant_id, x): usuarios, clientes e processos têm UNIQUE (tenant_id, id) (0030, 0069, 0060).
-- par_direto: os dois ids em ordem, só na direta; o UNIQUE faz duas aberturas simultâneas darem uma conversa (item 6).
-- chat_anexos e chat_reacoes nascem aqui e ganham as rotas na 041-B.

-- +goose Up
CREATE TABLE chat_conversas (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    tipo          text        NOT NULL CHECK (tipo IN ('direta', 'grupo', 'canal')),
    nome          text        CHECK (char_length(btrim(nome)) BETWEEN 1 AND 120),
    descricao     text        CHECK (char_length(descricao) <= 2000),
    capa_midia    text,
    publico       boolean     NOT NULL DEFAULT false,
    prioridade    text        NOT NULL DEFAULT 'normal' CHECK (prioridade IN ('normal', 'importante', 'urgente')),
    cliente_id    uuid,
    processo_id   uuid,
    da_pasta      boolean     NOT NULL DEFAULT false,
    par_direto    text,
    encerra_em    timestamptz,
    arquivada_em  timestamptz,
    criado_por    uuid,
    criada_em     timestamptz NOT NULL DEFAULT now(),
    atualizada_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, par_direto),
    CHECK ((tipo = 'direta') = (par_direto IS NOT NULL)),
    CHECK (tipo = 'direta' OR nome IS NOT NULL),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE SET NULL (cliente_id),
    FOREIGN KEY (tenant_id, processo_id) REFERENCES processos (tenant_id, id) ON DELETE SET NULL (processo_id)
);
CREATE UNIQUE INDEX uq_chat_conversas_pasta ON chat_conversas (tenant_id, cliente_id) WHERE da_pasta;
CREATE INDEX idx_chat_conversas_atualizada ON chat_conversas (tenant_id, atualizada_em DESC);
-- Sem estes, apagar cliente, processo ou usuário varreria chat_conversas para o SET NULL.
CREATE INDEX idx_chat_conversas_cliente ON chat_conversas (tenant_id, cliente_id);
CREATE INDEX idx_chat_conversas_processo ON chat_conversas (tenant_id, processo_id);
CREATE INDEX idx_chat_conversas_criado_por ON chat_conversas (tenant_id, criado_por);

CREATE TABLE chat_participantes (
    tenant_id         uuid        NOT NULL REFERENCES tenants (id),
    conversa_id       uuid        NOT NULL,
    usuario_id        uuid        NOT NULL,
    admin             boolean     NOT NULL DEFAULT false,
    silenciado        boolean     NOT NULL DEFAULT false,
    ultima_leitura_em timestamptz NOT NULL DEFAULT now(),
    entrou_em         timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, conversa_id, usuario_id),
    FOREIGN KEY (tenant_id, conversa_id) REFERENCES chat_conversas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_chat_participantes_usuario ON chat_participantes (tenant_id, usuario_id);

-- UNIQUE (tenant_id, conversa_id, id) existe para a FK da resposta: só se responde mensagem da mesma conversa.
CREATE TABLE chat_mensagens (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    conversa_id   uuid        NOT NULL,
    autor_id      uuid,
    texto         text        NOT NULL DEFAULT '' CHECK (char_length(texto) <= 4000),
    tipo          text        NOT NULL DEFAULT 'texto' CHECK (tipo IN ('texto', 'arquivo', 'audio')),
    resposta_a_id uuid,
    mencionados   uuid[]      NOT NULL DEFAULT '{}',
    id_cliente    uuid,
    criada_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, conversa_id, id),
    UNIQUE (tenant_id, autor_id, id_cliente),
    CHECK (tipo <> 'texto' OR btrim(texto) <> ''),
    FOREIGN KEY (tenant_id, conversa_id) REFERENCES chat_conversas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id),
    FOREIGN KEY (tenant_id, conversa_id, resposta_a_id) REFERENCES chat_mensagens (tenant_id, conversa_id, id)
        ON DELETE SET NULL (resposta_a_id)
);
CREATE INDEX idx_chat_mensagens_conversa ON chat_mensagens (tenant_id, conversa_id, criada_em DESC, id DESC);

CREATE TABLE chat_anexos (
    tenant_id        uuid        NOT NULL REFERENCES tenants (id),
    id               uuid        NOT NULL DEFAULT uuidv7(),
    mensagem_id      uuid        NOT NULL,
    caminho          text        NOT NULL,
    nome_arquivo     text        NOT NULL,
    mime             text        NOT NULL,
    tamanho          bigint      NOT NULL CHECK (tamanho > 0),
    duracao_segundos integer     CHECK (duracao_segundos BETWEEN 0 AND 600),
    sha256           text        NOT NULL,
    criado_em        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, mensagem_id) REFERENCES chat_mensagens (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_chat_anexos_mensagem ON chat_anexos (tenant_id, mensagem_id);

CREATE TABLE chat_reacoes (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    mensagem_id uuid        NOT NULL,
    usuario_id  uuid        NOT NULL,
    emoji       text        NOT NULL CHECK (emoji IN ('👍', '❤️', '😂', '👏', '⚠️', '✅', '👀')),
    criada_em   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, mensagem_id, usuario_id, emoji),
    FOREIGN KEY (tenant_id, mensagem_id) REFERENCES chat_mensagens (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_chat_reacoes_usuario ON chat_reacoes (tenant_id, usuario_id);

-- +goose Down
DROP TABLE chat_reacoes;
DROP TABLE chat_anexos;
DROP TABLE chat_mensagens;
DROP TABLE chat_participantes;
DROP TABLE chat_conversas;
