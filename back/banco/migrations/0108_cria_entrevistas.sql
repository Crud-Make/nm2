-- Spec 048 parte b/c ("Dados"). Dono: recrutamento. Entrevista agendada, a transcrição e a avaliação da IA.
-- criado_por NULL: o agente agendou pela ferramenta. Apagar a tarefa (spec 045) só zera o vínculo; apagar o candidato apaga as entrevistas.

-- +goose Up
CREATE TABLE entrevistas (
    id                 uuid         PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid         NOT NULL REFERENCES tenants (id),
    candidato_id       uuid         NOT NULL,
    inicio             timestamptz  NOT NULL,
    fim                timestamptz  NOT NULL,
    link_reuniao       text         NOT NULL CHECK (link_reuniao ~ '^https://'),
    tarefa_id          uuid,
    transcricao        text         CHECK (octet_length(transcricao) <= 204800),
    avaliacao          jsonb,
    nota_geral         numeric(3,1) CHECK (nota_geral BETWEEN 0 AND 10),
    situacao_avaliacao text         NOT NULL DEFAULT 'pendente'
                                    CHECK (situacao_avaliacao IN ('pendente', 'pronta', 'falhou')),
    criado_por         uuid,
    criado_em          timestamptz  NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    CHECK (fim > inicio),
    CHECK (situacao_avaliacao <> 'pronta' OR (avaliacao IS NOT NULL AND nota_geral IS NOT NULL)),
    FOREIGN KEY (tenant_id, candidato_id) REFERENCES candidatos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE SET NULL (tarefa_id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);

CREATE INDEX entrevistas_tenant_candidato_inicio ON entrevistas (tenant_id, candidato_id, inicio DESC);

-- +goose Down
DROP TABLE entrevistas;
