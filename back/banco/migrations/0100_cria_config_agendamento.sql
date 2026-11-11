-- Spec 047 parte A ("Dados"). Dono: agenda. Configuração do agendamento público por escritório (antes fixa no NM ONE).

-- +goose Up
CREATE TABLE config_agendamento (
    tenant_id           uuid        PRIMARY KEY REFERENCES tenants (id),
    endereco            text        NOT NULL DEFAULT '',
    nome_escritorio     text        NOT NULL DEFAULT '',
    dias_semana         int[]       NOT NULL DEFAULT '{1,2,3,4,5}' CHECK (dias_semana <@ '{0,1,2,3,4,5,6}'),
    abre                time        NOT NULL DEFAULT '08:00',
    fecha               time        NOT NULL DEFAULT '17:00',
    pausa_inicio        time        DEFAULT '12:00',
    pausa_fim           time        DEFAULT '13:00',
    preferido           jsonb       NOT NULL DEFAULT '[]',
    duracao_min         int         NOT NULL DEFAULT 30 CHECK (duracao_min BETWEEN 5 AND 480),
    antecedencia_min    int         NOT NULL DEFAULT 60 CHECK (antecedencia_min >= 0),
    horizonte_dias      int         NOT NULL DEFAULT 10 CHECK (horizonte_dias BETWEEN 1 AND 60),
    template_confirmacao text,
    atualizado_por      uuid,
    atualizado_em       timestamptz NOT NULL DEFAULT now(),
    CHECK (abre < fecha),
    CHECK ((pausa_inicio IS NULL) = (pausa_fim IS NULL) AND (pausa_inicio IS NULL OR pausa_inicio < pausa_fim)),
    FOREIGN KEY (tenant_id, atualizado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (atualizado_por)
);

-- +goose Down
DROP TABLE config_agendamento;
