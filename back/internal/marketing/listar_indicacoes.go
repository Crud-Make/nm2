package marketing

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/marketing/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// PaginaIndicacoes é uma página das indicações com o total do escritório.
type PaginaIndicacoes struct {
	Itens []Indicacao `json:"itens"`
	Total int64       `json:"total"`
}

// ListarIndicacoes devolve as indicações do tenant, mais novas primeiro.
func ListarIndicacoes(ctx context.Context, b Banco, tenant pgtype.UUID, pagina int32) (PaginaIndicacoes, error) {
	q := db.New(b)
	total, err := q.ContarIndicacoes(ctx, tenant)
	if err != nil {
		return PaginaIndicacoes{}, fmt.Errorf("contar indicações: %w", err)
	}
	linhas, err := q.ListarIndicacoes(ctx, db.ListarIndicacoesParams{
		TenantID: tenant, Limite: porPagina, Deslocamento: (pagina - 1) * porPagina,
	})
	if err != nil {
		return PaginaIndicacoes{}, fmt.Errorf("listar indicações: %w", err)
	}
	p := PaginaIndicacoes{Itens: make([]Indicacao, 0, len(linhas)), Total: total}
	for _, l := range linhas {
		p.Itens = append(p.Itens, indicacaoDe(l))
	}
	return p, nil
}

func listarIndicacoesHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pagina, ok := paginaDaURL(r)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Página inválida")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := ListarIndicacoes(r.Context(), b, tenant, pagina)
		if err != nil {
			falhar(w, r, "listar indicações", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
