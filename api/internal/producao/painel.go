package producao

import (
	"context"
	"fmt"
	"time"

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

// PeticoesNoPeriodo conta, por autor, as petições finalizadas em [de, ate) (ranking da semana, spec 095).
func PeticoesNoPeriodo(ctx context.Context, b Banco, tenant pgtype.UUID, de, ate time.Time) ([]Peticoes, error) {
	linhas, err := db.New(b).PeticoesFinalizadasNoPeriodo(ctx, db.PeticoesFinalizadasNoPeriodoParams{
		TenantID: tenant, De: pgtype.Timestamptz{Time: de, Valid: true}, Ate: pgtype.Timestamptz{Time: ate, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("petições no período: %w", err)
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

// ContarProtocoladas é o "Protocoladas" do painel (042 cenário 8, decisão de 05/11 na 034): peças protocoladas
// no período; de e ate inválidos = tudo.
func ContarProtocoladas(ctx context.Context, b Banco, tenant pgtype.UUID, de, ate pgtype.Date) (int, error) {
	total, err := db.New(b).ContarProtocoladas(ctx, db.ContarProtocoladasParams{TenantID: tenant, De: de, Ate: ate})
	if err != nil {
		return 0, fmt.Errorf("contar protocoladas: %w", err)
	}
	return int(total), nil
}

// ContadorDoPainel liga as contagens da produção ao painel de processos.
func ContadorDoPainel(b Banco) processo.ContadorDeProducao {
	return func(ctx context.Context, tenant pgtype.UUID, de, ate pgtype.Date) (processo.Producao, error) {
		em, err := ContarEmProducao(ctx, b, tenant)
		if err != nil {
			return processo.Producao{}, err
		}
		prot, err := ContarProtocoladas(ctx, b, tenant, de, ate)
		return processo.Producao{EmProducao: em, Protocoladas: prot}, err
	}
}
