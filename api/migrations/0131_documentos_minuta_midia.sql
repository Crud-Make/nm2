-- Dono: módulo minutas (spec 056-C2). O documento do processo também vem de áudio ou vídeo transcrito e guarda a
-- duração em segundos, que o job lê com o ffprobe. Coluna nula: o ADD COLUMN não reescreve a tabela. Os CHECK nascem
-- NOT VALID num só ALTER (lock curto, sem varrer) e cada VALIDATE roda na própria transação só com
-- SHARE UPDATE EXCLUSIVE. Cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.
-- Down: o CHECK antigo volta NOT VALID e sem VALIDATE. Os documentos de áudio e vídeo já transcritos ficam (apagar
-- perderia o texto que as minutas usam) e o Down não falha por eles; só linha nova fica presa a pdf, texto e link.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE arquivos_minuta
    ADD COLUMN IF NOT EXISTS duracao_seg integer,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_origem_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_duracao_seg_check,
    ADD CONSTRAINT arquivos_minuta_origem_check CHECK (origem IN ('pdf', 'texto', 'link', 'audio', 'video')) NOT VALID,
    ADD CONSTRAINT arquivos_minuta_duracao_seg_check CHECK (duracao_seg >= 0) NOT VALID;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_origem_check;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_duracao_seg_check;

-- +goose Down
ALTER TABLE arquivos_minuta
    DROP CONSTRAINT IF EXISTS arquivos_minuta_duracao_seg_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_origem_check,
    DROP COLUMN IF EXISTS duracao_seg,
    ADD CONSTRAINT arquivos_minuta_origem_check CHECK (origem IN ('pdf', 'texto', 'link')) NOT VALID;
