package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// CancelarHonorario cancela o honorário e as parcelas abertas, sem apagar; as pagas ficam como história (item 8).
// Quitado é 409; já cancelado devolve sem mudar.
func CancelarHonorario(ctx context.Context, b Transacional, tenant, id pgtype.UUID) (Honorario, error) {
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		situacao, err := q.TravarHonorario(ctx, db.TravarHonorarioParams{TenantID: tenant, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrHonorarioNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("travar honorário: %w", err)
		}
		if situacao == "quitado" {
			return &ErrSituacao{"Honorário quitado não pode ser cancelado"}
		}
		if err := q.CancelarHonorario(ctx, db.CancelarHonorarioParams{TenantID: tenant, ID: id}); err != nil {
			return fmt.Errorf("cancelar honorário: %w", err)
		}
		return nil
	})
	if err != nil {
		return Honorario{}, err
	}
	return Ver(ctx, b, tenant, id)
}

func cancelarHonorarioHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, "Honorário não encontrado")
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		h, err := CancelarHonorario(r.Context(), b, tenant, id)
		if err != nil {
			falhar(w, r, "cancelar honorário", err)
			return
		}
		responder(w, http.StatusOK, h)
	}
}
