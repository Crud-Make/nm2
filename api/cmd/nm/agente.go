package main

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/nicho/advocacia"
)

// nichoAdvocacia são as instruções prontas que todo escritório recebe hoje (spec 018, cenário 26).
func nichoAdvocacia() agente.Nicho {
	return agente.Nicho{Atendimento: advocacia.Atendimento, Operador: advocacia.Operador, Palavras: advocacia.Palavras()}
}

// montarModelo liga o provedor de IA (decisão 010). Sem ANTHROPIC_API_KEY o servidor sobe e cada turno cai em
// "A chave da IA foi recusada": aviso na Central e a conversa passa à equipe, nunca silêncio (spec 018, cenário 12).
func montarModelo(cfg config.Config) ia.Modelo {
	// Sem Client.Timeout: o prazo de 120 s é por chamada, pelo contexto (ia.PrazoChamada).
	return ia.NovoAnthropic(cfg.AnthropicAPIKey, &http.Client{})
}

// ligarAgentes registra o turno do Atendimento e o fechamento do Operador (spec 018).
func ligarAgentes(workers *river.Workers, pool *pgxpool.Pool, m modulos) {
	river.AddWorker(workers, agente.NewTurno(agente.Dependencias{
		Pool: pool, Modelo: m.modelo, Conversas: m.conversas, Agenda: m.agenda, Conhecimento: baseDoAgente{m.base},
	}))
	river.AddWorker(workers, agente.NewFechador(pool, m.modelo))
}
