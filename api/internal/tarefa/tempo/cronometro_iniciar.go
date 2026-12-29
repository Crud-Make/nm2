package tempo

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// CronometroIniciado é a resposta do POST: o novo ativo e o que parou, se havia.
type CronometroIniciado struct {
	Ativo  Cronometro       `json:"ativo"`
	Parado *LancamentoTempo `json:"parado,omitempty"`
}

// IniciarCronometro para o cronômetro ativo da pessoa (lançamento fechado, com histórico e tempo.lancado.v1) e inicia
// um na tarefa, na mesma transação: um ativo por pessoa no escritório (spec 055, item 47).
func IniciarCronometro(ctx context.Context, b tarefa.Transacional, d tarefa.Donos, quem sessao.Identidade, tarefaID pgtype.UUID) (CronometroIniciado, error) {
	if _, err := tarefa.TarefaVisivel(ctx, b, quem, tarefaID); err != nil {
		return CronometroIniciado{}, err
	}
	var parado *db.TempoLancamento
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if parado, err = pararNaTransacao(ctx, tx, quem); err != nil && !errors.Is(err, ErrSemCronometro) {
			return err
		}
		p := db.IniciarCronometroParams{TenantID: quem.TenantID, TarefaID: tarefaID, UsuarioID: quem.UsuarioID, CriadoPor: quem.UsuarioID}
		_, err = db.New(tx).IniciarCronometro(ctx, p)
		if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23505" {
			return &tarefa.ErrRegraClickNM{Status: http.StatusConflict, Titulo: "Outro cronômetro começou ao mesmo tempo; tente de novo"}
		}
		if err != nil {
			return fmt.Errorf("iniciar cronômetro: %w", err)
		}
		return nil
	})
	if err != nil {
		return CronometroIniciado{}, err
	}
	var out CronometroIniciado
	if out.Ativo, err = VerCronometro(ctx, b, quem); err != nil {
		return out, err
	}
	if parado != nil {
		l, err := montarLancamento(ctx, d, quem.TenantID, *parado)
		if err != nil {
			return out, err
		}
		out.Parado = &l
	}
	return out, nil
}

func iniciarCronometroHTTP(b tarefa.Transacional, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefa.IDDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		c, err := IniciarCronometro(r.Context(), b, d, quem, id)
		if err != nil {
			falharTempo(w, r, "iniciar cronômetro", err)
			return
		}
		tarefa.Responder(w, http.StatusCreated, c)
	}
}
