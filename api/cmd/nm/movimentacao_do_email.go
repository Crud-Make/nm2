package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// movimentacoesDoEmail faz o e-mail que cita um CNJ virar movimentação do processo (Thiago, 16/12/2026: "esses
// e-mails podem aparecer lá em Movimentações"), com ação desfazível do Caco e aviso ao responsável (advogado do
// cliente, senão o admin). CNJ fora do sistema vira pendência sem_processo só quando o e-mail é de pasta de cliente.
func movimentacoesDoEmail(pool *pgxpool.Pool, modulo *processo.Modulo) func(context.Context, pgtype.UUID, pgtype.UUID, pgtype.UUID, microsoft.Email) {
	registrar := agente.CacoMovimentacaoDoEmail(pool, usuario.New(pool).Nomes)
	return func(ctx context.Context, tenant, admin, cliente pgtype.UUID, e microsoft.Email) {
		criadas, sem, err := modulo.MovimentacoesDoEmail(ctx, tenant, e)
		if err != nil {
			slog.WarnContext(ctx, "movimentação do e-mail", "tenant_id", tenant.String(), "erro", err)
		}
		alvo := cacoproativo.Alvo{Tenant: tenant, Responsavel: admin}
		if cliente.Valid {
			var adv pgtype.UUID
			err := pool.QueryRow(ctx, `SELECT u.id FROM clientes c JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.advogado_id
				AND u.ativo WHERE c.tenant_id = $1 AND c.id = $2`, tenant, cliente).Scan(&adv)
			if err == nil {
				alvo.Responsavel = adv
			} else if !errors.Is(err, pgx.ErrNoRows) {
				slog.WarnContext(ctx, "movimentação do e-mail: responsável", "tenant_id", tenant.String(), "erro", err)
			}
		}
		for _, m := range criadas {
			resumo := fmt.Sprintf("Um e-mail recebido virou movimentação do processo %s.", m.CNJ) // sem o assunto: a equipe toda lê
			if err := registrar(ctx, alvo, m.ID, "email:"+e.ID+":"+m.Processo.String(), resumo); err != nil {
				slog.WarnContext(ctx, "movimentação do e-mail: ação do caco", "tenant_id", tenant.String(), "erro", err)
			}
		}
		if !cliente.Valid {
			return
		}
		for _, cnj := range sem {
			texto := fmt.Sprintf("E-mail cita o processo %s, que não está no sistema.", cnj)
			if _, err := controladoria.RegistrarPendencia(ctx, pool, tenant, cliente, controladoria.Autor{Caco: true}, "sem_processo", texto); err != nil {
				slog.WarnContext(ctx, "movimentação do e-mail: pendência", "tenant_id", tenant.String(), "erro", err)
			}
		}
	}
}
