package processo

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

// ContagemPorAdvogado é a linha do painel por advogado; Advogado nulo = processos sem advogado.
type ContagemPorAdvogado struct {
	Advogado  *Cliente
	Pendentes int32
	Total     int32
}

// MovimentacoesPorAdvogado conta as pendentes de ciência e o total por advogado do processo.
func MovimentacoesPorAdvogado(ctx context.Context, b Banco, tenantID pgtype.UUID) ([]ContagemPorAdvogado, error) {
	linhas, err := db.New(b).MovimentacoesPorAdvogado(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("movimentações por advogado: %w", err)
	}
	cs := make([]ContagemPorAdvogado, len(linhas))
	for i, l := range linhas {
		cs[i] = ContagemPorAdvogado{Advogado: pessoaDe(l.AdvogadoID, l.AdvogadoNome), Pendentes: l.Pendentes, Total: l.Total}
	}
	return cs, nil
}

func porAdvogadoHTTP(b Banco) http.HandlerFunc {
	type item struct {
		Advogado  *clienteJSON `json:"advogado,omitempty"`
		Pendentes int32        `json:"pendentes"`
		Total     int32        `json:"total"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		cs, err := MovimentacoesPorAdvogado(r.Context(), b, tenant)
		if err != nil {
			falhar(w, r, "movimentações por advogado", err)
			return
		}
		itens := make([]item, len(cs))
		for i, c := range cs {
			itens[i] = item{Pendentes: c.Pendentes, Total: c.Total}
			if a := c.Advogado; a != nil {
				itens[i].Advogado = &clienteJSON{ID: a.ID.String(), Nome: a.Nome}
			}
		}
		responder(w, map[string]any{"itens": itens})
	}
}
