-- Spec 040-A ("Dados"). Dono: usuario. Papel gestor entre admin e atendente; a 0030 não se edita.
-- Só para frente na prática: o Down falha se algum usuário já for gestor, e é o certo (não rebaixa ninguém calado).

-- +goose Up
ALTER TABLE usuarios DROP CONSTRAINT usuarios_papel_check;
ALTER TABLE usuarios ADD CONSTRAINT usuarios_papel_check CHECK (papel IN ('admin', 'gestor', 'atendente'));

-- +goose Down
ALTER TABLE usuarios DROP CONSTRAINT usuarios_papel_check;
ALTER TABLE usuarios ADD CONSTRAINT usuarios_papel_check CHECK (papel IN ('admin', 'atendente'));
