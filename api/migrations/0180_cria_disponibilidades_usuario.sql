-- Disponibilidade por pessoa (NM ONE AvailabilitySettings.tsx:97). Dono: agenda. Sem linha: vale o expediente do escritório.

-- +goose Up
CREATE TABLE disponibilidades_usuario (
    tenant_id   uuid     NOT NULL REFERENCES tenants (id),
    usuario_id  uuid     NOT NULL,
    dia_semana  smallint NOT NULL CHECK (dia_semana BETWEEN 0 AND 6),
    de          time     NOT NULL,
    ate         time     NOT NULL,
    PRIMARY KEY (tenant_id, usuario_id, dia_semana, de),
    CHECK (de < ate),
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE disponibilidades_usuario;
