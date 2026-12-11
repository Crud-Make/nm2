-- Spec 061. Valida os CHECKs e a FK que a 0152 criou NOT VALID (SHARE UPDATE EXCLUSIVE: a escrita segue) e cria o
-- índice da coluna "Perdido" sem travar a escrita. CONCURRENTLY não roda em transação; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE contatos_funil VALIDATE CONSTRAINT contatos_funil_motivo_perda_check;
ALTER TABLE contatos_funil VALIDATE CONSTRAINT contatos_funil_perda_check;
ALTER TABLE contatos_funil VALIDATE CONSTRAINT contatos_funil_perdido_lead_check;
ALTER TABLE contatos_funil VALIDATE CONSTRAINT contatos_funil_motivo_outro_check;
ALTER TABLE contatos_funil VALIDATE CONSTRAINT contatos_funil_motivo_texto_check;
ALTER TABLE contatos_funil VALIDATE CONSTRAINT contatos_funil_perdido_por_fkey;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contatos_funil_tenant_id_perdido_em
    ON contatos_funil (tenant_id, perdido_em DESC) WHERE perdido_em IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contatos_funil_tenant_id_perdido_em;
