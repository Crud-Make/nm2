package webhook

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// AlterarDestino muda só o que veio; pausar para a fila, reativar devolve as pendentes a ela na mesma transação.
func (m *Modulo) AlterarDestino(ctx context.Context, tenantID, id pgtype.UUID, d Dados) (Destino, error) {
	if d.URL != nil {
		if err := validarURL(ctx, m.resolver, *d.URL); err != nil {
			return Destino{}, err
		}
	}
	var destino Destino
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		l, err := q.AlterarDestinoWebhook(ctx, db.AlterarDestinoWebhookParams{
			Nome: texto(d.Nome), Url: texto(d.URL), Eventos: d.Eventos, TenantID: tenantID, ID: id,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("alterar destino: %w", err)
		}
		destino = destinoDe(db.ListarDestinosWebhookRow(l))
		if d.Ativo == nil || *d.Ativo == destino.Ativo {
			return nil
		}
		destino.Ativo, destino.PausadoMotivo = *d.Ativo, ""
		if !*d.Ativo {
			_, err = q.PausarDestinoWebhook(ctx, db.PausarDestinoWebhookParams{TenantID: tenantID, ID: id})
			return wrap("pausar destino", err)
		}
		return reativar(ctx, tx, tenantID, id)
	})
	return destino, err
}

func reativar(ctx context.Context, tx pgx.Tx, tenantID, id pgtype.UUID) error {
	pendentes, err := db.New(tx).ReativarDestinoWebhook(ctx, db.ReativarDestinoWebhookParams{TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("reativar destino: %w", err)
	}
	return enfileirar(ctx, tx, tenantID, pendentes)
}

func texto(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func wrap(onde string, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", onde, err)
	}
	return nil
}
