package recrutamento

import (
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// Erros que as rotas traduzem.
var (
	ErrNaoEncontrado = errors.New("recrutamento: não encontrado")
	ErrConflito      = errors.New("recrutamento: estado mudou")
	ErrInvalido      = errors.New("recrutamento: dado inválido")
)

// Servico é a porta do módulo: rotas logadas e a página pública do candidato.
type Servico struct {
	pool  *pgxpool.Pool
	q     *db.Queries
	cifra *cifra.Cifra
	raiz  *os.Root
	// análise da foto (regra 4): ligados por LigarIA e LigarFila
	modelo ia.Modelo
	teto   Teto
	fila   *river.Client[pgx.Tx]
	// convite por template (spec 048 parte c): ligado por LigarMensageiro
	mensageiro Mensageiro
}

// New recebe o pool, a cifra da foto (dado pessoal) e o MIDIA_DIR (decisão 008).
func New(pool *pgxpool.Pool, c *cifra.Cifra, midiaDir string) (*Servico, error) {
	raiz, err := os.OpenRoot(midiaDir)
	if err != nil {
		return nil, fmt.Errorf("abrir MIDIA_DIR: %w", err)
	}
	return &Servico{pool: pool, q: db.New(pool), cifra: c, raiz: raiz}, nil
}
