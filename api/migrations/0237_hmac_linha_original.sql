-- Spec 094 (Fase 2, etapa complementar, item 1) e decisão 034. Dono: historico. O hash_linha_original da 0232 era o
-- sha256 cru da linha, gravado ao lado da cópia mascarada: quem lê o banco ou um backup acharia por força bruta um PIN
-- ou uma senha curta mascarada. Passa a ser HMAC-SHA256 com a HISTORICO_HMAC_CHAVE (separada da CHAVE_CIFRA); o nome
-- da coluna diz isso e chave_hmac_versao guarda com que chave cada linha foi calculada, para uma rotação futura.
-- A 0232 nunca foi para a main nem para produção: não há linha com sha256 cru a converter. RENAME e ADD COLUMN são DDL,
-- e os gatilhos de imutabilidade da 0232 só barram UPDATE, DELETE e TRUNCATE de linhas; o default não reescreve linha.

-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema()
               AND table_name = 'registros_historicos_clickup' AND column_name = 'hash_linha_original') THEN
        ALTER TABLE registros_historicos_clickup RENAME COLUMN hash_linha_original TO hmac_linha_original;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'registros_historicos_clickup_hash_linha_original_check'
               AND conrelid = 'registros_historicos_clickup'::regclass) THEN
        ALTER TABLE registros_historicos_clickup RENAME CONSTRAINT registros_historicos_clickup_hash_linha_original_check
            TO registros_historicos_clickup_hmac_linha_original_check;
    END IF;
END;
$$;
-- +goose StatementEnd
-- O sqlc não lê o DO acima: as duas linhas abaixo mostram a ele o mesmo resultado. No banco não fazem nada (a coluna
-- nova já existe e a velha já não existe depois do RENAME); ficam para o Up continuar idempotente.
ALTER TABLE registros_historicos_clickup ADD COLUMN IF NOT EXISTS hmac_linha_original text NOT NULL;
ALTER TABLE registros_historicos_clickup DROP COLUMN IF EXISTS hash_linha_original;
ALTER TABLE registros_historicos_clickup
    ADD COLUMN IF NOT EXISTS chave_hmac_versao smallint NOT NULL DEFAULT 1 CHECK (chave_hmac_versao > 0);
COMMENT ON COLUMN registros_historicos_clickup.hmac_linha_original IS
    'HMAC-SHA256 em hex dos bytes crus da linha, com a HISTORICO_HMAC_CHAVE da versão chave_hmac_versao (nunca sha256 cru)';

-- +goose Down
-- Decisão 034: o Down não mexe na família histórica; o Up seguinte reaplica sem erro (tudo condicional).
SELECT 1;
