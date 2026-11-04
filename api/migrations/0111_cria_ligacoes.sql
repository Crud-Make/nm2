-- Spec 050 ("Dados"). Dono: ligacao. Gravação de ligação enviada pela equipe, transcrição e parecer da IA.
-- midia_id é o nome do arquivo no disco (decisão 008: <MIDIA_DIR>/<tenant_id>/<midia_id>), como na 0107:
-- linha de midias exige mensagem_id, e a gravação chega por upload, sem mensagem.
-- chave_idempotencia guarda o Idempotency-Key do upload: o repetido devolve a ligação já criada.

-- +goose Up
CREATE TABLE ligacoes (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    contato_id         uuid        NOT NULL,
    midia_id           uuid        NOT NULL,
    enviado_por        uuid        NOT NULL,
    chave_idempotencia text,
    duracao_segundos   integer,
    estado             text        NOT NULL DEFAULT 'ouvindo'
                                   CHECK (estado IN ('ouvindo', 'nao_gravada', 'pronto', 'falhou')),
    motivo             text,
    transcricao        text,
    parecer            jsonb,
    modelo             text,
    tentativas         integer     NOT NULL DEFAULT 0,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, chave_idempotencia),
    CHECK (estado <> 'pronto' OR parecer IS NOT NULL),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, enviado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_ligacoes_tenant_id_contato_id_criado_em ON ligacoes (tenant_id, contato_id, criado_em DESC);

-- +goose Down
DROP TABLE ligacoes;
