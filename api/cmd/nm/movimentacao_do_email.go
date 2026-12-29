package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// movimentacoesDoEmail liga processo.TratarEmail à ação do Caco e à pendência da controladoria.
func movimentacoesDoEmail(pool *pgxpool.Pool, modulo *processo.Modulo) func(context.Context, pgtype.UUID, pgtype.UUID, pgtype.UUID, microsoft.Email) {
	registrar := agente.CacoMovimentacaoDoEmail(pool, usuario.New(pool).Nomes)
	portas := processo.PortasDoEmail{
		RegistrarAcao: func(ctx context.Context, tenant, responsavel, mov pgtype.UUID, chave, resumo string) error {
			return registrar(ctx, cacoproativo.Alvo{Tenant: tenant, Responsavel: responsavel}, mov, chave, resumo)
		},
		AbrirPendencia: func(ctx context.Context, tenant, cliente pgtype.UUID, texto string) error {
			_, err := controladoria.RegistrarPendencia(ctx, pool, tenant, cliente, controladoria.Autor{Caco: true}, "sem_processo", texto)
			return err
		},
	}
	return func(ctx context.Context, tenant, admin, cliente pgtype.UUID, e microsoft.Email) {
		modulo.TratarEmail(ctx, tenant, admin, cliente, e, portas)
	}
}
