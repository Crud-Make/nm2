package main

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// servicoDeCalculosParaCaco é o serviço de cálculos (spec 094) que o Processos da equipe usa nas ferramentas de cálculo.
func servicoDeCalculosParaCaco(cfg config.Config, pool *pgxpool.Pool, m modulos) processos.Calculos {
	return servicoDeCalculos(pool, m, midiasDoCaco(cfg, pool))
}
