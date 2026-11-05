-- Spec 038-D ("Dados"). Dono: financeiro. Comprovantes lidos das imagens recebidas, "a confirmar" até uma pessoa
-- decidir (a IA nunca dá baixa, item 24), e a marca de imagem já lida. Vêm de pagamentos_a_confirmar e de
-- lead_messages.imagem_analisada do NM ONE. mensagens não tem UNIQUE (tenant_id, id): o vínculo dela é pelo id (0088);
-- contatos (0041), midias (0116), parcelas_honorario (0079) e usuarios (0030) vão por FK composta.

-- +goose Up
CREATE TABLE comprovantes (
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    id             uuid        NOT NULL DEFAULT uuidv7(),
    contato_id     uuid        NOT NULL,
    mensagem_id    uuid        NOT NULL REFERENCES mensagens (id),
    valor_centavos bigint      CHECK (valor_centavos > 0),
    pago_em        date,
    banco          text        CHECK (char_length(banco) <= 200),
    pagador        text        CHECK (char_length(pagador) <= 200),
    midia_id       uuid,
    parcela_id     uuid,
    motivo         text        CHECK (char_length(motivo) <= 500),
    confianca      text        NOT NULL CHECK (confianca IN ('alta', 'media', 'baixa')),
    situacao       text        NOT NULL DEFAULT 'novo' CHECK (situacao IN ('novo', 'confirmado', 'descartado')),
    decidido_por   uuid,
    decidido_em    timestamptz,
    recebido_em    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, mensagem_id),
    CHECK ((situacao = 'novo') = (decidido_em IS NULL)),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    FOREIGN KEY (tenant_id, midia_id) REFERENCES midias (tenant_id, id) ON DELETE SET NULL (midia_id),
    FOREIGN KEY (tenant_id, parcela_id) REFERENCES parcelas_honorario (tenant_id, id) ON DELETE SET NULL (parcela_id),
    FOREIGN KEY (tenant_id, decidido_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (decidido_por)
);
-- A lista "a confirmar" (item 25): só os novos, do mais recente.
CREATE INDEX idx_comprovantes_tenant_id_recebido_em_novo ON comprovantes (tenant_id, recebido_em DESC)
    WHERE situacao = 'novo';
-- Cobrem as FKs compostas para o DELETE de contato, mídia, parcela e usuário.
CREATE INDEX idx_comprovantes_tenant_id_contato_id ON comprovantes (tenant_id, contato_id);
CREATE INDEX idx_comprovantes_tenant_id_midia_id ON comprovantes (tenant_id, midia_id) WHERE midia_id IS NOT NULL;
CREATE INDEX idx_comprovantes_tenant_id_parcela_id ON comprovantes (tenant_id, parcela_id) WHERE parcela_id IS NOT NULL;
CREATE INDEX idx_comprovantes_tenant_id_decidido_por ON comprovantes (tenant_id, decidido_por)
    WHERE decidido_por IS NOT NULL;

-- A imagem lida uma vez só: o job acha as não lidas por LEFT JOIN, sem coluna nova em mensagens (módulo conversa).
CREATE TABLE leituras_comprovante (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    mensagem_id uuid        NOT NULL REFERENCES mensagens (id),
    lida_em     timestamptz NOT NULL DEFAULT now(),
    resultado   text        NOT NULL CHECK (resultado IN ('comprovante', 'nao_comprovante', 'falha')),
    PRIMARY KEY (tenant_id, mensagem_id)
);

-- +goose Down
DROP TABLE leituras_comprovante;
DROP TABLE comprovantes;
