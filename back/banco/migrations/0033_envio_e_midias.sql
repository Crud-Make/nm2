-- Dono: módulo conversa (mensagens), midia (midias), whatsapp e instagram (token de envio). Spec 005 e decisão 008.
-- Colunas novas e nulas: o ALTER não reescreve as tabelas.

-- +goose Up
-- A enviada nasce sem o id da Meta (status enviando); o UNIQUE (tenant_id, canal, id_externo) aceita vários nulos.
ALTER TABLE mensagens
    ALTER COLUMN id_externo DROP NOT NULL,
    ADD COLUMN chave_idempotencia uuid,
    ADD COLUMN erro_motivo        text;

-- O token de acesso da Meta para enviar; só cifrado (plataforma/cifra, tenant como dado associado).
ALTER TABLE canais_whatsapp ADD COLUMN token_cifrado bytea;
ALTER TABLE canais_instagram ADD COLUMN token_cifrado bytea;

-- Uma mídia por mensagem. O arquivo fica em <MIDIA_DIR>/<tenant_id>/<id> (decisão 008): o caminho não é guardado.
-- Enquanto baixa da Meta, tamanho e sha256 ainda não existem; id_meta é o media id (WhatsApp) ou a URL (Instagram).
CREATE TABLE midias (
    id           uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id    uuid        NOT NULL REFERENCES tenants (id),
    mensagem_id  uuid        NOT NULL REFERENCES mensagens (id),
    mime         text        NOT NULL,
    tamanho      bigint,
    nome_arquivo text,
    legenda      text        NOT NULL DEFAULT '',
    voz          boolean     NOT NULL DEFAULT false,
    sha256       text,
    id_meta      text,
    estado       text        NOT NULL CHECK (estado IN ('baixando', 'disponivel', 'indisponivel')),
    tentativas   integer     NOT NULL DEFAULT 0,
    criada_em    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, mensagem_id),
    CHECK (estado <> 'disponivel' OR (tamanho IS NOT NULL AND sha256 IS NOT NULL)),
    CHECK (estado <> 'baixando' OR id_meta IS NOT NULL)
);
CREATE INDEX idx_midias_tenant_id_criada_em_baixando ON midias (tenant_id, criada_em) WHERE estado = 'baixando';
