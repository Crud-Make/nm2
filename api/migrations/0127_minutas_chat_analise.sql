-- Dono: módulo minutas (spec 056-A2). Modos Chat e Análise: o modo da minuta, a origem da minuta que saiu de uma conversa
-- ou análise, e a conversa com as mensagens. Default constante e coluna nula: o ADD COLUMN não reescreve a tabela.
-- minutas já tem linhas: CHECK e FK nascem NOT VALID num só ALTER (lock curto, sem varrer), cada VALIDATE roda na própria
-- transação só com SHARE UPDATE EXCLUSIVE e o índice da origem é CONCURRENTLY (o SET NULL do apagar não varre a tabela).
-- Cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE minutas
    ADD COLUMN IF NOT EXISTS modo text NOT NULL DEFAULT 'minuta',
    ADD COLUMN IF NOT EXISTS origem_id uuid,
    DROP CONSTRAINT IF EXISTS minutas_modo_check,
    DROP CONSTRAINT IF EXISTS minutas_origem_fk,
    ADD CONSTRAINT minutas_modo_check CHECK (modo IN ('minuta', 'chat', 'analise')) NOT VALID,
    -- Apagar a conversa ou a análise não apaga a minuta que saiu dela: só zera a origem.
    ADD CONSTRAINT minutas_origem_fk FOREIGN KEY (tenant_id, origem_id) REFERENCES minutas (tenant_id, id)
        ON DELETE SET NULL (origem_id) NOT VALID;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_modo_check;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_origem_fk;
CREATE INDEX CONCURRENTLY IF NOT EXISTS ix_minutas_origem ON minutas (tenant_id, origem_id) WHERE origem_id IS NOT NULL;

-- Uma conversa por minuta (a parte E reusa para o chat do documento).
CREATE TABLE IF NOT EXISTS conversas_minuta (
    id        uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    minuta_id uuid        NOT NULL,
    criada_em timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, minuta_id),
    FOREIGN KEY (tenant_id, minuta_id) REFERENCES minutas (tenant_id, id) ON DELETE CASCADE
);

-- enviada é só a mensagem do usuário (que leva a chave de idempotência); a resposta do assistente nasce respondendo e
-- termina respondida ou falhou. Uma resposta respondendo por conversa, também na corrida (índice parcial único).
CREATE TABLE IF NOT EXISTS mensagens_conversa_minuta (
    id                 uuid          PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid          NOT NULL REFERENCES tenants (id),
    conversa_id        uuid          NOT NULL,
    papel              text          NOT NULL CHECK (papel IN ('usuario', 'assistente')),
    texto              text          NOT NULL DEFAULT '' CHECK (char_length(texto) <= 60000),
    estado             text          NOT NULL CHECK (estado IN ('enviada', 'respondendo', 'respondida', 'falhou')),
    motivo_falha       text          NOT NULL DEFAULT '',
    tokens_entrada     integer       NOT NULL DEFAULT 0 CHECK (tokens_entrada >= 0),
    tokens_saida       integer       NOT NULL DEFAULT 0 CHECK (tokens_saida >= 0),
    custo_centavos     numeric(12,4) NOT NULL DEFAULT 0 CHECK (custo_centavos >= 0),
    modelo             text          NOT NULL DEFAULT '',
    chave_idempotencia uuid,
    criada_por         uuid,
    criada_em          timestamptz   NOT NULL DEFAULT now(),
    atualizada_em      timestamptz   NOT NULL DEFAULT now(),
    CONSTRAINT mensagens_conversa_minuta_papel_estado
        CHECK ((papel = 'usuario') = (estado = 'enviada')),
    CONSTRAINT mensagens_conversa_minuta_usuario
        CHECK ((papel = 'usuario') = (chave_idempotencia IS NOT NULL) AND (papel <> 'usuario' OR texto <> '')),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, conversa_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, conversa_id) REFERENCES conversas_minuta (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, criada_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX IF NOT EXISTS ix_mensagens_conversa_minuta_conversa
    ON mensagens_conversa_minuta (tenant_id, conversa_id, criada_em);
CREATE UNIQUE INDEX IF NOT EXISTS uq_mensagens_conversa_minuta_respondendo
    ON mensagens_conversa_minuta (tenant_id, conversa_id) WHERE estado = 'respondendo';

-- +goose Down
DROP TABLE IF EXISTS mensagens_conversa_minuta;
DROP TABLE IF EXISTS conversas_minuta;
DROP INDEX CONCURRENTLY IF EXISTS ix_minutas_origem;
ALTER TABLE minutas
    DROP CONSTRAINT IF EXISTS minutas_origem_fk,
    DROP CONSTRAINT IF EXISTS minutas_modo_check,
    DROP COLUMN IF EXISTS origem_id,
    DROP COLUMN IF EXISTS modo;
