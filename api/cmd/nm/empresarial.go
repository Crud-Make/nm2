package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/marketing"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/temporeal"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Empresarial: financeiro, funil, painel, marketing e chat (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return rotasDoEmpresarial(d.usuarios, d.pool, d.m.hub, montarParecer(d.cfg, d.pool, d.m.modelo))
	})
}

// rotasDoEmpresarial são as rotas dos módulos do Empresarial (specs 036 a 041).
func rotasDoEmpresarial(usuarios *usuario.Modulo, pool *pgxpool.Pool, hub *temporeal.Hub, parecer *funil.Parecerista) []rota.Rota {
	rotas := financeiro.Rotas(usuarios.Validador(), pool)
	rotas = append(rotas, funil.Rotas(usuarios.Validador(), pool, agente.CancelarRetornosDoContato)...)
	rotas = append(rotas, funil.RotasParecer(usuarios.Validador(), parecer)...)
	rotas = append(rotas, painel.Rotas(usuarios.Validador(), pool, usuarios.Nomes)...)
	rotas = append(rotas, painel.RotasLembretes(usuarios.Validador(), pool)...)
	rotas = append(rotas, marketing.Rotas(usuarios.Validador(), pool)...)
	rotas = append(rotas, chat.Rotas(usuarios.Validador(), pool, usuarios.Nomes)...)
	return append(rotas, chat.RotasPainel(usuarios.Validador(), pool, usuarios.Nomes, usuarios.IDsDaEquipe, hub)...)
}

// montarParecer liga o parecer do contato (spec 036-C) ao provedor do agente (chave da spec 025) e ao teto (spec 023) e ao cadastro do Atendimento (spec 029).
func montarParecer(cfg config.Config, pool *pgxpool.Pool, modelo ia.Modelo) *funil.Parecerista {
	return funil.NovoParecerista(pool, modelo, funil.Teto{
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "parecer", centavos)
		},
	}, func(ctx context.Context, tenant pgtype.UUID) (string, error) {
		return agente.CadastroDoAtendimento(ctx, pool, tenant)
	})
}

// montarFundamentador liga a Fundamentação (spec 034-B) à chave da plataforma (025) e ao teto do mês (023).
func montarFundamentador(cfg config.Config, pool *pgxpool.Pool, modelo ia.Modelo) *producao.Fundamentador {
	return producao.NovoFundamentador(pool, modelo, producao.Teto{
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "fundamentacao", centavos)
		},
	}).Tarjando(func() producao.Tarjador { return minutas.NovaTarja() })
}
