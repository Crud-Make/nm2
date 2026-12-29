-- Dono: módulo drive (spec 076).

-- +goose Up
-- A conta do Google que enxergou o arquivo por último: só ela pode dizer que ele não existe mais. Nula até a primeira rodada.
ALTER TABLE drive_arquivos ADD COLUMN conta text;
-- Dois arquivos na mesma fonte: um tinha substituído o outro. Com a data zerada os dois entram de novo, cada um na sua.
UPDATE drive_arquivos a SET modificado_em = 'epoch' WHERE a.fonte_id IS NOT NULL AND EXISTS (
    SELECT 1 FROM drive_arquivos o WHERE o.tenant_id = a.tenant_id AND o.fonte_id = a.fonte_id AND o.arquivo_id <> a.arquivo_id);

-- +goose Down
ALTER TABLE drive_arquivos DROP COLUMN conta;
