// Package custos guarda os custos da plataforma lançados pelo admin e os cartões da conta (só como registro:
// apelido, bandeira, 4 últimos dígitos e vencimento; o número do cartão nunca entra).
package custos

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Erros que viram 404 e 400.
var (
	ErrNaoEncontrado = errors.New("custos: não encontrado")
	ErrInvalido      = errors.New("custos: pedido inválido")
)

// Banco é o pool do Postgres.
type Banco = *pgxpool.Pool
