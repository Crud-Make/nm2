// Package processo liga os e-mails de movimentação do escritório aos processos e clientes (spec 004).
package processo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
)

// provedor é o único da parte A: o Outlook do escritório.
const provedor = "outlook"

// Microsoft é o que a leitura usa do login e do Graph; o teste passa um falso.
type Microsoft interface {
	Renovar(ctx context.Context, renovacao string) (microsoft.Token, error)
	LerPagina(ctx context.Context, acesso, cursor string, desde time.Time) (microsoft.Pagina, error)
}

// Modulo é a porta pública do processo.
type Modulo struct {
	pool  *pgxpool.Pool
	cifra *cifra.Cifra
	ms    Microsoft
}

// New recebe o pool de fora porque o main é o dono do ciclo de vida dele.
func New(pool *pgxpool.Pool, c *cifra.Cifra, ms Microsoft) *Modulo {
	return &Modulo{pool: pool, cifra: c, ms: ms}
}
