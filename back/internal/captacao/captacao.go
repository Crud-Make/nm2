// Package captacao recebe leads de formulário do site e de outros sistemas e os põe na caixa (spec 011, parte A).
package captacao

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
)

// ErrNaoEncontrada é a fonte que não existe no escritório (ou o token desconhecido): vira 404.
var ErrNaoEncontrada = errors.New("fonte não encontrada")

// Enviador manda a primeira mensagem da IA ao lead pelo template da fonte (spec 009); é a fronteira com o envio.
type Enviador interface {
	EnviarPrimeiraMensagem(ctx context.Context, tenantID, conversaID, templateID, chave pgtype.UUID, variaveis map[string]string) error
}

// Modulo é o ponto de entrada da captação: o main o monta e registra as rotas dele.
type Modulo struct {
	pool       *pgxpool.Pool
	cifra      *cifra.Cifra
	urlPublica string // API_URL_PUBLICA, sem barra no fim
	enviador   Enviador
	entradas   *limite.Contador // 60/min por fonte
	cliques    *limite.Contador // 1 clique por IP por link a cada 30 min
}

// New recebe o pool, a cifra e o enviador de fora porque o main é o dono do ciclo de vida deles.
func New(pool *pgxpool.Pool, c *cifra.Cifra, urlPublica string, e Enviador) *Modulo {
	return &Modulo{pool: pool, cifra: c, urlPublica: urlPublica, enviador: e, entradas: limite.Novo(60, time.Minute),
		cliques: limite.Novo(1, 30*time.Minute)}
}
