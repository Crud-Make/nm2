-- +goose Up
-- Spec 034, decisão de 05/11: a peça ganha o status protocolada, depois de finalizado, com a data da transição.
-- O cartão Protocoladas do painel de processos (042) conta pela data; a 0072 não se edita.
ALTER TABLE documentos_producao DROP CONSTRAINT documentos_producao_status_check;
ALTER TABLE documentos_producao ADD COLUMN protocolada_em timestamptz;
ALTER TABLE documentos_producao ADD CONSTRAINT documentos_producao_status_check
    CHECK (status IN ('rascunho', 'finalizado', 'protocolada'));
ALTER TABLE documentos_producao ADD CONSTRAINT documentos_producao_protocolada_em_check
    CHECK ((status = 'protocolada') = (protocolada_em IS NOT NULL));
CREATE INDEX idx_documentos_producao_tenant_id_protocolada_em ON documentos_producao (tenant_id, protocolada_em)
    WHERE protocolada_em IS NOT NULL;

-- +goose Down
DROP INDEX idx_documentos_producao_tenant_id_protocolada_em;
ALTER TABLE documentos_producao DROP CONSTRAINT documentos_producao_protocolada_em_check;
UPDATE documentos_producao SET status = 'finalizado' WHERE status = 'protocolada';
ALTER TABLE documentos_producao DROP CONSTRAINT documentos_producao_status_check;
ALTER TABLE documentos_producao DROP COLUMN protocolada_em;
ALTER TABLE documentos_producao ADD CONSTRAINT documentos_producao_status_check
    CHECK (status IN ('rascunho', 'finalizado'));
