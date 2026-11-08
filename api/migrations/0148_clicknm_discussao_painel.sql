-- Spec 055-I2 ("painéis, contrato e dados fixados"). Dono: tarefa. A conversa do card discussao do painel: sem resposta
-- em thread, sem reação, sem anexo (isso é do comentário da tarefa, 0135). tenant_id primeiro e FK composta; some com o
-- painel (cascade) e o autor vira nulo se o usuário for apagado.
-- chave_idempotencia (decisão 003): o POST repetido com a mesma Idempotency-Key no mesmo painel devolve o já criado;
-- sem chave fica NULL, e NULLs não colidem no UNIQUE (indexes-unique.md:15).
-- O índice (tenant_id, visualizacao_id, criado_em) serve a lista do painel; o de autor_id serve o SET NULL ao apagar o
-- usuário (ddl-constraints.md:343), como o gerado_por da 0143.

-- +goose Up
CREATE TABLE visualizacoes_comentarios (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    visualizacao_id    uuid        NOT NULL,
    autor_id           uuid,
    texto              text        NOT NULL CHECK (char_length(btrim(texto)) BETWEEN 1 AND 10000),
    mencionados        uuid[]      NOT NULL DEFAULT '{}',
    editado_em         timestamptz,
    chave_idempotencia uuid,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, visualizacao_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, visualizacao_id) REFERENCES visualizacoes (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id)
);
CREATE INDEX idx_visualizacoes_comentarios_painel ON visualizacoes_comentarios (tenant_id, visualizacao_id, criado_em);
CREATE INDEX idx_visualizacoes_comentarios_autor ON visualizacoes_comentarios (tenant_id, autor_id)
    WHERE autor_id IS NOT NULL;

-- +goose Down
DROP TABLE visualizacoes_comentarios;
