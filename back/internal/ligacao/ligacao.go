// Package ligacao guarda o áudio da ligação feita pelo celular, transcreve e escreve o parecer (spec 050).
package ligacao

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/ligacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/transcricao"
)

// Erros que as rotas traduzem.
var (
	ErrNaoEncontrado = errors.New("ligacao: não encontrada")
	ErrProibido      = errors.New("ligacao: só o admin ou quem enviou")
	ErrConflito      = errors.New("ligacao: já está ouvindo")
	ErrGrande        = errors.New("ligacao: áudio acima de 25 MB")
	ErrInvalido      = errors.New("ligacao: áudio em formato desconhecido")
)

// Estados da ligação (migration 0111).
const (
	EstadoOuvindo    = "ouvindo"
	EstadoNaoGravada = "nao_gravada"
	EstadoPronto     = "pronto"
	EstadoFalhou     = "falhou"
)

// Transcritor é a fronteira com o provedor de transcrição (decisão 018).
type Transcritor interface {
	Transcrever(ctx context.Context, nome string, audio []byte) (transcricao.Resultado, error)
}

// Teto é o gasto de IA do mês do escritório (spec 023), que mora no módulo agente.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// IA é o que o job usa para ouvir: transcrição, provedor do parecer (decisão 010), teto e o público do nicho.
type IA struct {
	Transcritor Transcritor
	Modelo      ia.Modelo
	Teto        Teto
	Publico     string // texto do nicho (nicho/<nome>/ligacao.md); o núcleo do prompt é igual para todos
}

// Servico é a porta do módulo.
type Servico struct {
	pool    *pgxpool.Pool
	q       *db.Queries
	cifra   *cifra.Cifra
	raiz    *os.Root
	ia      IA
	duracao func(ctx context.Context, audio []byte) (float64, error)
	fila    *river.Client[pgx.Tx]
}

// New recebe o pool, a cifra do áudio (dado sensível) e o MIDIA_DIR (decisão 008).
func New(pool *pgxpool.Pool, c *cifra.Cifra, midiaDir string, i IA) (*Servico, error) {
	raiz, err := os.OpenRoot(midiaDir)
	if err != nil {
		return nil, fmt.Errorf("abrir MIDIA_DIR: %w", err)
	}
	return &Servico{pool: pool, q: db.New(pool), cifra: c, raiz: raiz, ia: i, duracao: duracaoFFprobe}, nil
}

// LigarFila entrega a fila depois de criada: o worker nasce antes do cliente do River.
func (s *Servico) LigarFila(f *river.Client[pgx.Tx]) { s.fila = f }
