-- O resumo de IA do painel do escritório é lido por quem não vê todo espaço. sem_privado diz que a geração deixou os
-- espaços privados de fora; o que já estava guardado pode citar tarefa privada e fica false: só gestor e admin leem.

-- +goose Up
ALTER TABLE paineis_resumos ADD COLUMN sem_privado boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE paineis_resumos DROP COLUMN sem_privado;
