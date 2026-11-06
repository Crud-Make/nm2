-- Dono: módulo minutas (spec 056-B2). Aderência ao modelo: flexível, rigoroso (o de hoje) ou molde; no molde, a lista
-- das trocas feitas no .docx do modelo. Default constante e coluna nula: o ADD COLUMN não reescreve a tabela.
-- minutas já tem linhas: os CHECK nascem NOT VALID num só ALTER (lock curto, sem varrer) e cada VALIDATE roda na própria
-- transação só com SHARE UPDATE EXCLUSIVE.
-- Cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE minutas
    ADD COLUMN IF NOT EXISTS aderencia text NOT NULL DEFAULT 'rigoroso',
    ADD COLUMN IF NOT EXISTS molde_alteracoes jsonb,
    DROP CONSTRAINT IF EXISTS minutas_aderencia_check,
    DROP CONSTRAINT IF EXISTS minutas_molde_alteracoes_check,
    ADD CONSTRAINT minutas_aderencia_check CHECK (aderencia IN ('flexivel', 'rigoroso', 'molde')) NOT VALID,
    ADD CONSTRAINT minutas_molde_alteracoes_check CHECK (jsonb_typeof(molde_alteracoes) = 'array') NOT VALID;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_aderencia_check;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_molde_alteracoes_check;

-- +goose Down
ALTER TABLE minutas
    DROP CONSTRAINT IF EXISTS minutas_molde_alteracoes_check,
    DROP CONSTRAINT IF EXISTS minutas_aderencia_check,
    DROP COLUMN IF EXISTS molde_alteracoes,
    DROP COLUMN IF EXISTS aderencia;
