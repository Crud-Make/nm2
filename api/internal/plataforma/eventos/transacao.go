package eventos

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Iniciador é o pool ou uma transação já aberta: os dois abrem transação (na pgx.Tx, um savepoint).
type Iniciador interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// EmTransacao roda fn numa transação aberta em b, para o caso de uso que recebe o Banco do módulo e precisa publicar
// junto da mudança. Pool abre transação; pgx.Tx abre savepoint dentro da de quem chamou.
func EmTransacao(ctx context.Context, b Iniciador, fn func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, b, fn)
}
