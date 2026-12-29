-- Spec 112 ("Dados"). Dono: módulo conhecimento. O que cada um ensinou ao Caco e o que a direção decidiu; a FAQ "Correções
-- do Caco" é montada das linhas aprovadas. autor_id nulo: par que já estava na FAQ ou que a direção pôs nela à mão.
-- pergunta_chave e resposta_chave: sha256 do texto sem acento, caixa nem pontuação.

-- +goose Up
CREATE TABLE conhecimentos_propostos (
    tenant_id         uuid        NOT NULL REFERENCES tenants (id),
    id                uuid        NOT NULL DEFAULT uuidv7(),
    pergunta          text        NOT NULL CHECK (btrim(pergunta) <> ''),
    pergunta_chave    text        NOT NULL,
    resposta_dada     text        NOT NULL DEFAULT '',
    resposta_sugerida text        NOT NULL CHECK (btrim(resposta_sugerida) <> ''),
    resposta_chave    text        NOT NULL,
    resposta          text        NOT NULL DEFAULT '',
    autor_id          uuid,
    outros_autores    uuid[]      NOT NULL DEFAULT '{}',
    mensagem_id       uuid,
    estado            text        NOT NULL DEFAULT 'proposta'
        CHECK (estado IN ('proposta', 'aprovada', 'recusada', 'substituida', 'vencida')),
    decidido_por      uuid,
    decidido_em       timestamptz,
    motivo            text        NOT NULL DEFAULT '',
    vale_ate          date,
    substituido_por   uuid,
    criado_em         timestamptz NOT NULL DEFAULT now(),
    atualizado_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    CHECK (estado <> 'aprovada' OR resposta <> ''),
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id),
    FOREIGN KEY (tenant_id, decidido_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (decidido_por),
    FOREIGN KEY (tenant_id, substituido_por) REFERENCES conhecimentos_propostos (tenant_id, id)
);
CREATE UNIQUE INDEX uq_conhecimentos_propostos_proposta ON conhecimentos_propostos (tenant_id, pergunta_chave, resposta_chave)
    WHERE estado = 'proposta';
CREATE UNIQUE INDEX uq_conhecimentos_propostos_aprovada ON conhecimentos_propostos (tenant_id, pergunta_chave)
    WHERE estado = 'aprovada';
CREATE INDEX ix_conhecimentos_propostos_estado ON conhecimentos_propostos (tenant_id, estado, atualizado_em DESC);

-- +goose Down
DROP TABLE conhecimentos_propostos;
