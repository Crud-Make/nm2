-- Spec 039-B ("Dados"). Dono: bi.
-- fatos_conversa: o que o job le-conversas entendeu de uma mensagem de entrada; lista fechada de 10 tipos (NM ONE,
-- 20260901000002_fatos_conversa.sql). Uma mensagem dá no máximo um fato por tipo: é o que torna reler seguro.
-- O fato sai de 'novo' pelo job, sem usuário (item 7): aplicado_por fica NULL nesse caminho.
-- bi_mensagens_lidas: a marca de leitura é do bi, não um ALTER em mensagens (dono: conversa).
-- contatos tem UNIQUE (tenant_id, id) (0041); mensagens não, por isso o vínculo dela é pelo id.

-- +goose Up
CREATE TABLE fatos_conversa (
    tenant_id    uuid        NOT NULL REFERENCES tenants (id),
    id           uuid        NOT NULL DEFAULT uuidv7(),
    contato_id   uuid        NOT NULL,
    mensagem_id  uuid        NOT NULL REFERENCES mensagens (id) ON DELETE CASCADE,
    tipo         text        NOT NULL CHECK (tipo IN (
                     'assunto_procurado', 'pagamento_prometido', 'pagamento_informado', 'comprovante',
                     'documento_recebido', 'proposta_aceita', 'proposta_recusada', 'reuniao_pedida',
                     'duvida_andamento', 'reclamacao')),
    resumo       text        NOT NULL CHECK (char_length(btrim(resumo)) BETWEEN 1 AND 300),
    dados        jsonb       NOT NULL DEFAULT '{}',
    confianca    text        NOT NULL DEFAULT 'media' CHECK (confianca IN ('alta', 'media', 'baixa')),
    situacao     text        NOT NULL DEFAULT 'novo' CHECK (situacao IN ('novo', 'aplicado', 'descartado')),
    aplicado_em  timestamptz,
    aplicado_por uuid,
    ocorreu_em   timestamptz NOT NULL,
    criado_em    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, mensagem_id, tipo),
    CHECK ((situacao = 'novo') = (aplicado_em IS NULL)),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, aplicado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (aplicado_por)
);
CREATE INDEX idx_fatos_conversa_tenant_id_tipo_ocorreu_em ON fatos_conversa (tenant_id, tipo, ocorreu_em DESC);
CREATE INDEX idx_fatos_conversa_tenant_id_contato_id_ocorreu_em ON fatos_conversa (tenant_id, contato_id, ocorreu_em DESC);
CREATE INDEX idx_fatos_conversa_mensagem_id ON fatos_conversa (mensagem_id);

CREATE TABLE bi_mensagens_lidas (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    mensagem_id uuid        NOT NULL REFERENCES mensagens (id) ON DELETE CASCADE,
    lida_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, mensagem_id)
);
CREATE INDEX idx_bi_mensagens_lidas_mensagem_id ON bi_mensagens_lidas (mensagem_id);

-- +goose Down
DROP TABLE bi_mensagens_lidas;
DROP TABLE fatos_conversa;
