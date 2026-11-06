-- Dono: módulo minutas (spec 056-C1). O documento do processo diz de onde veio: PDF enviado, texto colado ou link
-- baixado; o texto colado e o link guardam o título, o link guarda o endereço. Só o documento do processo tem origem.
-- Colunas nulas: o ADD COLUMN não reescreve a tabela. arquivos_minuta já tem linhas: os CHECK nascem NOT VALID num só
-- ALTER (lock curto, sem varrer), os documentos do processo que já existem viram 'pdf' e cada VALIDATE roda na própria
-- transação só com SHARE UPDATE EXCLUSIVE.
-- Cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE arquivos_minuta
    ADD COLUMN IF NOT EXISTS origem text,
    ADD COLUMN IF NOT EXISTS titulo text,
    ADD COLUMN IF NOT EXISTS url text,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_origem_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_origem_processo_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_titulo_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_url_check,
    ADD CONSTRAINT arquivos_minuta_origem_check CHECK (origem IN ('pdf', 'texto', 'link')) NOT VALID,
    ADD CONSTRAINT arquivos_minuta_origem_processo_check CHECK ((origem IS NOT NULL) = (tipo = 'processo')) NOT VALID,
    ADD CONSTRAINT arquivos_minuta_titulo_check CHECK (char_length(titulo) <= 160) NOT VALID,
    ADD CONSTRAINT arquivos_minuta_url_check CHECK (char_length(url) <= 2048) NOT VALID;
UPDATE arquivos_minuta SET origem = 'pdf' WHERE tipo = 'processo' AND origem IS NULL;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_origem_check;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_origem_processo_check;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_titulo_check;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_url_check;

-- +goose Down
ALTER TABLE arquivos_minuta
    DROP CONSTRAINT IF EXISTS arquivos_minuta_url_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_titulo_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_origem_processo_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_origem_check,
    DROP COLUMN IF EXISTS url,
    DROP COLUMN IF EXISTS titulo,
    DROP COLUMN IF EXISTS origem;
