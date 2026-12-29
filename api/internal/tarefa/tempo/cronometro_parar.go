package tempo

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// PararCronometro fecha o cronômetro ativo da pessoa com a duração, grava o histórico e publica tempo.lancado.v1; sem
// cronômetro é ErrSemCronometro (404).
func PararCronometro(ctx context.Context, b tarefa.Transacional, d tarefa.Donos, quem sessao.Identidade) (LancamentoTempo, error) {
	var l *db.TempoLancamento
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		l, err = pararNaTransacao(ctx, tx, quem)
		return err
	})
	if err != nil {
		return LancamentoTempo{}, err
	}
	return montarLancamento(ctx, d, quem.TenantID, *l)
}

// pararNaTransacao para o ativo da pessoa e registra o lançamento fechado; sem ativo é ErrSemCronometro.
func pararNaTransacao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade) (*db.TempoLancamento, error) {
	l, err := db.New(tx).PararCronometro(ctx, db.PararCronometroParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSemCronometro
	}
	if err != nil {
		return nil, fmt.Errorf("parar cronômetro: %w", err)
	}
	if err := registrarTempo(ctx, tx, quem, l.TarefaID, nil, &l, true); err != nil {
		return nil, err
	}
	return &l, nil
}

func pararCronometroHTTP(b tarefa.Transacional, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		l, err := PararCronometro(r.Context(), b, d, quem)
		if err != nil {
			falharTempo(w, r, "parar cronômetro", err)
			return
		}
		tarefa.Responder(w, http.StatusOK, l)
	}
}
