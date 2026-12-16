-- +goose Up
-- Trava de processamento por cliente: travado, os arquivos ficam guardados mas não são vinculados nem lidos pelo Caco
-- até um gestor autorizar. Clientes existentes seguem autorizados; a trava é ligada à mão.
ALTER TABLE clientes
    ADD COLUMN processamento_autorizado boolean NOT NULL DEFAULT true,
    ADD COLUMN processamento_alterado_em timestamptz;

-- +goose Down
ALTER TABLE clientes DROP COLUMN processamento_alterado_em, DROP COLUMN processamento_autorizado;
