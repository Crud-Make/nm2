-- Dono: módulo conversa (spec 010, notas internas). Nunca sai pelo canal.
-- O autor é do mesmo tenant da nota: a FK composta garante. A conversa do mesmo tenant, o INSERT garante (como em mensagens).

-- +goose Up
CREATE TABLE notas_conversa (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    conversa_id uuid        NOT NULL REFERENCES conversas (id),
    autor_id    uuid        NOT NULL,
    texto       text        NOT NULL CHECK (char_length(texto) BETWEEN 1 AND 4096),
    criada_em   timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_notas_conversa_tenant_id_conversa_id_criada_em ON notas_conversa (tenant_id, conversa_id, criada_em);

-- Para o job que marca a presa como falha achar as poucas "enviando" sem varrer a tabela (spec 010, item 3).
CREATE INDEX idx_mensagens_enviando_criada_em ON mensagens (criada_em) WHERE direcao = 'saida' AND status = 'enviando';

-- +goose Down
DROP INDEX idx_mensagens_enviando_criada_em;
DROP TABLE notas_conversa;
