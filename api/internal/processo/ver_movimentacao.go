package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// ErrNaoEncontrada vira 404 na rota: inclui movimentação ou processo de outro tenant.
var ErrNaoEncontrada = errors.New("não encontrada")

// VerMovimentacao devolve a movimentação com o texto do e-mail.
func VerMovimentacao(ctx context.Context, b Banco, tenantID, id pgtype.UUID) (Movimentacao, error) {
	l, err := db.New(b).VerMovimentacao(ctx, db.VerMovimentacaoParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Movimentacao{}, ErrNaoEncontrada
	}
	if err != nil {
		return Movimentacao{}, fmt.Errorf("ver movimentação: %w", err)
	}
	m := Movimentacao{
		ID: l.ID, ProcessoID: l.ProcessoID, NumeroCNJ: l.NumeroCnj, Origem: l.Origem, Assunto: l.Assunto,
		Remetente: l.Remetente, RecebidoEm: l.RecebidoEm.Time, DataMovimento: l.DataMovimento.Time, Texto: l.Texto,
		Leitura: leituraDe(l.LeituraSituacao, l.LeituraTipo, l.ResumoEquipe, l.ResumoCliente, l.LeituraEditada, l.AvisadaEm),
		Prazo:   prazoDe(l.PrazoID, l.PrazoDias, l.PrazoCorrido, l.PrazoDataLimite, l.PrazoCumpridoEm),
		Ciencia: cienciaDe(l.CienciaEm, l.CienciaPor, l.CienciaPorNome), Advogado: pessoaDe(l.AdvogadoID, l.AdvogadoNome),
		Caixa: pessoaDe(l.CaixaID, l.CaixaNome.String), Tribunal: l.Tribunal,
	}
	if l.ContatoID.Valid {
		m.Cliente = &Cliente{ID: l.ContatoID}
		return m, nomear(ctx, b, tenantID, []Movimentacao{m}, []pgtype.UUID{l.ContatoID})
	}
	return m, nil
}

func verHTTP(pool Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDaRota(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		m, err := VerMovimentacao(r.Context(), pool, tenant, id)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "movimentacao nao encontrada")
			return
		}
		if err != nil {
			falhar(w, r, "ver movimentação", err)
			return
		}
		responder(w, m.paraJSON())
	}
}
