package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// DescartarComprovante marca o novo como descartado ("não era daquilo, ou não era comprovante"); nada é baixado (item 27).
func DescartarComprovante(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (Decisao, error) {
	if _, err := decidir(ctx, db.New(b), quem, id, "descartado", pgtype.UUID{}); err != nil {
		return Decisao{}, err
	}
	return Decisao{ID: id.String(), Situacao: "descartado"}, nil
}

// decidir é o UPDATE condicional dos itens 26 e 27: sem linha, 409 se já foi decidido e 404 se não existe.
func decidir(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID, situacao string, parcela pgtype.UUID) (pgtype.Date, error) {
	pago, err := q.DecidirComprovante(ctx, db.DecidirComprovanteParams{
		Situacao: situacao, ParcelaID: parcela, DecididoPor: quem.UsuarioID, TenantID: quem.TenantID, ID: id,
	})
	if !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			return pago, fmt.Errorf("decidir comprovante: %w", err)
		}
		return pago, nil
	}
	existe, err := q.ComprovanteExiste(ctx, db.ComprovanteExisteParams{TenantID: quem.TenantID, ID: id})
	if err != nil {
		return pago, fmt.Errorf("conferir comprovante: %w", err)
	}
	if !existe {
		return pago, ErrComprovanteNaoEncontrado
	}
	return pago, &ErrSituacao{"Este pagamento já foi decidido."}
}

func descartarComprovanteHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, "Comprovante não encontrado")
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		d, err := DescartarComprovante(r.Context(), b, quem, id)
		if err != nil {
			falhar(w, r, "descartar comprovante", err)
			return
		}
		responder(w, http.StatusOK, d)
	}
}
