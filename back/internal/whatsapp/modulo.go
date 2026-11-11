// Package whatsapp recebe o webhook do WhatsApp Cloud API (spec 001).
package whatsapp

import (
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
)

// Modulo é o ponto de entrada do whatsapp: o main o monta e registra as rotas dele.
type Modulo struct {
	pool    *pgxpool.Pool
	fila    *river.Client[pgx.Tx]
	segredo []byte // app secret da Meta, chave do X-Hub-Signature-256
}

// New recebe o pool e a fila de fora porque o main é o dono do ciclo de vida deles.
func New(pool *pgxpool.Pool, fila *river.Client[pgx.Tx], segredo []byte) *Modulo {
	return &Modulo{pool: pool, fila: fila, segredo: segredo}
}

// Rotas devolve as rotas do webhook para o servidor montar num mux só.
func (m *Modulo) Rotas() []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/webhooks/whatsapp/{token}", Handler: m.verificar},
		{Metodo: http.MethodPost, Caminho: "/webhooks/whatsapp/{token}", Handler: m.receber},
	}
}

// ProcessarArgs leva só o id do webhook gravado, para o job reler o corpo cru do banco.
type ProcessarArgs struct {
	WebhookID string `json:"webhook_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (ProcessarArgs) Kind() string { return "whatsapp.processar" }
