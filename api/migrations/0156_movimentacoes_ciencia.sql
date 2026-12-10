-- Ciência da movimentação (NM ONE, MovimentacoesPorAdvogado/HistoricoMovimentacoes) e advogado do processo.

-- +goose Up
ALTER TABLE processos ADD COLUMN advogado_id uuid,
    ADD CONSTRAINT fk_processos_advogado FOREIGN KEY (tenant_id, advogado_id) REFERENCES usuarios (tenant_id, id);
ALTER TABLE movimentacoes ADD COLUMN ciencia_em timestamptz, ADD COLUMN ciencia_por uuid,
    ADD CONSTRAINT fk_movimentacoes_ciencia_por FOREIGN KEY (tenant_id, ciencia_por) REFERENCES usuarios (tenant_id, id),
    ADD CONSTRAINT ck_movimentacoes_ciencia CHECK ((ciencia_em IS NULL) = (ciencia_por IS NULL));
CREATE INDEX ix_movimentacoes_ciencia_pendente ON movimentacoes (tenant_id, recebido_em DESC) WHERE ciencia_em IS NULL;

-- +goose Down
DROP INDEX ix_movimentacoes_ciencia_pendente;
ALTER TABLE movimentacoes DROP COLUMN ciencia_em, DROP COLUMN ciencia_por;
ALTER TABLE processos DROP COLUMN advogado_id;
