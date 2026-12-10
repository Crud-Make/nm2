-- Marcas da caixa (NM ONE, ItemConversa/useChatResumo): por conversa, como lá (leads.chat_*); a tela só supervisiona.

-- +goose Up
ALTER TABLE conversas
    ADD COLUMN fixada_em timestamptz,
    ADD COLUMN favorita boolean NOT NULL DEFAULT false,
    ADD COLUMN silenciada boolean NOT NULL DEFAULT false,
    ADD COLUMN arquivada_em timestamptz,
    ADD COLUMN marcada_nao_lida boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE conversas DROP COLUMN fixada_em, DROP COLUMN favorita, DROP COLUMN silenciada,
    DROP COLUMN arquivada_em, DROP COLUMN marcada_nao_lida;
