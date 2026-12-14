-- Dono: módulo minutas (spec 066-J). O documento do processo também vem de print de tela (lido pela visão do modelo),
-- de nota técnica do e-NatJus e de contrato do PNCP. O CHECK nasce NOT VALID (lock curto) e o VALIDATE roda à parte.
-- Down: o CHECK antigo volta NOT VALID e sem VALIDATE; os documentos já gravados ficam (as minutas usam o texto).

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE arquivos_minuta
    DROP CONSTRAINT IF EXISTS arquivos_minuta_origem_check,
    ADD CONSTRAINT arquivos_minuta_origem_check
        CHECK (origem IN ('pdf', 'texto', 'link', 'audio', 'video', 'print', 'natjus', 'pncp')) NOT VALID;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_origem_check;

-- +goose Down
ALTER TABLE arquivos_minuta
    DROP CONSTRAINT IF EXISTS arquivos_minuta_origem_check,
    ADD CONSTRAINT arquivos_minuta_origem_check CHECK (origem IN ('pdf', 'texto', 'link', 'audio', 'video')) NOT VALID;
