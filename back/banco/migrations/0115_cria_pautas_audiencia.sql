-- Spec 033-D ("Dados"). Dono: audiencia. O PDF fica cifrado em <MIDIA_DIR>/<tenant>/pautas-audiencia/<arquivo_id>
-- (decisão 008), como o áudio das ligações: sem FK para midias. Repetir o Idempotency-Key devolve a mesma pauta.

-- +goose Up
CREATE TABLE pautas_audiencia (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    sistema            text        NOT NULL CHECK (btrim(sistema) <> ''),
    mes_referencia     date        NOT NULL CHECK (extract(day FROM mes_referencia) = 1),
    arquivo_id         uuid        NOT NULL,
    nome_arquivo       text        NOT NULL,
    tamanho            bigint      NOT NULL CHECK (tamanho > 0),
    status             text        NOT NULL DEFAULT 'aguardando_leitura' CHECK (status IN ('aguardando_leitura', 'processada')),
    chave_idempotencia text,
    enviada_por        uuid        NOT NULL,
    criada_em          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, enviada_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_pautas_audiencia_tenant_id_criada_em ON pautas_audiencia (tenant_id, criada_em DESC);
CREATE UNIQUE INDEX idx_pautas_audiencia_tenant_id_chave_idempotencia
    ON pautas_audiencia (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL;

-- +goose Down
DROP TABLE pautas_audiencia;
