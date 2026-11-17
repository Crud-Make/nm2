package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/financas"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// montarInterno liga o agente da equipe (spec 057): os três agentes de domínio com o modelo da plataforma (025) e o
// teto do mês (023).
func montarInterno(cfg config.Config, pool *pgxpool.Pool, m modulos) *orquestrador.Interno {
	usuarios := usuario.New(pool)
	donos := tarefa.Donos{Nomes: usuarios.Nomes}
	agentes := orquestrador.Agentes{
		Financeiro: financas.New(pool, m.modelo),
		Analise:    analise.New(pool, usuarios.Nomes, m.modelo),
		Tarefas:    tarefas.NovaConversa(pool, donos, usuarios.Equipe, m.ligacoes, m.modelo),
	}
	return orquestrador.NovoInterno(pool, m.modelo, orquestrador.Teto{
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, centavos)
		},
	}, agentes, orquestrador.Pessoas{Identidade: usuarios.Identidade, Donos: donos})
}
