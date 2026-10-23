-- Dono: módulo processo (spec 004, parte B). A aba Movimentações pagina por (recebido_em, id) dentro do escritório.

-- +goose Up
CREATE INDEX idx_movimentacoes_tenant_id_recebido_em_id ON movimentacoes (tenant_id, recebido_em DESC, id DESC);

-- +goose Down
DROP INDEX idx_movimentacoes_tenant_id_recebido_em_id;
