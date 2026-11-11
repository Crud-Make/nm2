package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// NovaMovimentacao é a movimentação que a equipe digita (spec 026, cenário 3).
type NovaMovimentacao struct {
	DataMovimento time.Time
	Texto         string
	CriadoPor     pgtype.UUID
}

// LancarMovimentacao grava a manual, põe o Leitor na fila e fecha o aviso de parado, tudo na mesma transação.
func LancarMovimentacao(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], tenantID, processoID pgtype.UUID,
	n NovaMovimentacao) (Movimentacao, error) {
	var id pgtype.UUID
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		l, err := db.New(tx).LancarMovimentacao(ctx, db.LancarMovimentacaoParams{
			DataMovimento: diaPG(data(n.DataMovimento)), Texto: n.Texto, CriadoPor: n.CriadoPor,
			TenantID: tenantID, ProcessoID: processoID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("lançar movimentação: %w", err)
		}
		id = l.ID
		return novaMovimentacao(ctx, tx, fila, tenantID, processoID, id)
	})
	if err != nil {
		return Movimentacao{}, err
	}
	return VerMovimentacao(ctx, pool, tenantID, id)
}

// novaMovimentacao é o que toda movimentação dispara, do e-mail ou da equipe: o Leitor na fila e o fim do "parado".
func novaMovimentacao(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenantID, processoID, id pgtype.UUID) error {
	if err := enfileirarLeitura(ctx, tx, fila, tenantID, id); err != nil {
		return err
	}
	if err := db.New(tx).AvisarMovimentacao(ctx, tenantID); err != nil {
		return fmt.Errorf("avisar movimentação: %w", err)
	}
	return aviso.Resolver(ctx, tx, tenantID, aviso.ProcessoParado, processoID)
}

func lancarHTTP(pool *pgxpool.Pool, fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		processoID, ok := processoDaRota(w, r, pool)
		if !ok {
			return
		}
		var c struct {
			DataMovimento string `json:"dataMovimento"`
			Texto         string `json:"texto"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, "Movimentação inválida")
			return
		}
		dia, err := time.Parse(time.DateOnly, c.DataMovimento)
		texto := strings.TrimSpace(c.Texto)
		if err != nil || utf8.RuneCountInString(texto) < 3 || utf8.RuneCountInString(texto) > 10000 {
			sessao.Problema(w, http.StatusBadRequest, "Movimentação inválida: confira a data e o texto")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		m, err := LancarMovimentacao(r.Context(), pool, fila, quem.TenantID, processoID,
			NovaMovimentacao{DataMovimento: dia, Texto: texto, CriadoPor: quem.UsuarioID})
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "Processo não encontrado")
			return
		}
		if err != nil {
			falhar(w, r, "lançar movimentação", err)
			return
		}
		responderCom(w, http.StatusCreated, m.paraJSON())
	}
}
