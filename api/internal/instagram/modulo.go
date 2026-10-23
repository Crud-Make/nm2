// Package instagram recebe o webhook do Direct do Instagram (API com login do Instagram, spec 001).
package instagram

import (
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

const canal = "instagram"

type Modulo struct {
	pool            *pgxpool.Pool
	fila            *river.Client[pgx.Tx]
	segredo         []byte // app secret da Meta, chave do X-Hub-Signature-256
	verifyTokenHash []byte // o Instagram tem uma URL só por app, então um verify token só
}

func New(pool *pgxpool.Pool, fila *river.Client[pgx.Tx], segredo []byte, verifyTokenHash []byte) *Modulo {
	return &Modulo{pool: pool, fila: fila, segredo: segredo, verifyTokenHash: verifyTokenHash}
}

func (m *Modulo) Rotas() []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/webhooks/instagram", Handler: m.verificar},
		{Metodo: http.MethodPost, Caminho: "/webhooks/instagram", Handler: m.receber},
	}
}

type ProcessarArgs struct {
	WebhookID string `json:"webhook_id"`
}

func (ProcessarArgs) Kind() string { return "instagram.processar" }
