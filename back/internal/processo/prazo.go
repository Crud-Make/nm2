package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// diasUteisDoAviso: o aviso do prazo sai 3 dias úteis antes da data limite (spec 026, cenário 9).
const diasUteisDoAviso = 3

// DefinirPrazo lança ou corrige o prazo da movimentação; a data limite conta da data da movimentação (cenário 8).
// Um prazo por movimentação: lançar de novo corrige o mesmo (cenário 22). O prazo.criado.v1 sai na mesma transação.
func DefinirPrazo(ctx context.Context, b Transacional, tenantID, movimentacaoID pgtype.UUID, dias int32, corrido bool,
	criadoPor pgtype.UUID) (Prazo, error) {
	var p Prazo
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		m, err := q.VerMovimentacao(ctx, db.VerMovimentacaoParams{TenantID: tenantID, ID: movimentacaoID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("ler movimentação do prazo: %w", err)
		}
		l, err := q.DefinirPrazo(ctx, db.DefinirPrazoParams{
			Dias: dias, Corrido: corrido, DataLimite: diaPG(DataLimite(m.DataMovimento.Time, int(dias), corrido)),
			CriadoPor: criadoPor, TenantID: tenantID, MovimentacaoID: movimentacaoID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("definir prazo: %w", err)
		}
		p = Prazo{ID: l.ID, Dias: l.Dias, Corrido: l.Corrido, DataLimite: l.DataLimite.Time, CumpridoEm: l.CumpridoEm.Time}
		return publicarPrazoCriado(ctx, tx, tenantID, l.ID, movimentacaoID, m.ProcessoID)
	})
	return p, err
}

// CumprirPrazo fecha o prazo; repetir não muda a data (cenário 9). O aviso do processo fecha junto, a menos que outro
// prazo dele ainda esteja dentro dos 3 dias úteis.
func CumprirPrazo(ctx context.Context, pool *pgxpool.Pool, tenantID, id pgtype.UUID) (Prazo, error) {
	var p Prazo
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		l, err := db.New(tx).CumprirPrazo(ctx, db.CumprirPrazoParams{TenantID: tenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("cumprir prazo: %w", err)
		}
		p = Prazo{ID: l.ID, Dias: l.Dias, Corrido: l.Corrido, DataLimite: l.DataLimite.Time, CumpridoEm: l.CumpridoEm.Time}
		proc, err := VerProcesso(ctx, tx, tenantID, l.ProcessoID)
		if err != nil {
			return err
		}
		if !proc.ProximoPrazo.IsZero() && diasUteisAte(HojeSP(time.Now()), proc.ProximoPrazo) <= diasUteisDoAviso {
			return nil
		}
		return aviso.Resolver(ctx, tx, tenantID, aviso.PrazoVencendo, l.ProcessoID)
	})
	return p, err
}

func definirPrazoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := movimentacaoDaRota(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Dias    *int32 `json:"dias"`
			Corrido *bool  `json:"corrido"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, "Prazo inválido")
			return
		}
		if c.Dias == nil || c.Corrido == nil || *c.Dias < 1 || *c.Dias > 180 {
			sessao.Problema(w, http.StatusBadRequest, "Prazo inválido: de 1 a 180 dias")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p, err := DefinirPrazo(r.Context(), b, quem.TenantID, id, *c.Dias, *c.Corrido, quem.UsuarioID)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "Movimentação não encontrada")
			return
		}
		if err != nil {
			falhar(w, r, "definir prazo", err)
			return
		}
		responder(w, p.paraJSON())
	}
}

func cumprirHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDaRota(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := CumprirPrazo(r.Context(), pool, tenant, id)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "Prazo não encontrado")
			return
		}
		if err != nil {
			falhar(w, r, "cumprir prazo", err)
			return
		}
		responder(w, p.paraJSON())
	}
}
