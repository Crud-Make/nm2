package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Relacionar liga duas tarefas sem bloqueio (o par fica uma vez, a < b); repetir não duplica nem grava histórico.
func Relacionar(ctx context.Context, b Transacional, quem sessao.Identidade, tarefa, outra pgtype.UUID) (Ficha, error) {
	ref, err := outraVisivel(ctx, b, quem, outra, "tarefaId")
	if err != nil {
		return Ficha{}, err
	}
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		n, err := db.New(tx).CriarRelacao(ctx, db.CriarRelacaoParams{TenantID: quem.TenantID, TarefaID: tarefa, OutraID: outra})
		if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23514" {
			return recusaDoCampo("A tarefa não se relaciona com ela mesma", "tarefaId")
		}
		if err != nil {
			return fmt.Errorf("criar relação: %w", err)
		}
		if n == 0 {
			return nil
		}
		return historicoDaRelacao(ctx, tx, quem, tarefa, ref, true)
	})
	if err != nil {
		return Ficha{}, err
	}
	return VerTarefaCompleta(ctx, b, quem, tarefa)
}

// Desrelacionar desfaz a relação; não existir não é erro. Com a outra numa tarefa que a pessoa não vê, a transação
// volta e é 404, como no relacionar.
func Desrelacionar(ctx context.Context, b Transacional, quem sessao.Identidade, tarefa, outra pgtype.UUID) error {
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		n, err := db.New(tx).ApagarRelacao(ctx, db.ApagarRelacaoParams{TenantID: quem.TenantID, TarefaID: tarefa, OutraID: outra})
		if err != nil {
			return fmt.Errorf("apagar relação: %w", err)
		}
		if n == 0 {
			return nil
		}
		if _, err := tarefaVisivel(ctx, tx, quem, outra); err != nil {
			return err
		}
		ref, err := refDe(ctx, tx, quem.TenantID, outra)
		if err != nil {
			return err
		}
		return historicoDaRelacao(ctx, tx, quem, tarefa, ref, false)
	})
}

// historicoDaRelacao grava "relacionadas" nas duas pontas.
func historicoDaRelacao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa pgtype.UUID, outra refTarefa, ligar bool) error {
	esta, err := refDe(ctx, tx, quem.TenantID, tarefa)
	if err != nil {
		return err
	}
	var outraID pgtype.UUID
	if err := outraID.Scan(outra.ID); err != nil {
		return fmt.Errorf("id da relação: %w", err)
	}
	if err := gravarHistorico(ctx, tx, quem.TenantID, tarefa, quem.UsuarioID, fonteDe(ctx, quem), mudancaDaLigacao(campoRelacionadas, outra, ligar)); err != nil {
		return err
	}
	return gravarHistorico(ctx, tx, quem.TenantID, outraID, quem.UsuarioID, fonteDe(ctx, quem), mudancaDaLigacao(campoRelacionadas, esta, ligar))
}

func criarRelacaoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			TarefaID *string `json:"tarefaId"`
		}
		var outra pgtype.UUID
		if err := lerCorpo(r, &c); err != nil || c.TarefaID == nil || outra.Scan(*c.TarefaID) != nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := Relacionar(r.Context(), b, quem, id, outra)
		if err != nil {
			falharConversa(w, r, "relacionar tarefas", err)
			return
		}
		responder(w, http.StatusCreated, t)
	}
}

func apagarRelacaoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		var outra pgtype.UUID
		quem, _ := sessao.Ler(r.Context())
		if outra.Scan(r.PathValue("outraId")) == nil {
			if err := Desrelacionar(r.Context(), b, quem, id, outra); err != nil {
				falharConversa(w, r, "desfazer relação", err)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
