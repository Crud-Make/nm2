package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// constraintNomePrompt é o nome repetido do mesmo dono, ou do escritório (migration 0133).
const constraintNomePrompt = "prompts_minuta_nome_key"

// CriarPrompt grava o prompt; a mesma chave devolve o que já existe.
func (m *Modulo) CriarPrompt(ctx context.Context, q QuemPrompt, e EntradaPrompt, chave pgtype.UUID) (PromptMinuta, error) {
	if !chave.Valid {
		return PromptMinuta{}, ErrPromptInvalido
	}
	if err := e.valida(q); err != nil {
		return PromptMinuta{}, err
	}
	r, err := db.New(m.pool).CriarPromptMinuta(ctx, db.CriarPromptMinutaParams{
		TenantID: q.TenantID, DonoID: donoDoEscopo(q, e.Escopo), Nome: e.Nome, Texto: e.Texto, Modo: e.Modo,
		Escopo: e.Escopo, ChaveIdempotencia: chave,
	})
	if err != nil {
		return PromptMinuta{}, erroDoPrompt(err)
	}
	p := db.PromptsMinutum{ID: r.ID, DonoID: r.DonoID, Nome: r.Nome, Texto: r.Texto, Modo: r.Modo, Escopo: r.Escopo, CriadoEm: r.CriadoEm}
	// A chave é única no escritório: a de outra pessoa não devolve o prompt dela.
	if !r.Criado && !vePrompt(q, p) {
		return PromptMinuta{}, ErrPromptNomeRepetido
	}
	if r.Criado {
		slog.InfoContext(ctx, "prompt.criado", "tenant_id", q.TenantID.String(), "prompt_id", r.ID.String(), "escopo", r.Escopo)
	}
	return promptDeDB(q, p), nil
}

// EditarPrompt troca nome, texto, modo e escopo; o dono do escopo novo segue a regra da criação.
func (m *Modulo) EditarPrompt(ctx context.Context, q QuemPrompt, id pgtype.UUID, e EntradaPrompt) (PromptMinuta, error) {
	var r db.PromptsMinutum
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		qs := db.New(tx)
		// Reconfere na transação: o prompt pode ter mudado de escopo ou sumido desde o handler.
		if _, err := promptParaMexer(ctx, qs, q, id); err != nil {
			return err
		}
		if err := e.valida(q); err != nil {
			return err
		}
		var err error
		r, err = qs.EditarPromptMinuta(ctx, db.EditarPromptMinutaParams{
			Nome: e.Nome, Texto: e.Texto, Modo: e.Modo, Escopo: e.Escopo, DonoID: donoDoEscopo(q, e.Escopo),
			TenantID: q.TenantID, ID: id,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPromptNaoEncontrado
		}
		if err != nil {
			return erroDoPrompt(err)
		}
		return nil
	})
	if err != nil {
		return PromptMinuta{}, err
	}
	return promptDeDB(q, r), nil
}

// ApagarPrompt apaga o prompt de quem pode mexer nele; repetir dá 404.
func (m *Modulo) ApagarPrompt(ctx context.Context, q QuemPrompt, id pgtype.UUID) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		qs := db.New(tx)
		if _, err := promptParaMexer(ctx, qs, q, id); err != nil {
			return err
		}
		n, err := qs.ApagarPromptMinuta(ctx, db.ApagarPromptMinutaParams{TenantID: q.TenantID, ID: id})
		if err != nil {
			return fmt.Errorf("apagar prompt: %w", err)
		}
		if n == 0 {
			return ErrPromptNaoEncontrado
		}
		slog.InfoContext(ctx, "prompt.apagado", "tenant_id", q.TenantID.String(), "prompt_id", id.String())
		return nil
	})
}

// erroDoPrompt traduz o nome repetido em ErrPromptNomeRepetido.
func erroDoPrompt(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == codigoUnico && pgErr.ConstraintName == constraintNomePrompt {
		return ErrPromptNomeRepetido
	}
	return fmt.Errorf("gravar prompt: %w", err)
}
