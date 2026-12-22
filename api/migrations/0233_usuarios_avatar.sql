-- +goose Up
-- Spec 097: avatar ilustrado escolhido pela pessoa (avatar-01 a avatar-12); nulo = foto ou iniciais.
ALTER TABLE usuarios ADD COLUMN avatar text CHECK (avatar ~ '^avatar-(0[1-9]|1[0-2])$');

-- +goose Down
ALTER TABLE usuarios DROP COLUMN avatar;
