package tempo

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// ApagarTempo apaga o lançamento do dono, do gestor ou do admin, com a linha campo=tempo no histórico; o cronômetro
// ativo é ErrCronometroAtivo (409): pare antes.
func ApagarTempo(ctx context.Context, b tarefa.Transacional, quem sessao.Identidade, id pgtype.UUID) error {
	antes, err := tempoVisivel(ctx, b, quem, id)
	if err != nil {
		return err
	}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		_, err := db.New(tx).ApagarTempo(ctx, db.ApagarTempoParams{TenantID: quem.TenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTempoNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("apagar lançamento: %w", err)
		}
		return registrarTempo(ctx, tx, quem, antes.TarefaID, &antes, nil, false)
	})
}

func apagarTempoHTTP(b tarefa.Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tempoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := ApagarTempo(r.Context(), b, quem, id); err != nil {
			falharTempo(w, r, "apagar lançamento", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
