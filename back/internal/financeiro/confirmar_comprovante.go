package financeiro

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Decisao é o schema DecisaoComprovante: como o comprovante ficou e a parcela baixada, se houve.
type Decisao struct {
	ID        string `json:"id"`
	Situacao  string `json:"situacao"`
	ParcelaID string `json:"parcelaId,omitempty"`
}

// ConfirmarComprovante confirma o comprovante novo e dá baixa na parcela escolhida ou na sugerida, com a data do
// comprovante e quem decidiu; sem parcela aberta fica como recebimento avulso. Tudo numa transação (itens 26 e 42).
func ConfirmarComprovante(ctx context.Context, b Transacional, quem sessao.Identidade, id, escolhida pgtype.UUID) (Decisao, error) {
	var parcela pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		existe, err := q.ComprovanteExiste(ctx, db.ComprovanteExisteParams{TenantID: quem.TenantID, ID: id})
		if err != nil {
			return fmt.Errorf("conferir comprovante: %w", err)
		}
		if !existe {
			return ErrComprovanteNaoEncontrado
		}
		if parcela, err = parcelaDaConfirmacao(ctx, q, quem.TenantID, id, escolhida); err != nil {
			return err
		}
		pago, err := decidir(ctx, q, quem, id, "confirmado", parcela)
		if err != nil || !parcela.Valid {
			return err
		}
		return baixarPeloComprovante(ctx, tx, q, quem, parcela, pago)
	})
	if err != nil {
		return Decisao{}, err
	}
	d := Decisao{ID: id.String(), Situacao: "confirmado"}
	if parcela.Valid {
		d.ParcelaID = parcela.String()
	}
	return d, nil
}

// parcelaDaConfirmacao é a escolhida (do escritório, senão 422) ou a sugestão da lista; sem nenhuma, inválida.
func parcelaDaConfirmacao(ctx context.Context, q *db.Queries, tenant, id, escolhida pgtype.UUID) (pgtype.UUID, error) {
	if escolhida.Valid {
		existe, err := q.ParcelaExiste(ctx, db.ParcelaExisteParams{TenantID: tenant, ID: escolhida})
		if err != nil {
			return pgtype.UUID{}, fmt.Errorf("conferir parcela: %w", err)
		}
		if !existe {
			return pgtype.UUID{}, &ErrReferencia{"Parcela não encontrada"}
		}
		return escolhida, nil
	}
	sugerida, err := q.SugestaoDoComprovante(ctx, db.SugestaoDoComprovanteParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, nil
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("sugestão do comprovante: %w", err)
	}
	return sugerida, nil
}

// baixarPeloComprovante baixa a parcela que ainda está aberta; a que já não está dá 409 em vez de confirmar sem baixa.
func baixarPeloComprovante(ctx context.Context, tx pgx.Tx, q *db.Queries, quem sessao.Identidade, parcela pgtype.UUID, pago pgtype.Date) error {
	h, err := q.TravarHonorarioDaParcela(ctx, db.TravarHonorarioDaParcelaParams{TenantID: quem.TenantID, ParcelaID: parcela})
	if err != nil {
		return fmt.Errorf("travar honorário: %w", err)
	}
	if h.Situacao == "cancelado" {
		return &ErrSituacao{"O honorário desta parcela foi cancelado"}
	}
	baixada, err := q.BaixarParcelaDoComprovante(ctx, db.BaixarParcelaDoComprovanteParams{
		PagoEm: pago, BaixadoPor: quem.UsuarioID, TenantID: quem.TenantID, ID: parcela,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return &ErrSituacao{"Esta parcela já não está em aberto"}
	}
	if err != nil {
		return fmt.Errorf("baixar parcela do comprovante: %w", err)
	}
	if err := q.RecalcularSituacao(ctx, db.RecalcularSituacaoParams{TenantID: quem.TenantID, ID: h.ID}); err != nil {
		return fmt.Errorf("recalcular situação: %w", err)
	}
	chave := parcela.String() + "|" + baixada.Time.UTC().Format("2006-01-02T15:04:05.000000Z")
	dados := eventos.Dados{"parcelaId": parcela.String(), "origem": "comprovante"}.ComID("baixadoPorId", quem.UsuarioID)
	return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoParcelaBaixada, Chave: chave, Dados: dados})
}

func confirmarComprovanteHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, "Comprovante não encontrado")
		if !ok {
			return
		}
		var corpo struct {
			ParcelaID *string `json:"parcelaId"`
		}
		if err := lerCorpo(r, &corpo); err != nil && !errors.Is(err, io.EOF) {
			recusarCorpo(w, err)
			return
		}
		var escolhida pgtype.UUID
		if corpo.ParcelaID != nil && escolhida.Scan(*corpo.ParcelaID) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Parcela inválida")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		d, err := ConfirmarComprovante(r.Context(), b, quem, id, escolhida)
		if err != nil {
			falhar(w, r, "confirmar comprovante", err)
			return
		}
		responder(w, http.StatusOK, d)
	}
}
