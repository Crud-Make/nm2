// Package automacao guarda as regras "quando acontecer X, fazer Y" do escritório e as executa (spec 018).
package automacao

import (
	"context"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // o horário de envio não pode depender do fuso do contêiner

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/automacao/acao"
)

// ErrNaoEncontrada é regra de outro escritório ou inexistente: vira 404.
var ErrNaoEncontrada = errors.New("automacao: regra não encontrada")

// InvalidaError é a regra recusada ao salvar (condição incompleta, gatilho sem a configuração dele): vira 422.
type InvalidaError struct{ Motivo string }

func (e *InvalidaError) Error() string { return "automacao: regra inválida: " + e.Motivo }

// executor é o pacote acao visto pelo motor; a fronteira com a Meta passa por ele (o teste troca para simular a queda).
type executor interface {
	Validar(ctx context.Context, tenantID pgtype.UUID, a acao.Config) error
	Executar(ctx context.Context, c acao.Contexto, a acao.Config) (acao.Resultado, error)
}

// nomeDoFuso é o fuso do escritório: tenants ainda não guarda fuso, e todos os escritórios de hoje são de Brasília.
const nomeDoFuso = "America/Sao_Paulo"

// Modulo cadastra as regras, lista o que rodou e executa as ações.
type Modulo struct {
	pool  *pgxpool.Pool
	acoes executor
	fuso  *time.Location
}

// New recebe do main o pool e o executor das ações.
func New(pool *pgxpool.Pool, acoes *acao.Executor) (*Modulo, error) {
	return novo(pool, acoes)
}

func novo(pool *pgxpool.Pool, acoes executor) (*Modulo, error) {
	fuso, err := time.LoadLocation(nomeDoFuso)
	if err != nil {
		return nil, fmt.Errorf("carregar fuso %s: %w", nomeDoFuso, err)
	}
	return &Modulo{pool: pool, acoes: acoes, fuso: fuso}, nil
}
