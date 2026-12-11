-- Spec 061 ("Dados"). Dono: funil. Lead perdido com motivo: colunas nulas (sem reescrever contatos_funil); a etapa_id
-- continua a de onde saiu. CHECKs e FK nascem NOT VALID (lock curto, sem varrer a tabela); a 0153 valida, como a 0119/0120.
-- As chaves do motivo são o enum MotivoPerda do contrato.

-- +goose Up
ALTER TABLE contatos_funil
    ADD COLUMN perdido_em         timestamptz,
    ADD COLUMN perdido_por        uuid,
    ADD COLUMN motivo_perda       text,
    ADD COLUMN motivo_perda_texto text,
    ADD CONSTRAINT contatos_funil_motivo_perda_check CHECK (motivo_perda IN (
        'preco', 'outro_escritorio', 'sem_dinheiro', 'momento', 'parou_de_responder', 'nao_atendemos', 'desistiu',
        'sem_direito', 'prazo_perdido', 'outro')) NOT VALID,
    ADD CONSTRAINT contatos_funil_perda_check CHECK ((perdido_em IS NULL) = (motivo_perda IS NULL)) NOT VALID,
    ADD CONSTRAINT contatos_funil_perdido_lead_check CHECK (perdido_em IS NULL OR triagem = 'lead') NOT VALID,
    ADD CONSTRAINT contatos_funil_motivo_outro_check CHECK (
        motivo_perda IS DISTINCT FROM 'outro' OR char_length(btrim(motivo_perda_texto)) > 0) NOT VALID,
    ADD CONSTRAINT contatos_funil_motivo_texto_check CHECK (
        motivo_perda_texto IS NULL OR (motivo_perda = 'outro' AND char_length(motivo_perda_texto) <= 500)) NOT VALID,
    ADD CONSTRAINT contatos_funil_perdido_por_fkey FOREIGN KEY (tenant_id, perdido_por)
        REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (perdido_por) NOT VALID;

-- +goose Down
ALTER TABLE contatos_funil
    DROP COLUMN motivo_perda_texto,
    DROP COLUMN motivo_perda,
    DROP COLUMN perdido_por,
    DROP COLUMN perdido_em;
