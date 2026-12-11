-- Área do modelo de barema passa a vir da lista area_direito (como clientes na 0171): sai o CHECK fixo da 0092
-- e o servidor confere contra listas_opcoes ativas do tenant.

-- +goose Up
ALTER TABLE modelos_barema DROP CONSTRAINT modelos_barema_area_check;

-- +goose Down
ALTER TABLE modelos_barema ADD CONSTRAINT modelos_barema_area_check CHECK (area IN ('civel', 'criminal', 'trabalhista',
    'previdenciario', 'administrativo', 'consultoria_juridica')) NOT VALID;
