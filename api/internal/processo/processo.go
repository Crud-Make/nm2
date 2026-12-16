// Package processo guarda os processos do escritório, a linha do tempo, os prazos e a leitura do e-mail (specs 004 e 026).
package processo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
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
	fila  *river.Client[pgx.Tx]
	gmail *gmail.Cliente // nil: Gmail sem credencial do Google
	chave []byte         // HMAC do state do OAuth do Gmail
	// memoria guarda todo e-mail novo do Gmail na base de conhecimento; nil: não guarda
	memoria func(ctx context.Context, tenant pgtype.UUID, e microsoft.Email)
}

// LigarMemoria faz cada e-mail novo do Gmail ser guardado na memória do escritório (Thiago, 16/12/2026: "a cada
// email chegado a IA deve ler e já guarda na memória"). Quem guarda cuida da repetição: a leitura pode repetir.
func (m *Modulo) LigarMemoria(f func(ctx context.Context, tenant pgtype.UUID, e microsoft.Email)) {
	m.memoria = f
}

// New recebe o pool de fora porque o main é o dono do ciclo de vida dele.
func New(pool *pgxpool.Pool, c *cifra.Cifra, ms Microsoft) *Modulo {
	return &Modulo{pool: pool, cifra: c, ms: ms}
}

// LigarFila entrega a fila depois de criada: o cliente do River nasce com os workers, que já usam o módulo.
func (m *Modulo) LigarFila(fila *river.Client[pgx.Tx]) { m.fila = fila }

// LigarGmail liga a leitura e a conexão do Gmail (spec 067); g nil deixa o Gmail desligado.
func (m *Modulo) LigarGmail(g *gmail.Cliente, chave []byte) { m.gmail, m.chave = g, chave }
