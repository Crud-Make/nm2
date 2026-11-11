package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Estados da revisão de peça (item 17).
const (
	RevisaoRevisando = "revisando"
	RevisaoPronta    = "pronta"
	RevisaoFalhou    = "falhou"
)

// tamanhoListaRevisoes: o contrato devolve só itens, sem cursor; as mais novas bastam para a aba.
const tamanhoListaRevisoes = 50

// Revisao é o schema Revisao do contrato.
type Revisao struct {
	ID            string          `json:"id"`
	Arquivo       arquivoJSON     `json:"arquivo"`
	Estado        string          `json:"estado"`
	Motivo        string          `json:"motivo,omitempty"`
	Apontamentos  json.RawMessage `json:"apontamentos"`
	TokensEntrada int32           `json:"tokensEntrada"`
	TokensSaida   int32           `json:"tokensSaida"`
	CustoCentavos float64         `json:"custoCentavos"`
	CriadoEm      time.Time       `json:"criadoEm"`
}

func revisaoDeDB(r db.RevisoesPeca, a db.ArquivoMinuta) Revisao {
	s := Revisao{
		ID: r.ID.String(), Arquivo: paraJSON(a), Estado: r.Estado, Motivo: r.Motivo, Apontamentos: r.Apontamentos,
		TokensEntrada: r.TokensEntrada, TokensSaida: r.TokensSaida, CriadoEm: r.CriadoEm.Time,
	}
	if len(s.Apontamentos) == 0 {
		s.Apontamentos = json.RawMessage("[]")
	}
	if f, err := r.CustoCentavos.Float64Value(); err == nil && f.Valid {
		s.CustoCentavos = f.Float64
	}
	return s
}

// ListarRevisoes devolve as revisões de quem pede, da mais nova para trás.
func (m *Modulo) ListarRevisoes(ctx context.Context, quem Quem) ([]Revisao, error) {
	linhas, err := db.New(m.pool).ListarRevisoes(ctx, db.ListarRevisoesParams{
		TenantID: quem.TenantID, CriadoPor: quem.UsuarioID, Limite: tamanhoListaRevisoes,
	})
	if err != nil {
		return nil, fmt.Errorf("listar revisões: %w", err)
	}
	itens := make([]Revisao, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, revisaoDeDB(l.RevisoesPeca, l.ArquivoMinuta))
	}
	return itens, nil
}

// VerRevisao devolve a revisão de quem pede; a de outro advogado ou tenant dá ErrNaoEncontrada.
func (m *Modulo) VerRevisao(ctx context.Context, quem Quem, id pgtype.UUID) (Revisao, error) {
	l, err := db.New(m.pool).AcharRevisao(ctx, db.AcharRevisaoParams{TenantID: quem.TenantID, ID: id, CriadoPor: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Revisao{}, ErrNaoEncontrada
	}
	if err != nil {
		return Revisao{}, fmt.Errorf("achar revisão: %w", err)
	}
	return revisaoDeDB(l.RevisoesPeca, l.ArquivoMinuta), nil
}

// TentarRevisaoDeNovo volta a revisão de falhou para revisando e agenda o job; fora de falhou dá ErrEstado.
func (m *Modulo) TentarRevisaoDeNovo(ctx context.Context, quem Quem, id pgtype.UUID) (Revisao, error) {
	if _, err := m.VerRevisao(ctx, quem, id); err != nil {
		return Revisao{}, err
	}
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		_, err := db.New(tx).RetomarRevisao(ctx, db.RetomarRevisaoParams{TenantID: quem.TenantID, ID: id, CriadoPor: quem.UsuarioID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrEstado
		}
		if err != nil {
			return fmt.Errorf("retomar revisão: %w", err)
		}
		return m.agendarRevisao(ctx, tx, quem, id)
	})
	if err != nil {
		return Revisao{}, err
	}
	slog.InfoContext(ctx, "revisao pedida", "tenant_id", quem.TenantID.String(), "revisao_id", id.String(), "de_novo", true)
	return m.VerRevisao(ctx, quem, id)
}

func (m *Modulo) agendarRevisao(ctx context.Context, tx pgx.Tx, quem Quem, id pgtype.UUID) error {
	args := RevisarArgs{TenantID: quem.TenantID.String(), RevisaoID: id.String(), UsuarioID: quem.UsuarioID.String()}
	if _, err := m.fila.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("agendar revisão: %w", err)
	}
	return nil
}

func (m *Modulo) listarRevisoesHTTP(w http.ResponseWriter, r *http.Request) {
	itens, err := m.ListarRevisoes(r.Context(), quemDe(r))
	if err != nil {
		responderErro(w, r, "listar revisões", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) verRevisaoHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	rev, err := m.VerRevisao(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "ver revisão", err)
		return
	}
	responder(w, http.StatusOK, rev)
}

func (m *Modulo) tentarRevisaoHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	rev, err := m.TentarRevisaoDeNovo(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "tentar revisão de novo", err)
		return
	}
	responder(w, http.StatusAccepted, rev)
}
