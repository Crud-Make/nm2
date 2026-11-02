-- Spec 036-C ("Dados"). Dono: funil.
-- pareceres_contato: o parecer guardado por contato e pela última mensagem lida (item 21). Mensagem nova muda a
-- chave e invalida; abrir de novo sem mensagem nova lê daqui e não paga outra chamada. Falha do modelo não grava (29).
-- Gravação com ON CONFLICT DO NOTHING (decisão 003): duas aberturas ao mesmo tempo guardam um só.

-- +goose Up
CREATE TABLE pareceres_contato (
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    id              uuid        NOT NULL DEFAULT uuidv7(),
    contato_id      uuid        NOT NULL,
    ate_mensagem_id uuid        NOT NULL REFERENCES mensagens (id) ON DELETE CASCADE,
    conteudo        jsonb       NOT NULL,
    modelo          text        NOT NULL,
    tokens_entrada  integer     NOT NULL DEFAULT 0,
    tokens_saida    integer     NOT NULL DEFAULT 0,
    criado_em       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, contato_id, ate_mensagem_id),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_pareceres_contato_ate_mensagem_id ON pareceres_contato (ate_mensagem_id);
CREATE INDEX idx_pareceres_contato_criado_em ON pareceres_contato (criado_em);

-- +goose Down
DROP TABLE pareceres_contato;
