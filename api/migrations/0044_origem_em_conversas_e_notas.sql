-- Dono: módulo conversa (spec 011, captação). A conversa do lead guarda de onde veio; a nota escrita pelo sistema
-- não tem autor e leva a origem no lugar (um dos dois sempre existe).

-- +goose Up
ALTER TABLE conversas ADD COLUMN origem text;

ALTER TABLE notas_conversa
    ALTER COLUMN autor_id DROP NOT NULL,
    ADD COLUMN origem text,
    ADD CHECK ((autor_id IS NULL) = (origem IS NOT NULL));

-- +goose Down
ALTER TABLE notas_conversa DROP CONSTRAINT notas_conversa_check;
DELETE FROM notas_conversa WHERE autor_id IS NULL;
ALTER TABLE notas_conversa DROP COLUMN origem, ALTER COLUMN autor_id SET NOT NULL;
ALTER TABLE conversas DROP COLUMN origem;
