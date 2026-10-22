// Package whatsapp recebe o webhook do WhatsApp Cloud API (spec 001).
// O POST só confere a assinatura, grava o corpo cru e enfileira; o processamento é do worker.
package whatsapp

import (
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// corpoMax é o x-limites do POST no contrato. A Meta não diz o tamanho de um lote de 1000; ajustar medindo.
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

// ProcessarArgs é o job que transforma o corpo cru em contato, conversa e mensagem.
type ProcessarArgs struct {
	WebhookID string `json:"webhook_id"`
}

func (ProcessarArgs) Kind() string { return "whatsapp.processar" }
