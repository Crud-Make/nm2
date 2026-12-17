package controladoria

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Resumo são os números do topo da carteira (cenário 4) e dos três cartões da spec 087.
type Resumo struct {
	Total               int64 `json:"total"`
	Ativas              int64 `json:"ativas"`
	DocumentosPendentes int64 `json:"documentosPendentes"`
	AudienciaMarcada    int64 `json:"audienciaMarcada"`
	PrazosFatais        int64 `json:"prazosFatais"`
	// Cartões da spec 087.
	FinalizadasSemana          int64 `json:"finalizadasSemana"`
	FinalizadasSemanaPassada   int64 `json:"finalizadasSemanaPassada"`
	PastasComDocumentoPendente int64 `json:"pastasComDocumentoPendente"`
	PrecisamAtencao            int64 `json:"precisamAtencao"`
	AtencaoPrazos              int64 `json:"atencaoPrazos"`
	AtencaoPendencias          int64 `json:"atencaoPendencias"`
}

// Resumir conta as pastas do tenant numa consulta só.
func Resumir(ctx context.Context, b Banco, tenantID pgtype.UUID) (Resumo, error) {
	r, err := db.New(b).ResumirClientes(ctx, tenantID)
	if err != nil {
		return Resumo{}, fmt.Errorf("resumir clientes: %w", err)
	}
	return Resumo{
		Total: r.Total, Ativas: r.Ativas, DocumentosPendentes: r.DocumentosPendentes,
		AudienciaMarcada: r.AudienciaMarcada, PrazosFatais: r.PrazosFatais,
		FinalizadasSemana: r.FinalizadasSemana, FinalizadasSemanaPassada: r.FinalizadasSemanaPassada,
		PastasComDocumentoPendente: r.PastasComDocumentoPendente, PrecisamAtencao: r.PrecisamAtencao,
		AtencaoPrazos: r.AtencaoPrazos, AtencaoPendencias: r.AtencaoPendencias,
	}, nil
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
