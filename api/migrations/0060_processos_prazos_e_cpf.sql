-- Spec 026 ("Dados"). Donos: processo (processos, movimentacoes, leituras_movimentacao, prazos), contato (cpf_hash,
-- cpf_final), conversa (colunas do CPF em conversas), agente (papéis novos).
-- Colunas novas são nulas ou têm padrão constante (o ALTER não reescreve a tabela, sql-altertable.md:308). O SET NOT
-- NULL de data_movimento, os CHECKs e os UNIQUE (tenant_id, id) leem processos e movimentacoes inteiras sob bloqueio:
-- as tabelas são da spec 004, ainda pequenas, e o lock_timeout do Aplicar desiste em vez de travar.
-- As FKs compostas novas (tenant_id, contato_id) e (tenant_id, processo_id) garantem no banco que processo, contato e
-- movimentação são do mesmo escritório.

-- +goose Up
-- ligado_por: como o cliente foi achado; quem ligou antes desta spec foi a equipe (LigarProcesso).
-- parado_avisado_em: o aviso de parado já saiu depois da última movimentação (cenário 10).
ALTER TABLE processos
    ADD COLUMN area                text,
    ADD COLUMN parte_contraria     text,
    ADD COLUMN situacao            text    NOT NULL DEFAULT 'ativo' CHECK (situacao IN ('ativo', 'suspenso', 'arquivado')),
    ADD COLUMN segredo_justica     boolean NOT NULL DEFAULT false,
    ADD COLUMN ligado_por          text    NOT NULL DEFAULT 'ninguem'
        CHECK (ligado_por IN ('equipe', 'agente_cpf', 'agente_nome', 'email', 'ninguem')),
    ADD COLUMN parado_avisado_em   timestamptz,
    ADD COLUMN criado_por          uuid,
    ADD UNIQUE (tenant_id, id),
    ADD FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    ADD FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id);
UPDATE processos SET ligado_por = 'equipe' WHERE contato_id IS NOT NULL;
ALTER TABLE processos ADD CHECK ((ligado_por = 'ninguem') = (contato_id IS NULL));

-- A manual não tem e-mail: o UNIQUE (tenant_id, email_id_externo) de 0021 segue valendo só para o e-mail, porque nulos
-- não se repetem num único (indexes-unique.md:15) e o CHECK obriga o id do e-mail exatamente quando origem = 'email'.
-- data_movimento das existentes: o dia do recebimento em São Paulo.
ALTER TABLE movimentacoes
    ADD COLUMN origem         text NOT NULL DEFAULT 'email' CHECK (origem IN ('email', 'manual')),
    ADD COLUMN data_movimento date,
    ADD COLUMN criado_por     uuid,
    ALTER COLUMN email_id_externo DROP NOT NULL,
    ALTER COLUMN remetente DROP NOT NULL,
    ALTER COLUMN assunto DROP NOT NULL,
    ADD UNIQUE (tenant_id, id),
    ADD FOREIGN KEY (tenant_id, processo_id) REFERENCES processos (tenant_id, id),
    ADD FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id);
UPDATE movimentacoes SET data_movimento = (recebido_em AT TIME ZONE 'America/Sao_Paulo')::date;
ALTER TABLE movimentacoes
    ALTER COLUMN origem DROP DEFAULT,
    ALTER COLUMN data_movimento SET NOT NULL,
    ADD CHECK ((origem = 'email') = (email_id_externo IS NOT NULL AND remetente IS NOT NULL AND assunto IS NOT NULL)),
    ADD CHECK (origem = 'email' OR criado_por IS NOT NULL);
-- Linha do tempo e "última movimentação real" (cenários 3 e 4): a maior data de movimentação do processo.
CREATE INDEX idx_movimentacoes_tenant_id_processo_id_data_movimento
    ON movimentacoes (tenant_id, processo_id, data_movimento DESC, id DESC);

-- Uma leitura por movimentação (cenário 28). editada_por nulo = do agente; preenchido = a equipe corrigiu e nova
-- leitura não sobrescreve (cenário 29). "a_conferir" guarda o que houver, sem exigir tipo nem resumos (cenário 26).
CREATE TABLE leituras_movimentacao (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    movimentacao_id uuid        NOT NULL,
    situacao        text        NOT NULL CHECK (situacao IN ('lida', 'a_conferir')),
    tipo            text        CHECK (tipo IN ('decisao', 'despacho', 'sentenca', 'acordao', 'audiencia_marcada',
                                                'intimacao', 'juntada', 'outro')),
    resumo_equipe   text,
    resumo_cliente  text,
    editada_por     uuid,
    avisada_em      timestamptz,
    modelo          text,
    tokens_entrada  integer     NOT NULL DEFAULT 0 CHECK (tokens_entrada >= 0),
    tokens_saida    integer     NOT NULL DEFAULT 0 CHECK (tokens_saida >= 0),
    custo_centavos  numeric     NOT NULL DEFAULT 0 CHECK (custo_centavos >= 0),
    criada_em       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, movimentacao_id),
    CHECK (situacao = 'a_conferir' OR (tipo IS NOT NULL AND resumo_equipe IS NOT NULL AND resumo_cliente IS NOT NULL)),
    FOREIGN KEY (tenant_id, movimentacao_id) REFERENCES movimentacoes (tenant_id, id),
    FOREIGN KEY (tenant_id, editada_por) REFERENCES usuarios (tenant_id, id)
);
-- Os pendentes do Aviso ao cliente (cenários 30 e 35).
CREATE INDEX idx_leituras_movimentacao_tenant_id_nao_avisadas ON leituras_movimentacao (tenant_id, criada_em)
    WHERE situacao = 'lida' AND avisada_em IS NULL;

-- Um prazo por movimentação (cenário 22). criado_por nulo = do Leitor; a equipe vence (cenário 29).
-- avisado_antes e avisado_no_dia: cada aviso sai uma vez, por update condicional (cenário 9).
CREATE TABLE prazos (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    movimentacao_id uuid        NOT NULL,
    dias            integer     NOT NULL CHECK (dias BETWEEN 1 AND 180),
    corrido         boolean     NOT NULL,
    data_limite     date        NOT NULL,
    cumprido_em     timestamptz,
    avisado_antes   boolean     NOT NULL DEFAULT false,
    avisado_no_dia  boolean     NOT NULL DEFAULT false,
    criado_por      uuid,
    criado_em       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, movimentacao_id),
    FOREIGN KEY (tenant_id, movimentacao_id) REFERENCES movimentacoes (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_prazos_tenant_id_data_limite ON prazos (tenant_id, data_limite);

-- CPF só como HMAC-SHA256 (32 bytes) e os 2 últimos dígitos (cenário 11). Não é único: a mesma pessoa pode ter um
-- contato por canal.
ALTER TABLE contatos
    ADD COLUMN cpf_hash  bytea CHECK (octet_length(cpf_hash) = 32),
    ADD COLUMN cpf_final text  CHECK (cpf_final ~ '^[0-9]{2}$'),
    ADD CHECK ((cpf_hash IS NULL) = (cpf_final IS NULL));
CREATE INDEX idx_contatos_tenant_id_cpf_hash ON contatos (tenant_id, cpf_hash) WHERE cpf_hash IS NOT NULL;

-- Nome completo comparado sem acento, sem caixa e com espaços únicos (cenário 29a). translate antes de lower: o lower
-- só precisa dar conta do ASCII, qualquer que seja a collation. IMMUTABLE: o mesmo texto dá sempre o mesmo resultado.
-- +goose StatementBegin
CREATE FUNCTION nome_normalizado(nome text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    RETURN regexp_replace(btrim(lower(translate(nome,
        'ÁÀÂÃÄÉÈÊËÍÌÎÏÓÒÔÕÖÚÙÛÜÇÑáàâãäéèêëíìîïóòôõöúùûüçñ',
        'AAAAAEEEEIIIIOOOOOUUUUCNaaaaaeeeeiiiiooooouuuucn'))), '\s+', ' ', 'g');
-- +goose StatementEnd

-- Cenários 12 e 13: confirmado por 30 dias; na 3ª errada, bloqueado até o fim do dia (São Paulo) e a contagem recomeça.
ALTER TABLE conversas
    ADD COLUMN cpf_confirmado_ate timestamptz,
    ADD COLUMN tentativas_cpf     integer NOT NULL DEFAULT 0 CHECK (tentativas_cpf BETWEEN 0 AND 2),
    ADD COLUMN cpf_bloqueado_ate  timestamptz;

ALTER TABLE agentes
    DROP CONSTRAINT agentes_papel_check,
    ADD CONSTRAINT agentes_papel_check
        CHECK (papel IN ('atendimento', 'operador', 'leitor_movimentacoes', 'aviso_cliente'));

-- +goose Down
ALTER TABLE agentes
    DROP CONSTRAINT agentes_papel_check,
    ADD CONSTRAINT agentes_papel_check CHECK (papel IN ('atendimento', 'operador'));
ALTER TABLE conversas DROP COLUMN cpf_bloqueado_ate, DROP COLUMN tentativas_cpf, DROP COLUMN cpf_confirmado_ate;
DROP FUNCTION nome_normalizado(text);
DROP INDEX idx_contatos_tenant_id_cpf_hash;
ALTER TABLE contatos DROP COLUMN cpf_final, DROP COLUMN cpf_hash;
DROP TABLE prazos;
DROP TABLE leituras_movimentacao;
DROP INDEX idx_movimentacoes_tenant_id_processo_id_data_movimento;
DELETE FROM movimentacoes WHERE origem = 'manual';
ALTER TABLE movimentacoes
    DROP CONSTRAINT movimentacoes_tenant_id_processo_id_fkey,
    DROP CONSTRAINT movimentacoes_tenant_id_id_key,
    DROP COLUMN criado_por, DROP COLUMN data_movimento, DROP COLUMN origem,
    ALTER COLUMN email_id_externo SET NOT NULL,
    ALTER COLUMN remetente SET NOT NULL,
    ALTER COLUMN assunto SET NOT NULL;
ALTER TABLE processos
    DROP CONSTRAINT processos_tenant_id_contato_id_fkey,
    DROP CONSTRAINT processos_tenant_id_id_key,
    DROP COLUMN criado_por, DROP COLUMN parado_avisado_em, DROP COLUMN ligado_por,
    DROP COLUMN segredo_justica, DROP COLUMN situacao, DROP COLUMN parte_contraria, DROP COLUMN area;
