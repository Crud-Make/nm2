package main

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/processos"
)

// servicoDeCalculosParaCaco é o serviço de cálculos (spec 094) que o Processos da equipe usa nas ferramentas de cálculo.
// PROVISÓRIO até a integração com calculo.Servico: nil faz as ferramentas responderem "cálculos indisponíveis".
func servicoDeCalculosParaCaco(*pgxpool.Pool, modulos) processos.Calculos { return nil }
