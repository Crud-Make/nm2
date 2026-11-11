-- Dono: módulo minutas (spec 056-E e 056-D). Alterações propostas pelo chat do documento, citações conferidas por
-- versão, texto escondido achado na extração, os itens da Biblioteca escolhidos no pedido, prompts salvos e a Biblioteca (pastas, itens e compartilhamentos).
-- arquivos_minuta já tem linhas: default constante e coluna nula (o ADD COLUMN não reescreve a tabela), os CHECK nascem
-- NOT VALID num só ALTER (lock curto, sem varrer) e cada VALIDATE roda na própria transação só com SHARE UPDATE
-- EXCLUSIVE. Cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.
-- Modelos de hoje na Biblioteca: por escritório com modelo ativo, a pasta do escritório "Modelos de peça", vista pela
-- equipe, com um item por modelo ativo (chave de idempotência = id do modelo, como o back faz ao cadastrar modelo).
-- Down: o CHECK antigo do tipo volta NOT VALID e sem VALIDATE; os arquivos da Biblioteca ficam e o Down não falha por eles.

-- +goose NO TRANSACTION
-- +goose Up
CREATE TABLE IF NOT EXISTS alteracoes_minuta (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    minuta_id   uuid        NOT NULL,
    mensagem_id uuid        NOT NULL,
    versao_base integer     NOT NULL CHECK (versao_base >= 1),
    paragrafo   integer     NOT NULL CHECK (paragrafo >= 1),
    antes       text        NOT NULL DEFAULT '' CHECK (char_length(antes) <= 20000),
    depois      text        NOT NULL DEFAULT '' CHECK (char_length(depois) <= 20000),
    estado      text        NOT NULL DEFAULT 'pendente' CHECK (estado IN ('pendente', 'aceita', 'recusada', 'vencida')),
    decidida_por uuid,
    decidida_em timestamptz,
    criada_em   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT alteracoes_minuta_decidida CHECK ((estado = 'pendente') = (decidida_em IS NULL)),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, minuta_id) REFERENCES minutas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, mensagem_id) REFERENCES mensagens_conversa_minuta (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, decidida_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX IF NOT EXISTS ix_alteracoes_minuta_estado ON alteracoes_minuta (tenant_id, minuta_id, estado);
CREATE INDEX IF NOT EXISTS ix_alteracoes_minuta_mensagem ON alteracoes_minuta (tenant_id, mensagem_id);

CREATE TABLE IF NOT EXISTS citacoes_minuta (
    id        uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    minuta_id uuid        NOT NULL,
    versao    integer     NOT NULL CHECK (versao >= 1),
    texto     text        NOT NULL CHECK (char_length(texto) BETWEEN 1 AND 500),
    tipo      text        NOT NULL CHECK (tipo IN ('lei', 'jurisprudencia')),
    norma     text        NOT NULL DEFAULT '' CHECK (char_length(norma) <= 40),
    numero    text        NOT NULL DEFAULT '' CHECK (char_length(numero) <= 40),
    estado    text        NOT NULL CHECK (estado IN ('conferida', 'conferir')),
    motivo    text        NOT NULL DEFAULT '' CHECK (char_length(motivo) <= 500),
    criada_em timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, minuta_id, versao, texto),
    FOREIGN KEY (tenant_id, minuta_id) REFERENCES minutas (tenant_id, id) ON DELETE CASCADE
);

ALTER TABLE arquivos_minuta
    ADD COLUMN IF NOT EXISTS texto_escondido boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS trecho_escondido text,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_tipo_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_trecho_escondido_check,
    ADD CONSTRAINT arquivos_minuta_tipo_check
        CHECK (tipo IN ('modelo', 'processo', 'timbrado', 'estilo', 'revisao', 'biblioteca')) NOT VALID,
    ADD CONSTRAINT arquivos_minuta_trecho_escondido_check CHECK (char_length(trecho_escondido) <= 500) NOT VALID;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_tipo_check;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_trecho_escondido_check;
-- O documento da Biblioteca deduplica por quem enviou (o item só aceita o arquivo de quem o criou), não pelo escritório.
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_arquivos_minuta_conteudo_novo
    ON arquivos_minuta (tenant_id, contato_id, tipo, sha256) NULLS NOT DISTINCT WHERE tipo NOT IN ('estilo', 'revisao', 'biblioteca');
DROP INDEX CONCURRENTLY IF EXISTS uq_arquivos_minuta_conteudo;
ALTER INDEX IF EXISTS uq_arquivos_minuta_conteudo_novo RENAME TO uq_arquivos_minuta_conteudo;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_arquivos_minuta_biblioteca
    ON arquivos_minuta (tenant_id, criado_por, sha256) WHERE tipo = 'biblioteca';

-- Itens "@" da Biblioteca (documento e peca) que o pedido põe no contexto; o job lê na geração.
ALTER TABLE minutas
    ADD COLUMN IF NOT EXISTS biblioteca_item_ids uuid[] NOT NULL DEFAULT '{}',
    DROP CONSTRAINT IF EXISTS minutas_biblioteca_item_ids_check,
    ADD CONSTRAINT minutas_biblioteca_item_ids_check CHECK (cardinality(biblioteca_item_ids) <= 20) NOT VALID;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_biblioteca_item_ids_check;

-- escritorio ⇔ sem dono; meu e compartilhado têm dono (compartilhado = a equipe vê).
CREATE TABLE IF NOT EXISTS prompts_minuta (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    dono_id            uuid,
    nome               text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 80),
    texto              text        NOT NULL CHECK (char_length(texto) BETWEEN 1 AND 4000),
    modo               text        NOT NULL CHECK (modo IN ('minuta', 'chat', 'analise')),
    escopo             text        NOT NULL CHECK (escopo IN ('meu', 'compartilhado', 'escritorio')),
    chave_idempotencia uuid        NOT NULL,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT prompts_minuta_escopo_dono CHECK ((escopo = 'escritorio') = (dono_id IS NULL)),
    UNIQUE (tenant_id, id),
    CONSTRAINT prompts_minuta_chave_key UNIQUE (tenant_id, chave_idempotencia),
    CONSTRAINT prompts_minuta_nome_key UNIQUE NULLS NOT DISTINCT (tenant_id, dono_id, nome),
    FOREIGN KEY (tenant_id, dono_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);

-- Sem dono = do escritório. A subpasta e o item seguram a pasta (só apaga vazia).
CREATE TABLE IF NOT EXISTS biblioteca_pastas (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    dono_id            uuid,
    pai_id             uuid,
    nome               text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 120),
    chave_idempotencia uuid        NOT NULL,
    criada_em          timestamptz NOT NULL DEFAULT now(),
    atualizada_em      timestamptz NOT NULL DEFAULT now(),
    CHECK (pai_id <> id),
    UNIQUE (tenant_id, id),
    CONSTRAINT biblioteca_pastas_chave_key UNIQUE (tenant_id, chave_idempotencia),
    CONSTRAINT biblioteca_pastas_nome_key UNIQUE NULLS NOT DISTINCT (tenant_id, pai_id, nome),
    FOREIGN KEY (tenant_id, pai_id) REFERENCES biblioteca_pastas (tenant_id, id),
    FOREIGN KEY (tenant_id, dono_id) REFERENCES usuarios (tenant_id, id)
);

-- Uma referência certa por tipo: documento e peca → arquivo; modelo → modelo; prompt → prompt; legislacao → artigo.
CREATE TABLE IF NOT EXISTS biblioteca_itens (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    pasta_id           uuid        NOT NULL,
    tipo               text        NOT NULL CHECK (tipo IN ('documento', 'modelo', 'prompt', 'legislacao', 'peca')),
    nome               text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 160),
    arquivo_id         uuid,
    modelo_id          uuid,
    prompt_id          uuid,
    norma              text        CHECK (char_length(norma) BETWEEN 1 AND 40),
    numero             text        CHECK (char_length(numero) BETWEEN 1 AND 40),
    dono_id            uuid,
    chave_idempotencia uuid        NOT NULL,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT biblioteca_itens_referencia CHECK (
        num_nonnulls(arquivo_id, modelo_id, prompt_id, norma) = 1
        AND (arquivo_id IS NOT NULL) = (tipo IN ('documento', 'peca'))
        AND (modelo_id IS NOT NULL) = (tipo = 'modelo')
        AND (prompt_id IS NOT NULL) = (tipo = 'prompt')
        AND (norma IS NOT NULL) = (tipo = 'legislacao')
        AND (numero IS NOT NULL) = (tipo = 'legislacao')
    ),
    UNIQUE (tenant_id, id),
    CONSTRAINT biblioteca_itens_chave_key UNIQUE (tenant_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, pasta_id) REFERENCES biblioteca_pastas (tenant_id, id),
    FOREIGN KEY (tenant_id, arquivo_id) REFERENCES arquivos_minuta (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, modelo_id) REFERENCES modelos_peca (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, prompt_id) REFERENCES prompts_minuta (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, dono_id) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX IF NOT EXISTS ix_biblioteca_itens_pasta ON biblioteca_itens (tenant_id, pasta_id, nome);
CREATE INDEX IF NOT EXISTS ix_biblioteca_itens_arquivo ON biblioteca_itens (tenant_id, arquivo_id) WHERE arquivo_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS ix_biblioteca_itens_modelo ON biblioteca_itens (tenant_id, modelo_id) WHERE modelo_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS ix_biblioteca_itens_prompt ON biblioteca_itens (tenant_id, prompt_id) WHERE prompt_id IS NOT NULL;

-- Compartilha a pasta (vale para os itens e as subpastas) ou um item, com a equipe inteira ou com um usuário.
CREATE TABLE IF NOT EXISTS biblioteca_compartilhamentos (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    pasta_id   uuid,
    item_id    uuid,
    com        text        NOT NULL CHECK (com IN ('equipe', 'usuario')),
    usuario_id uuid,
    permissao  text        NOT NULL CHECK (permissao IN ('ver', 'editar')),
    criado_em  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT biblioteca_compartilhamentos_alvo CHECK (num_nonnulls(pasta_id, item_id) = 1),
    CONSTRAINT biblioteca_compartilhamentos_com CHECK ((com = 'usuario') = (usuario_id IS NOT NULL)),
    UNIQUE NULLS NOT DISTINCT (tenant_id, pasta_id, item_id, usuario_id),
    FOREIGN KEY (tenant_id, pasta_id) REFERENCES biblioteca_pastas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, item_id) REFERENCES biblioteca_itens (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS ix_biblioteca_compartilhamentos_item
    ON biblioteca_compartilhamentos (tenant_id, item_id) WHERE item_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS ix_biblioteca_compartilhamentos_usuario
    ON biblioteca_compartilhamentos (tenant_id, usuario_id) WHERE usuario_id IS NOT NULL;

-- Nível do usuário numa pasta: 3 dono, 2 editar, 1 ver, 0 sem acesso. O dono e o compartilhamento da pasta valem para
-- as subpastas: o maior nível na pasta e nas ancestrais. UNION (não UNION ALL) para mesmo num ciclo.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION biblioteca_nivel_pasta(p_tenant uuid, p_usuario uuid, p_pasta uuid)
RETURNS integer LANGUAGE sql STABLE AS $$
    WITH RECURSIVE cadeia (id, pai_id, dono_id) AS (
        SELECT id, pai_id, dono_id FROM biblioteca_pastas WHERE tenant_id = p_tenant AND id = p_pasta
        UNION
        SELECT p.id, p.pai_id, p.dono_id FROM cadeia c
        JOIN biblioteca_pastas p ON p.tenant_id = p_tenant AND p.id = c.pai_id
    )
    SELECT coalesce(max(CASE
        WHEN c.dono_id = p_usuario THEN 3
        WHEN s.permissao = 'editar' THEN 2
        WHEN s.permissao = 'ver' THEN 1
        ELSE 0 END), 0)
    FROM cadeia c
    LEFT JOIN biblioteca_compartilhamentos s ON s.tenant_id = p_tenant AND s.pasta_id = c.id
        AND (s.com = 'equipe' OR s.usuario_id = p_usuario)
$$;
-- +goose StatementEnd

-- A pasta está sob a ancestral (ou é ela): o back recusa mover uma pasta para dentro dela mesma.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION biblioteca_pasta_descende(p_tenant uuid, p_pasta uuid, p_ancestral uuid)
RETURNS boolean LANGUAGE sql STABLE AS $$
    WITH RECURSIVE cadeia (id, pai_id) AS (
        SELECT id, pai_id FROM biblioteca_pastas WHERE tenant_id = p_tenant AND id = p_pasta
        UNION
        SELECT p.id, p.pai_id FROM cadeia c
        JOIN biblioteca_pastas p ON p.tenant_id = p_tenant AND p.id = c.pai_id
    )
    SELECT EXISTS (SELECT 1 FROM cadeia WHERE id = p_ancestral)
$$;
-- +goose StatementEnd

-- Nível no item: o maior entre ser dono dele, o compartilhamento dele e o nível na pasta.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION biblioteca_nivel_item(p_tenant uuid, p_usuario uuid, p_item uuid)
RETURNS integer LANGUAGE sql STABLE AS $$
    SELECT greatest(
        CASE WHEN i.dono_id = p_usuario THEN 3 ELSE 0 END,
        biblioteca_nivel_pasta(p_tenant, p_usuario, i.pasta_id),
        (SELECT coalesce(max(CASE WHEN s.permissao = 'editar' THEN 2 ELSE 1 END), 0)
         FROM biblioteca_compartilhamentos s
         WHERE s.tenant_id = p_tenant AND s.item_id = i.id AND (s.com = 'equipe' OR s.usuario_id = p_usuario)))
    FROM biblioteca_itens i WHERE i.tenant_id = p_tenant AND i.id = p_item
$$;
-- +goose StatementEnd

INSERT INTO biblioteca_pastas (tenant_id, nome, chave_idempotencia)
SELECT DISTINCT tenant_id, 'Modelos de peça', uuidv7() FROM modelos_peca WHERE ativo
ON CONFLICT DO NOTHING;

INSERT INTO biblioteca_compartilhamentos (tenant_id, pasta_id, com, permissao)
SELECT tenant_id, id, 'equipe', 'ver' FROM biblioteca_pastas WHERE dono_id IS NULL AND pai_id IS NULL AND nome = 'Modelos de peça'
ON CONFLICT DO NOTHING;

INSERT INTO biblioteca_itens (tenant_id, pasta_id, tipo, nome, modelo_id, chave_idempotencia)
SELECT m.tenant_id, p.id, 'modelo', m.nome, m.id, m.id
FROM modelos_peca m
JOIN biblioteca_pastas p ON p.tenant_id = m.tenant_id AND p.dono_id IS NULL AND p.pai_id IS NULL AND p.nome = 'Modelos de peça'
WHERE m.ativo
ON CONFLICT DO NOTHING;

-- +goose Down
DROP FUNCTION IF EXISTS biblioteca_nivel_item(uuid, uuid, uuid);
DROP FUNCTION IF EXISTS biblioteca_pasta_descende(uuid, uuid, uuid);
DROP FUNCTION IF EXISTS biblioteca_nivel_pasta(uuid, uuid, uuid);
DROP TABLE IF EXISTS biblioteca_compartilhamentos;
DROP TABLE IF EXISTS biblioteca_itens;
DROP TABLE IF EXISTS biblioteca_pastas;
DROP TABLE IF EXISTS prompts_minuta;
ALTER TABLE minutas
    DROP CONSTRAINT IF EXISTS minutas_biblioteca_item_ids_check,
    DROP COLUMN IF EXISTS biblioteca_item_ids;
DELETE FROM arquivos_minuta WHERE tipo = 'biblioteca';
DROP INDEX CONCURRENTLY IF EXISTS uq_arquivos_minuta_biblioteca;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_arquivos_minuta_conteudo_velho
    ON arquivos_minuta (tenant_id, contato_id, tipo, sha256) NULLS NOT DISTINCT WHERE tipo NOT IN ('estilo', 'revisao');
DROP INDEX CONCURRENTLY IF EXISTS uq_arquivos_minuta_conteudo;
ALTER INDEX IF EXISTS uq_arquivos_minuta_conteudo_velho RENAME TO uq_arquivos_minuta_conteudo;
ALTER TABLE arquivos_minuta
    DROP CONSTRAINT IF EXISTS arquivos_minuta_trecho_escondido_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_tipo_check,
    DROP COLUMN IF EXISTS trecho_escondido,
    DROP COLUMN IF EXISTS texto_escondido,
    ADD CONSTRAINT arquivos_minuta_tipo_check CHECK (tipo IN ('modelo', 'processo', 'timbrado', 'estilo', 'revisao')) NOT VALID;
DROP TABLE IF EXISTS citacoes_minuta;
DROP TABLE IF EXISTS alteracoes_minuta;
