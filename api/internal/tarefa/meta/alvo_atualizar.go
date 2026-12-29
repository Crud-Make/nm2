package meta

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

// AtualizarAlvoMeta grava atual (número e moeda) ou feito (sim/não), com a nota, numa linha nova do histórico, e
// devolve o alvo com o progresso e o histórico novos; o alvo Tarefas é 422.
func AtualizarAlvoMeta(ctx context.Context, b tarefa.Transacional, quem sessao.Identidade, id pgtype.UUID, c AtualizacaoAlvoMeta) (tarefa.AlvoMeta, error) {
	var a db.MetasAlvo
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		antes, err := alvoParaMexer(ctx, q, quem, id)
		if err != nil {
			return err
		}
		if err := c.conferir(antes.Tipo); err != nil {
			return err
		}
		_, err = q.AtualizarAlvo(ctx, db.AtualizarAlvoParams{
			TenantID: quem.TenantID, AlvoID: id, Atual: numericMeta(c.Atual), Feito: tarefa.BoolDe(c.Feito),
			Nota: tarefa.TextoDe(c.Nota), UsuarioID: quem.UsuarioID, Chave: c.Chave,
		})
		if errors.Is(err, pgx.ErrNoRows) && c.Chave.Valid {
			_, err = q.AtualizacaoPorChave(ctx, db.AtualizacaoPorChaveParams{TenantID: quem.TenantID, AlvoID: id, Chave: c.Chave})
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return regraCampoMeta("O valor não é o do tipo do alvo", "tipo")
		}
		if err != nil {
			return fmt.Errorf("atualizar alvo: %w", err)
		}
		a, err = alvoParaMexer(ctx, q, quem, id)
		return err
	})
	if err != nil {
		return tarefa.AlvoMeta{}, err
	}
	return alvoMontado(ctx, db.New(b), quem, a, true)
}

func atualizarAlvoMetaHTTP(b tarefa.Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idMetaDoCaminho(w, r, tituloAlvoSumiu)
		if !ok {
			return
		}
		chave, ok := tarefa.ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := alvoParaMexer(r.Context(), db.New(b), quem, id); err != nil {
			falharMeta(w, r, "ver alvo", err)
			return
		}
		var c AtualizacaoAlvoMeta
		if err := tarefa.LerCorpo(r, &c); err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		c.Chave = chave
		a, err := AtualizarAlvoMeta(r.Context(), b, quem, id, c)
		responderMeta(w, r, "atualizar alvo", http.StatusOK, a, err)
	}
}
