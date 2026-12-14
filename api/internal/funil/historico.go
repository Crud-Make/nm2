package funil

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// TrocaEtapa é o schema TrocaDeEtapa: uma linha do histórico; etapa nula é fora do funil (ou perdido) e quem nulo, o sistema.
type TrocaEtapa struct {
	ID              string    `json:"id"`
	EtapaDeID       *string   `json:"etapaDeId"`
	EtapaDeRotulo   *string   `json:"etapaDeRotulo"`
	EtapaParaID     *string   `json:"etapaParaId"`
	EtapaParaRotulo *string   `json:"etapaParaRotulo"`
	MovidoPorID     *string   `json:"movidoPorId"`
	MovidoPorNome   *string   `json:"movidoPorNome"`
	Motivo          *string   `json:"motivo"`
	CriadoEm        time.Time `json:"criadoEm"`
}

// HistoricoEtapas lista as trocas de etapa do contato, da mais nova para a mais antiga; contato de outro tenant é 404.
func HistoricoEtapas(ctx context.Context, b Banco, tenant, contato pgtype.UUID) ([]TrocaEtapa, error) {
	q := db.New(b)
	if _, err := q.SituacaoNoFunil(ctx, db.SituacaoNoFunilParams{TenantID: tenant, ID: contato}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrContatoNaoEncontrado
		}
		return nil, fmt.Errorf("ler contato: %w", err)
	}
	linhas, err := q.HistoricoEtapas(ctx, db.HistoricoEtapasParams{TenantID: tenant, ContatoID: contato})
	if err != nil {
		return nil, fmt.Errorf("ler histórico de etapas: %w", err)
	}
	out := make([]TrocaEtapa, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, TrocaEtapa{
			ID: l.ID.String(), EtapaDeID: idOpc(l.EtapaDe), EtapaDeRotulo: textoOpc(l.EtapaDeRotulo),
			EtapaParaID: idOpc(l.EtapaPara), EtapaParaRotulo: textoOpc(l.EtapaParaRotulo),
			MovidoPorID: idOpc(l.MovidoPor), MovidoPorNome: textoOpc(l.MovidoPorNome),
			Motivo: textoOpc(l.Motivo), CriadoEm: l.CriadoEm.Time,
		})
	}
	return out, nil
}

func idOpc(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := u.String()
	return &s
}

func textoOpc(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func historicoEtapasHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloContato)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		h, err := HistoricoEtapas(r.Context(), b, tenant, id)
		if err != nil {
			falhar(w, r, "ler histórico de etapas", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": h})
	}
}
