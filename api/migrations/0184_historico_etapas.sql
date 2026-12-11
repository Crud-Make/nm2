-- Histórico de etapas do funil: uma linha por troca (mover, perder, reabrir, entrada e saída do funil, etapa apagada),
-- gravada na mesma transação da troca. etapa nula = fora do funil ou perdido; movido_por nulo = sistema ou agente.

-- +goose Up
CREATE TABLE contatos_funil_historico (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    id         uuid        NOT NULL DEFAULT uuidv7(),
    contato_id uuid        NOT NULL,
    etapa_de   uuid,
    etapa_para uuid,
    movido_por uuid,
    motivo     text        CHECK (char_length(motivo) <= 500),
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, etapa_de) REFERENCES etapas_funil (tenant_id, id) ON DELETE SET NULL (etapa_de),
    FOREIGN KEY (tenant_id, etapa_para) REFERENCES etapas_funil (tenant_id, id) ON DELETE SET NULL (etapa_para),
    FOREIGN KEY (tenant_id, movido_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (movido_por)
);
CREATE INDEX idx_contatos_funil_historico_contato ON contatos_funil_historico (tenant_id, contato_id, criado_em);

-- +goose Down
DROP TABLE contatos_funil_historico;
