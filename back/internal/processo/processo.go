// Package processo guarda os processos do escritório, a linha do tempo, os prazos e a leitura do e-mail (specs 004 e 026).
package processo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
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
	fila  *river.Client[pgx.Tx]
}

// New recebe o pool de fora porque o main é o dono do ciclo de vida dele.
func New(pool *pgxpool.Pool, c *cifra.Cifra, ms Microsoft) *Modulo {
	return &Modulo{pool: pool, cifra: c, ms: ms}
}

// LigarFila entrega a fila depois de criada: o cliente do River nasce com os workers, que já usam o módulo.
func (m *Modulo) LigarFila(fila *river.Client[pgx.Tx]) { m.fila = fila }
