package processo

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// PrazoEmAberto é uma linha da lista Prazos em aberto (spec 042).
type PrazoEmAberto struct {
	ID             pgtype.UUID `json:"id"`
	MovimentacaoID pgtype.UUID `json:"movimentacaoId"`
	ProcessoID     pgtype.UUID `json:"processoId"`
	NumeroCNJ      string      `json:"numeroCnj"`
	ParteContraria string      `json:"parteContraria,omitempty"`
	DataLimite     string      `json:"dataLimite"`
	Dias           int         `json:"dias"`
	Corrido        bool        `json:"corrido"`
	Tipo           string      `json:"tipo,omitempty"`
	ResumoEquipe   string      `json:"resumoEquipe,omitempty"`
}

// ListarPrazosEmAberto devolve as 12 mais apertadas do escritório, da data mais próxima para a mais folgada.
func ListarPrazosEmAberto(ctx context.Context, b Banco, tenant pgtype.UUID) ([]PrazoEmAberto, error) {
	linhas, err := db.New(b).ListarPrazosEmAberto(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar prazos em aberto: %w", err)
	}
	saida := make([]PrazoEmAberto, 0, len(linhas))
	for _, l := range linhas {
		saida = append(saida, PrazoEmAberto{
			ID: l.ID, MovimentacaoID: l.MovimentacaoID, ProcessoID: l.ProcessoID, NumeroCNJ: l.NumeroCnj,
			ParteContraria: l.ParteContraria, DataLimite: l.DataLimite.Time.Format(time.DateOnly),
			Dias: int(l.Dias), Corrido: l.Corrido, Tipo: l.Tipo, ResumoEquipe: l.ResumoEquipe,
		})
	}
	return saida, nil
}

func prazosHTTP(pool Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		itens, err := ListarPrazosEmAberto(r.Context(), pool, tenant)
		if err != nil {
			falhar(w, r, "listar prazos", err)
			return
		}
		responder(w, map[string]any{"itens": itens})
	}
}
