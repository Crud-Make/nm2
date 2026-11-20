-- Spec 059 ("Dados"). Dono: conversa. Respostas rápidas do campo de resposta da caixa.
-- dono_id nulo = compartilhada do escritório; preenchido = pessoal de quem criou.
-- Os dois únicos de atalho (regra 11) têm nome fixo: o back distingue o 409 pelo nome da constraint.
-- chave_idempotencia: repetir o Idempotency-Key devolve a mesma resposta (regra 13).

-- +goose Up
CREATE TABLE respostas_rapidas (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    dono_id            uuid,
    titulo             text        NOT NULL CHECK (char_length(titulo) BETWEEN 1 AND 80),
    texto              text        NOT NULL CHECK (char_length(texto) BETWEEN 1 AND 4096),
    atalho             text        CHECK (char_length(atalho) BETWEEN 1 AND 40),
    chave_idempotencia uuid,
    criada_por         uuid        NOT NULL,
    criada_em          timestamptz NOT NULL DEFAULT now(),
    atualizada_em      timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, dono_id) REFERENCES usuarios (tenant_id, id),
    FOREIGN KEY (tenant_id, criada_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_respostas_rapidas_tenant_id_atualizada_em ON respostas_rapidas (tenant_id, atualizada_em DESC);
CREATE UNIQUE INDEX uq_respostas_rapidas_atalho_compartilhada
    ON respostas_rapidas (tenant_id, lower(atalho)) WHERE dono_id IS NULL;
CREATE UNIQUE INDEX uq_respostas_rapidas_atalho_pessoal
    ON respostas_rapidas (tenant_id, dono_id, lower(atalho)) WHERE dono_id IS NOT NULL AND atalho IS NOT NULL;
CREATE UNIQUE INDEX uq_respostas_rapidas_chave_idempotencia
    ON respostas_rapidas (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL;

-- +goose Down
DROP TABLE respostas_rapidas;
