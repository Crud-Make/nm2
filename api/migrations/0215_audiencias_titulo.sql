-- Título livre da audiência (spec 080, item 8): a equipe escolhe; sem título a tela mostra tipo e cliente.
-- Dono: audiencia.

-- +goose Up
ALTER TABLE audiencias ADD COLUMN titulo text CHECK (char_length(titulo) <= 200);

-- +goose Down
ALTER TABLE audiencias DROP COLUMN titulo;
