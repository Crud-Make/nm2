// Package evolution liga um número de WhatsApp por QR code pela Evolution API v2 (spec 068, decisão 031).
// Referência da API: https://docs.evolutionfoundation.com.br/evolution-api (antiga doc.evolution-api.com).
package evolution

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const canal = "evolution"

// prazo limita cada chamada à Evolution; a mídia em base64 pode levar mais.
const prazo = 30 * time.Second

// Modulo fala com o servidor da Evolution do nm2; a apikey fica só no env.
type Modulo struct {
	pool       *pgxpool.Pool
	http       *http.Client
	base       string // EVOLUTION_URL, sem barra no fim
	chave      string // EVOLUTION_API_KEY
	urlPublica string // como a Evolution alcança a API do nm2, para o webhook
}

// New recebe o cliente HTTP de fora para o teste trocar a Evolution por um httptest.
func New(pool *pgxpool.Pool, cliente *http.Client, base, chave, urlPublica string) *Modulo {
	return &Modulo{pool: pool, http: cliente, base: base, chave: chave, urlPublica: urlPublica}
}

// Rotas são as de Conexões (admin) e o webhook público, validado pelo segredo do caminho.
func (m *Modulo) Rotas(v sessao.Validador, fila *river.Client[pgx.Tx]) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/conexoes/evolution", Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(60, time.Minute), m.situacaoHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/conexoes/evolution", Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(10, time.Minute), m.conectarHTTP)},
		{Metodo: http.MethodDelete, Caminho: "/v1/conexoes/evolution", Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(10, time.Minute), m.desconectarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/webhooks/evolution/{segredo}", Handler: m.receber(fila)},
	}
}
