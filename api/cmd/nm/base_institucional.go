package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// baseInstitucional é o material do escritório que toda área do Caco recebe (spec 103), com os filtros do acervo: a
// visão de quem pergunta, a correção que cita tarefa privada e a credencial mascarada.
func baseInstitucional(pool *pgxpool.Pool, base *conhecimento.Servico) orquestrador.BuscarBase {
	buscar := semCorrecaoPrivada(pool, func(ctx context.Context, tenant, _ pgtype.UUID, pergunta string, limite int) (conhecimento.Resultado, error) {
		return base.BuscarInstitucional(ctx, tenant, pergunta, limite)
	})
	return func(ctx context.Context, quem sessao.Identidade, pergunta string) ([]acervo.Trecho, error) {
		ts, err := trechosDaBase(comVisao(ctx, quem), pool, buscar, quem.TenantID, pgtype.UUID{}, cortar(pergunta, 1000))
		if err != nil {
			return nil, err
		}
		for i := range ts {
			ts[i].Conteudo = conhecimento.MascararCredenciais(ts[i].Conteudo)
		}
		return ts, nil
	}
}

// cortar limita o texto a n caracteres.
func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
