package processo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// PortasDoEmail liga o e-mail que cita processo ao Caco e à controladoria.
type PortasDoEmail struct {
	// RegistrarAcao grava a movimentação como ação desfazível do Caco e avisa o responsável.
	RegistrarAcao func(ctx context.Context, tenant, responsavel, movimentacao pgtype.UUID, chave, resumo string) error
	// AbrirPendencia abre a pendência sem_processo na pasta do cliente.
	AbrirPendencia func(ctx context.Context, tenant, cliente pgtype.UUID, texto string) error
}

// TratarEmail faz o e-mail que cita um CNJ virar movimentação do processo (Thiago, 16/12/2026: "esses e-mails podem
// aparecer lá em Movimentações"), com ação desfazível do Caco e aviso ao responsável (advogado do cliente, senão o
// admin). CNJ fora do sistema vira pendência sem_processo só quando o e-mail é de pasta de cliente.
func (m *Modulo) TratarEmail(ctx context.Context, tenant, admin, cliente pgtype.UUID, e microsoft.Email, p PortasDoEmail) {
	criadas, sem, err := m.MovimentacoesDoEmail(ctx, tenant, e)
	if err != nil {
		slog.WarnContext(ctx, "movimentação do e-mail", "tenant_id", tenant.String(), "erro", err)
	}
	responsavel := admin
	if cliente.Valid {
		adv, err := db.New(m.pool).AdvogadoAtivoDoCliente(ctx, db.AdvogadoAtivoDoClienteParams{TenantID: tenant, ClienteID: cliente})
		if err == nil {
			responsavel = adv
		} else if !errors.Is(err, pgx.ErrNoRows) {
			slog.WarnContext(ctx, "movimentação do e-mail: responsável", "tenant_id", tenant.String(), "erro", err)
		}
	}
	for _, c := range criadas {
		resumo := fmt.Sprintf("Um e-mail recebido virou movimentação do processo %s.", c.CNJ) // sem o assunto: a equipe toda lê
		if err := p.RegistrarAcao(ctx, tenant, responsavel, c.ID, "email:"+e.ID+":"+c.Processo.String(), resumo); err != nil {
			slog.WarnContext(ctx, "movimentação do e-mail: ação do caco", "tenant_id", tenant.String(), "erro", err)
		}
	}
	if !cliente.Valid {
		return
	}
	for _, cnj := range sem {
		texto := fmt.Sprintf("E-mail cita o processo %s, que não está no sistema.", cnj)
		if err := p.AbrirPendencia(ctx, tenant, cliente, texto); err != nil {
			slog.WarnContext(ctx, "movimentação do e-mail: pendência", "tenant_id", tenant.String(), "erro", err)
		}
	}
}
