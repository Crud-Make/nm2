// Package andamentos lê os andamentos dos processos de um cliente para o histórico dele (spec 115, item 14b).
package andamentos

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// Andamento é uma movimentação; Quem é vazio na que chegou por e-mail.
type Andamento struct {
	ProcessoID   pgtype.UUID
	Numero       string
	Resumo, Quem string
	Dia          time.Time // 00:00 UTC, como o banco guarda a data
	RecebidoEm   time.Time
}

// DoCliente devolve, do mais novo ao mais velho, até teto andamentos lançados à mão e até teto vindos por e-mail, com o
// total, dos processos ligados à pasta.
func DoCliente(ctx context.Context, b processo.Banco, tenant, cliente pgtype.UUID, teto int32) ([]Andamento, int, error) {
	linhas, err := db.New(b).AndamentosDoCliente(ctx, db.AndamentosDoClienteParams{TenantID: tenant, ClienteID: cliente, Teto: teto})
	if err != nil {
		return nil, 0, fmt.Errorf("andamentos do cliente: %w", err)
	}
	total, as := 0, make([]Andamento, len(linhas))
	for i, l := range linhas {
		total = int(l.Total)
		as[i] = Andamento{ProcessoID: l.ProcessoID, Numero: processo.FormatarCNJ(l.NumeroCnj), Resumo: l.Resumo, Quem: l.Quem,
			Dia: l.DataMovimento.Time, RecebidoEm: l.RecebidoEm.Time}
	}
	return as, total, nil
}
