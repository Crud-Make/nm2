package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// MudarStatusRecebimento leva o recebimento aguardando a pago ou cancelado (item 32); de pago ou cancelado não volta
// (409). Repetir o mesmo status devolve o recebimento sem erro (Idempotency-Key repetida).
func MudarStatusRecebimento(ctx context.Context, b Banco, tenant, id pgtype.UUID, status string) (Recebimento, error) {
	q := db.New(b)
	n, err := q.MudarStatusRecebimento(ctx, db.MudarStatusRecebimentoParams{TenantID: tenant, ID: id, Status: status})
	if err != nil {
		return Recebimento{}, fmt.Errorf("mudar status do recebimento: %w", err)
	}
	if n == 0 {
		atual, err := q.StatusDoRecebimento(ctx, db.StatusDoRecebimentoParams{TenantID: tenant, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return Recebimento{}, ErrRecebimentoNaoEncontrado
		}
		if err != nil {
			return Recebimento{}, fmt.Errorf("status do recebimento: %w", err)
		}
		if atual != status {
			return Recebimento{}, &ErrSituacao{"Este recebimento já está " + atual}
		}
	}
	return VerRecebimento(ctx, b, tenant, id, time.Now())
}

// recebimentoDoTenant dá 404 ao recebimento de outro escritório antes de ler o corpo (gate entre tenants).
func recebimentoDoTenant(ctx context.Context, b Banco, tenant, id pgtype.UUID) error {
	_, err := db.New(b).StatusDoRecebimento(ctx, db.StatusDoRecebimentoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRecebimentoNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("conferir recebimento: %w", err)
	}
	return nil
}

type corpoStatus struct {
	Status string `json:"status"`
}

func mudarStatusRecebimentoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h := r.Header.Get("Idempotency-Key"); h != "" && new(pgtype.UUID).Scan(h) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
			return
		}
		id, ok := idDoCaminho(w, r, "Recebimento não encontrado")
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if err := recebimentoDoTenant(r.Context(), b, tenant, id); err != nil {
			falhar(w, r, "conferir recebimento", err)
			return
		}
		var c corpoStatus
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		if c.Status != "pago" && c.Status != "cancelado" {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Status deve ser pago ou cancelado")
			return
		}
		rec, err := MudarStatusRecebimento(r.Context(), b, tenant, id, c.Status)
		if err != nil {
			falhar(w, r, "mudar status do recebimento", err)
			return
		}
		responder(w, http.StatusOK, rec)
	}
}
