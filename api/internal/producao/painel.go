package producao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// Peticoes é quantas petições finalizadas a pessoa produziu (spec 049-B; PainelJuridico.tsx:198-205).
type Peticoes struct {
	AutorID pgtype.UUID
	Total   int64
}

// PeticoesPorAutor conta as petições finalizadas por autor; autor zero traz as de todos (admin).
func PeticoesPorAutor(ctx context.Context, b Banco, tenant, autor pgtype.UUID) ([]Peticoes, error) {
	linhas, err := db.New(b).PeticoesPorAutor(ctx, db.PeticoesPorAutorParams{TenantID: tenant, AutorID: autor})
	if err != nil {
		return nil, fmt.Errorf("petições por autor: %w", err)
	}
	out := make([]Peticoes, len(linhas))
	for i, l := range linhas {
		out[i] = Peticoes{AutorID: l.AutorID, Total: l.Total}
	}
	return out, nil
}

// ContarEmProducao é o "Em produção" do painel de processos (spec 042 cenário 8): peça em rascunho ligada a
// movimentação. O processo não lê a tabela da produção; recebe esta função (decisão 003).
func ContarEmProducao(ctx context.Context, b Banco, tenant pgtype.UUID) (int, error) {
	total, err := db.New(b).ContarEmProducao(ctx, tenant)
	if err != nil {
		return 0, fmt.Errorf("contar em produção: %w", err)
	}
	return int(total), nil
}

// ContadorDoPainel liga ContarEmProducao ao painel de processos.
func ContadorDoPainel(b Banco) processo.ContadorDeProducao {
	return func(ctx context.Context, tenant pgtype.UUID) (int, error) { return ContarEmProducao(ctx, b, tenant) }
}
