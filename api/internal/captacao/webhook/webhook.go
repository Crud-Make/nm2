// Package webhook avisa os sistemas do escritório do que acontece no NM, por POST assinado e fila (spec 017).
package webhook

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
)

// Evento é o que o destino escolhe receber; o nome é o do contrato (EventoWebhook).
type Evento string

// Eventos que o NM 2.0 avisa.
const (
	LeadRecebido          Evento = "lead.recebido"
	MensagemRecebida      Evento = "mensagem.recebida"
	MensagemEnviada       Evento = "mensagem.enviada"
	ReuniaoMarcada        Evento = "reuniao.marcada"
	ReuniaoDesmarcada     Evento = "reuniao.desmarcada"
	ConversaPassadaHumano Evento = "conversa.passada_humano"
	eventoTeste           Evento = "teste.v1"
)

var eventos = []Evento{LeadRecebido, MensagemRecebida, MensagemEnviada, ReuniaoMarcada, ReuniaoDesmarcada, ConversaPassadaHumano}

func eventosValidos(es []string) bool {
	if len(es) == 0 {
		return false
	}
	for _, e := range es {
		if !slices.Contains(eventos, Evento(e)) {
			return false
		}
	}
	return true
}

// ErrNaoEncontrado é destino ou entrega de outro escritório ou inexistente: vira 404.
var ErrNaoEncontrado = errors.New("webhook: não encontrado")

// Modulo cadastra os destinos, testa, lista e reenvia entregas.
type Modulo struct {
	pool     *pgxpool.Pool
	cifra    *cifra.Cifra
	cliente  *http.Client
	resolver resolvedor
}

// New recebe o pool e a cifra do main, dono do ciclo de vida deles.
func New(pool *pgxpool.Pool, c *cifra.Cifra) *Modulo {
	return &Modulo{pool: pool, cifra: c, cliente: novoCliente(), resolver: net.DefaultResolver}
}

// fila só insere jobs (sem pool, só InsertTx): quem emite o evento grava a entrega e o job na própria transação.
var fila = sync.OnceValues(func() (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(nil), &river.Config{})
})

// novoSegredo devolve 32 bytes aleatórios em base64url.
func novoSegredo() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("sortear segredo: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
