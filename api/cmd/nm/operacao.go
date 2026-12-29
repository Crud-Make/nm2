package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// novoOperador liga a leitura da operação (spec 110) às consultas e aos retornos do agente e às reuniões da agenda.
func novoOperador(pool *pgxpool.Pool, u *usuario.Modulo, ag *agenda.Modulo) *painel.Operador {
	return &painel.Operador{Banco: pool, Equipe: u.Equipe, Reunioes: ag.ReunioesDoPeriodo,
		Consultas: func(ctx context.Context, t pgtype.UUID) ([]conversa.Espera, error) {
			return agente.ConsultasAguardandoEquipe(ctx, pool, t)
		},
		Retornos: func(ctx context.Context, t pgtype.UUID, ate time.Time) ([]conversa.Espera, error) {
			return agente.RetornosVivosAte(ctx, pool, t, ate)
		}}
}
