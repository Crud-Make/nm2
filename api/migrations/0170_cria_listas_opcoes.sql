-- +goose Up
-- Listas da plataforma (do NM ONE, organizacao_opcoes): as opções de cada lista por tenant, que o admin renomeia,
-- liga/desliga, reordena e acrescenta. As opções padrão entram na primeira leitura de cada lista (listas.Listar).
CREATE TABLE listas_opcoes (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    tipo text NOT NULL CHECK (tipo IN ('area_direito', 'tipo_audiencia', 'motivo_perda')),
    chave text NOT NULL CHECK (chave ~ '^[a-z0-9_]{1,60}$'),
    rotulo text NOT NULL CHECK (length(rotulo) BETWEEN 1 AND 80),
    ordem integer NOT NULL DEFAULT 0,
    ativa boolean NOT NULL DEFAULT true,
    propria boolean NOT NULL DEFAULT false,
    criado_em timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, tipo, chave)
);

-- +goose Down
DROP TABLE listas_opcoes;
