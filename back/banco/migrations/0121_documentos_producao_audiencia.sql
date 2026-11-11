-- +goose Up
-- Documento de produção ligado à audiência (spec 033, cenário 27; spec 034, Rol de testemunhas): a aba Documentos
-- da audiência lista os dela. Audiência apagada solta o documento, que continua na Produção Jurídica.
ALTER TABLE documentos_producao ADD COLUMN audiencia_id uuid;
ALTER TABLE documentos_producao
    ADD CONSTRAINT documentos_producao_tenant_id_audiencia_id_fkey
    FOREIGN KEY (tenant_id, audiencia_id) REFERENCES audiencias (tenant_id, id) ON DELETE SET NULL (audiencia_id);
CREATE INDEX idx_documentos_producao_tenant_id_audiencia_id ON documentos_producao (tenant_id, audiencia_id)
    WHERE audiencia_id IS NOT NULL;

-- +goose Down
DROP INDEX idx_documentos_producao_tenant_id_audiencia_id;
ALTER TABLE documentos_producao DROP CONSTRAINT documentos_producao_tenant_id_audiencia_id_fkey;
ALTER TABLE documentos_producao DROP COLUMN audiencia_id;
