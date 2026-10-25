-- Dono: módulo aviso (spec 013). O tipo é validado no Go (lista fechada), não por CHECK. ref_id aponta para o destino
-- sem FK, porque o destino varia com ref_tipo. O único parcial deduplica o aviso aberto; NULLS NOT DISTINCT faz o
-- aviso sem ref_id deduplicar só pelo tipo (docs/referencia/postgres/indexes-unique.md:15).

-- +goose Up
CREATE TABLE avisos (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    tipo          text        NOT NULL,
    gravidade     text        NOT NULL CHECK (gravidade IN ('informacao', 'atencao', 'critico')),
    titulo        text        NOT NULL,
    corpo         text        NOT NULL,
    ref_tipo      text,
    ref_id        uuid,
    status        text        NOT NULL DEFAULT 'aberto' CHECK (status IN ('aberto', 'resolvido')),
    criado_em     timestamptz NOT NULL DEFAULT now(),
    resolvido_em  timestamptz,
    resolvido_por uuid,
    CHECK ((status = 'resolvido') = (resolvido_em IS NOT NULL)),
    FOREIGN KEY (tenant_id, resolvido_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_avisos_tenant_id_gravidade_criado_em ON avisos (tenant_id, gravidade, criado_em DESC)
    WHERE status = 'aberto';
CREATE INDEX idx_avisos_tenant_id_criado_em ON avisos (tenant_id, criado_em DESC);
CREATE UNIQUE INDEX uq_avisos_aberto ON avisos (tenant_id, tipo, ref_id) NULLS NOT DISTINCT
    WHERE status = 'aberto';

-- +goose Down
DROP TABLE avisos;
