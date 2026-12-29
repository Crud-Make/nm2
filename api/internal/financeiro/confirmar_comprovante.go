package financeiro

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Decisao é o schema DecisaoComprovante: como o comprovante ficou e a parcela baixada, se houve.
type Decisao struct {
	ID        string `json:"id"`
	Situacao  string `json:"situacao"`
	ParcelaID string `json:"parcelaId,omitempty"`
}

// Escolha é o corpo do confirmar: a parcela (sem ela, a sugerida) ou avulso, e as dúvidas que a pessoa viu e aceitou.
type Escolha struct {
	Parcela pgtype.UUID
	Avulso  bool
	Ciente  []string
}

// ConfirmarComprovante confirma o comprovante novo e dá baixa na parcela escolhida ou na sugerida, com o dia do
// comprovante e quem decidiu; avulso ou sem parcela aberta fica como recebimento avulso. Valor diferente e pagamento
// repetido esperam a pessoa (ErrDuvida). Tudo numa transação, uma por vez no escritório (itens 26, 26a e 42).
func ConfirmarComprovante(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, e Escolha) (Decisao, error) {
	var parcela pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.TravarComprovantes(ctx, quem.TenantID); err != nil {
			return fmt.Errorf("travar comprovantes: %w", err)
		}
		novos, err := q.ListarComprovantes(ctx, db.ListarComprovantesParams{TenantID: quem.TenantID, Situacao: "novo", ID: id})
		if err != nil {
			return fmt.Errorf("ler comprovante: %w", err)
		}
		if len(novos) == 0 {
			return motivoSemNovo(ctx, q, quem.TenantID, id)
		}
		var valor int64
		if parcela, valor, err = parcelaDaConfirmacao(ctx, q, quem.TenantID, novos[0], e); err != nil {
			return err
		}
		if err := conferirDuvidas(novos[0], parcela, valor, e.Ciente); err != nil {
			return err
		}
		pago, err := decidir(ctx, q, quem, id, "confirmado", parcela)
		if err != nil || !parcela.Valid {
			return err
		}
		return baixarPeloComprovante(ctx, tx, q, quem, id, parcela, pago)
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

// parcelaDaConfirmacao é a escolhida (do escritório, senão 422) ou a sugestão da lista, com o valor dela; avulso ou sem
// parcela aberta, inválida.
func parcelaDaConfirmacao(ctx context.Context, q *db.Queries, tenant pgtype.UUID, c db.ListarComprovantesRow, e Escolha) (pgtype.UUID, int64, error) {
	if e.Avulso {
		return pgtype.UUID{}, 0, nil
	}
	if !e.Parcela.Valid {
		return c.SugeridaID, c.SugeridaValorCentavos, nil
	}
	valor, err := q.ValorDaParcela(ctx, db.ValorDaParcelaParams{TenantID: tenant, ID: e.Parcela})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, 0, &ErrReferencia{"Parcela não encontrada"}
	}
	if err != nil {
		return pgtype.UUID{}, 0, fmt.Errorf("conferir parcela: %w", err)
	}
	return e.Parcela, valor, nil
}

// baixarPeloComprovante baixa a parcela que ainda está aberta; a que já não está dá 409 em vez de confirmar sem baixa.
func baixarPeloComprovante(ctx context.Context, tx pgx.Tx, q *db.Queries, quem sessao.Identidade, comprovante, parcela pgtype.UUID, pago pgtype.Date) error {
	h, err := q.TravarHonorarioDaParcela(ctx, db.TravarHonorarioDaParcelaParams{TenantID: quem.TenantID, ParcelaID: parcela})
	if err != nil {
		return fmt.Errorf("travar honorário: %w", err)
	}
	if h.Situacao == "cancelado" {
		return &ErrSituacao{"O honorário desta parcela foi cancelado"}
	}
	_, err = q.BaixarParcelaDoComprovante(ctx, db.BaixarParcelaDoComprovanteParams{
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
	// desfazer e baixar de novo é outra baixa: a data do comprovante se repete, o comprovante não
	chave := parcela.String() + "|" + comprovante.String()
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
			ParcelaID *string  `json:"parcelaId"`
			Avulso    bool     `json:"avulso"`
			Ciente    []string `json:"ciente"`
		}
		if err := lerCorpo(r, &corpo); err != nil && !errors.Is(err, io.EOF) {
			recusarCorpo(w, err)
			return
		}
		e := Escolha{Avulso: corpo.Avulso, Ciente: corpo.Ciente}
		if corpo.ParcelaID != nil && (e.Avulso || e.Parcela.Scan(*corpo.ParcelaID) != nil) {
			sessao.Problema(w, http.StatusBadRequest, "Parcela inválida")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		d, err := ConfirmarComprovante(r.Context(), b, quem, id, e)
		if duvida, ok := errors.AsType[*ErrDuvida](err); ok {
			responderDuvida(w, duvida)
			return
		}
		if err != nil {
			falhar(w, r, "confirmar comprovante", err)
			return
		}
		responder(w, http.StatusOK, d)
	}
}
