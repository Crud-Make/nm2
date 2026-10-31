package eventos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// errSemTransacao é programação errada: o Banco do caso de uso não abre transação (nem pool, nem pgx.Tx).
var errSemTransacao = errors.New("banco sem Begin: passe o pool ou uma pgx.Tx")

// EmTransacao roda fn numa transação aberta em b, para o caso de uso que recebe o Banco do módulo (o db.DBTX do
// sqlc) e precisa publicar junto da mudança. Pool abre transação; pgx.Tx abre savepoint dentro da de quem chamou.
func EmTransacao(ctx context.Context, b any, fn func(tx pgx.Tx) error) error {
	ini, ok := b.(interface {
		Begin(ctx context.Context) (pgx.Tx, error)
	})
	if !ok {
		return errSemTransacao
	}
	return pgx.BeginFunc(ctx, ini, fn)
}
