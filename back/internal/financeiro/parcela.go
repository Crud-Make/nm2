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

// mudanca muda a parcela já com o honorário travado, na transação de mudarParcela.
type mudanca func(ctx context.Context, tx pgx.Tx, q *db.Queries) error

// mudarParcela trava o honorário, aplica a mudança e recalcula ativo/quitado na mesma transação (item 7);
// parcela de honorário cancelado não muda (409).
func mudarParcela(ctx context.Context, b Transacional, tenant, id pgtype.UUID, m mudanca) (Honorario, error) {
	var honorario pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		h, err := q.TravarHonorarioDaParcela(ctx, db.TravarHonorarioDaParcelaParams{TenantID: tenant, ParcelaID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrParcelaNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("travar honorário: %w", err)
		}
		if h.Situacao == "cancelado" {
			return &ErrSituacao{"O honorário desta parcela foi cancelado"}
		}
		if err := m(ctx, tx, q); err != nil {
			return err
		}
		honorario = h.ID
		if err := q.RecalcularSituacao(ctx, db.RecalcularSituacaoParams{TenantID: tenant, ID: h.ID}); err != nil {
			return fmt.Errorf("recalcular situação: %w", err)
		}
		return nil
	})
	if err != nil {
		return Honorario{}, err
	}
	return Ver(ctx, b, tenant, honorario)
}

// situacaoBarrada traduz a situação que barrou o UPDATE condicional no 409 com o título da tela.
func situacaoBarrada(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, titulos map[string]string) error {
	s, err := q.SituacaoDaParcela(ctx, db.SituacaoDaParcelaParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("situação da parcela: %w", err)
	}
	return &ErrSituacao{titulos[s]}
}

// parcelaHTTP é o handler comum das ações sem corpo sobre a parcela.
func parcelaHTTP(b Transacional, onde string, acao func(context.Context, Transacional, sessao.Identidade, pgtype.UUID) (Honorario, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, "Parcela não encontrada")
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		h, err := acao(r.Context(), b, quem, id)
		if err != nil {
			falhar(w, r, onde, err)
			return
		}
		responder(w, http.StatusOK, h)
	}
}
