package processo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// PrazoDoCliente é o prazo não cumprido de um processo da pasta; NumeroCNJ já formatado.
type PrazoDoCliente struct {
	ID         pgtype.UUID
	ProcessoID pgtype.UUID
	NumeroCNJ  string
	DataLimite time.Time
}

// PrazosEmAbertoDoCliente lista os prazos em aberto dos processos dos contatos da pasta (spec 044, R2).
func PrazosEmAbertoDoCliente(ctx context.Context, b Banco, tenantID, clienteID pgtype.UUID) ([]PrazoDoCliente, error) {
	linhas, err := db.New(b).PrazosEmAbertoDoCliente(ctx, db.PrazosEmAbertoDoClienteParams{TenantID: tenantID, ClienteID: clienteID})
	if err != nil {
		return nil, fmt.Errorf("prazos do cliente: %w", err)
	}
	lista := make([]PrazoDoCliente, len(linhas))
	for i, l := range linhas {
		lista[i] = PrazoDoCliente{ID: l.ID, ProcessoID: l.ProcessoID, NumeroCNJ: FormatarCNJ(l.NumeroCnj), DataLimite: l.DataLimite.Time}
	}
	return lista, nil
}

// DiasUteisAte conta os dias úteis depois de hoje até o limite (0 = vence hoje ou já venceu).
func DiasUteisAte(hoje, limite time.Time) int { return diasUteisAte(hoje, limite) }
