// Package whatsapp recebe o webhook do WhatsApp Cloud API (spec 001).
package whatsapp

import (
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// corpoMax é estimado: a Meta não documenta o tamanho de um lote; ajustar medindo.
const corpoMax = 3 << 20

type Modulo struct {
	pool    *pgxpool.Pool
	fila    *river.Client[pgx.Tx]
	segredo []byte // app secret da Meta, chave do X-Hub-Signature-256
}

func New(pool *pgxpool.Pool, fila *river.Client[pgx.Tx], segredo []byte) *Modulo {
	return &Modulo{pool: pool, fila: fila, segredo: segredo}
}

func (m *Modulo) Rotas() []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/webhooks/whatsapp/{token}", Handler: m.verificar},
		{Metodo: http.MethodPost, Caminho: "/webhooks/whatsapp/{token}", Handler: m.receber},
	}
}

type ProcessarArgs struct {
	WebhookID string `json:"webhook_id"`
}

func (ProcessarArgs) Kind() string { return "whatsapp.processar" }
