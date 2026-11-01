-- Spec 037-B ("Dados"). Dono: marketing.
-- Publicado só com a conferência registrada (cenários 13 e 14): o CHECK barra o INSERT/UPDATE direto no banco.
-- Quem confere não é quem criou, salvo admin (cenário 16): a regra fica no caso de uso, o papel não está aqui.
-- chave_idempotencia é o Idempotency-Key de quem anotou (cenário 21); sem chave fica NULL e NULLs não colidem.

-- +goose Up
CREATE TABLE conteudos_marketing (
    tenant_id              uuid        NOT NULL REFERENCES tenants (id),
    id                     uuid        NOT NULL DEFAULT uuidv7(),
    titulo                 text        NOT NULL CHECK (char_length(btrim(titulo)) BETWEEN 1 AND 200),
    tema                   text        CHECK (char_length(tema) <= 200),
    canal                  text        NOT NULL DEFAULT 'instagram'
                           CHECK (canal IN ('instagram', 'facebook', 'youtube', 'tiktok', 'site', 'whatsapp', 'outro')),
    formato                text        NOT NULL DEFAULT 'post'
                           CHECK (formato IN ('post', 'reels', 'story', 'video', 'artigo', 'carrossel', 'outro')),
    situacao               text        NOT NULL DEFAULT 'ideia'
                           CHECK (situacao IN ('ideia', 'em_producao', 'aguardando_revisao', 'publicado', 'arquivado')),
    publicado_em           date,
    link                   text        CHECK (link ~ '^https?://' AND char_length(link) <= 500),
    roteiro                text        CHECK (char_length(roteiro) <= 4000),
    fonte_nome             text        CHECK (char_length(fonte_nome) <= 120),
    conferido_por          uuid,
    conferido_em           timestamptz,
    observacao_conferencia text        CHECK (char_length(observacao_conferencia) <= 500),
    chave_idempotencia     uuid,
    criado_por             uuid,
    criado_em              timestamptz NOT NULL DEFAULT now(),
    atualizado_em          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, chave_idempotencia),
    CHECK (situacao <> 'publicado' OR (conferido_em IS NOT NULL AND conferido_por IS NOT NULL)),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por),
    FOREIGN KEY (tenant_id, conferido_por) REFERENCES usuarios (tenant_id, id) ON DELETE RESTRICT
);
CREATE INDEX idx_conteudos_marketing_situacao ON conteudos_marketing (tenant_id, situacao, criado_em DESC);
-- Sem estes, apagar usuário varreria a tabela para o SET NULL e o RESTRICT.
CREATE INDEX idx_conteudos_marketing_criado_por ON conteudos_marketing (tenant_id, criado_por);
CREATE INDEX idx_conteudos_marketing_conferido_por ON conteudos_marketing (tenant_id, conferido_por);

-- +goose Down
DROP TABLE conteudos_marketing;
