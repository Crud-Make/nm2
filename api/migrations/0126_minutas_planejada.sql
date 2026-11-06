-- Dono: módulo minutas (spec 056-A1). Esforço, tamanho e Instantânea/Planejada no pedido; o roteiro da Planejada e o
-- estado aguardando_roteiro. Default constante: o ADD COLUMN não reescreve a tabela. minutas já tem linhas: os CHECK
-- nascem NOT VALID num só ALTER (atômico, lock curto, sem varrer) e cada VALIDATE roda na própria transação, só com
-- SHARE UPDATE EXCLUSIVE. Cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE minutas
    ADD COLUMN IF NOT EXISTS esforco text NOT NULL DEFAULT 'equilibrado',
    ADD COLUMN IF NOT EXISTS tamanho text NOT NULL DEFAULT 'longo',
    ADD COLUMN IF NOT EXISTS planejamento text NOT NULL DEFAULT 'instantanea',
    ADD COLUMN IF NOT EXISTS roteiro jsonb,
    ADD COLUMN IF NOT EXISTS roteiro_versao integer NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS roteiro_aprovado_em timestamptz,
    DROP CONSTRAINT IF EXISTS minutas_esforco_check,
    DROP CONSTRAINT IF EXISTS minutas_tamanho_check,
    DROP CONSTRAINT IF EXISTS minutas_planejamento_check,
    DROP CONSTRAINT IF EXISTS minutas_roteiro_versao_check,
    DROP CONSTRAINT IF EXISTS minutas_estado_check,
    ADD CONSTRAINT minutas_esforco_check CHECK (esforco IN ('rapido', 'equilibrado', 'profundo')) NOT VALID,
    ADD CONSTRAINT minutas_tamanho_check CHECK (tamanho IN ('curto', 'longo')) NOT VALID,
    ADD CONSTRAINT minutas_planejamento_check CHECK (planejamento IN ('instantanea', 'planejada')) NOT VALID,
    ADD CONSTRAINT minutas_roteiro_versao_check CHECK (roteiro_versao >= 0) NOT VALID,
    ADD CONSTRAINT minutas_estado_check
        CHECK (estado IN ('gerando', 'aguardando_roteiro', 'pronta', 'falhou', 'descartada')) NOT VALID;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_esforco_check;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_tamanho_check;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_planejamento_check;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_roteiro_versao_check;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_estado_check;

-- +goose Down
-- A Planejada esperando aprovação não existe antes desta migration: vira falhou ("tentar de novo" gera do começo).
UPDATE minutas SET estado = 'falhou', motivo_falha = 'roteiro não aprovado', atualizada_em = now()
WHERE estado = 'aguardando_roteiro';
ALTER TABLE minutas
    DROP CONSTRAINT minutas_estado_check,
    ADD CONSTRAINT minutas_estado_check CHECK (estado IN ('gerando', 'pronta', 'falhou', 'descartada')) NOT VALID,
    DROP COLUMN roteiro_aprovado_em,
    DROP COLUMN roteiro_versao,
    DROP COLUMN roteiro,
    DROP COLUMN planejamento,
    DROP COLUMN tamanho,
    DROP COLUMN esforco;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_estado_check;
