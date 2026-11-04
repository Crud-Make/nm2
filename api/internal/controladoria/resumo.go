package controladoria

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Resumo são os números do topo da carteira (cenário 4), com os documentos pendentes do barema.
type Resumo struct {
	Total               int64 `json:"total"`
	Ativas              int64 `json:"ativas"`
	DocumentosPendentes int64 `json:"documentosPendentes"`
}

// Resumir conta as pastas do tenant numa consulta só.
func Resumir(ctx context.Context, b Banco, tenantID pgtype.UUID) (Resumo, error) {
	r, err := db.New(b).ResumirClientes(ctx, tenantID)
	if err != nil {
		return Resumo{}, fmt.Errorf("resumir clientes: %w", err)
	}
	return Resumo{Total: r.Total, Ativas: r.Ativas, DocumentosPendentes: r.DocumentosPendentes}, nil
}

func resumoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		res, err := Resumir(r.Context(), b, tenant)
		if err != nil {
			falhar(w, r, "resumir clientes", err)
			return
		}
		responder(w, http.StatusOK, res)
	}
}
