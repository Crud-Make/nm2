-- +goose Up
-- Limite diário de gasto com voz ao vivo por escritório, em centavos de dólar; sem linha vale o padrão (US$ 5); 0 = sem limite.
CREATE TABLE limites_voz_ia (
    tenant_id       uuid    PRIMARY KEY REFERENCES tenants (id) ON DELETE CASCADE,
    limite_centavos numeric NOT NULL CHECK (limite_centavos >= 0)
);

-- +goose Down
DROP TABLE limites_voz_ia;
