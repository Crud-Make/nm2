// Package webhook avisa os sistemas do escritório do que acontece no NM, por POST assinado e fila (spec 017).
package webhook

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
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
	ContatoEtapaMudou     Evento = "contato.etapa_mudou"
	eventoTeste           Evento = "teste.v1"
)

var eventos = []Evento{LeadRecebido, MensagemRecebida, MensagemEnviada, ReuniaoMarcada, ReuniaoDesmarcada, ConversaPassadaHumano, ContatoEtapaMudou}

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

// ErrDadoSumiu é o registro do evento que não existe mais: o reenvio sai com os dados gravados.
var ErrDadoSumiu = errors.New("webhook: registro do evento não existe mais")

// Recarregador relê no módulo dono os dados atuais do evento a partir dos ids guardados nos dados (item 15).
type Recarregador func(ctx context.Context, tenantID pgtype.UUID, dados map[string]any) (map[string]any, error)

// Modulo cadastra os destinos, testa, lista e reenvia entregas.
type Modulo struct {
	pool       *pgxpool.Pool
	cifra      *cifra.Cifra
	cliente    *http.Client
	resolver   resolvedor
	recarregar map[Evento]Recarregador
	voo        *emVoo
}

// New recebe do main o pool, a cifra e quem relê os dados de cada evento, porque os donos são outros módulos.
func New(pool *pgxpool.Pool, c *cifra.Cifra, recarregar map[Evento]Recarregador) *Modulo {
	return &Modulo{
		pool: pool, cifra: c, cliente: novoCliente(), resolver: net.DefaultResolver,
		recarregar: recarregar, voo: &emVoo{porDestino: map[pgtype.UUID]int{}},
	}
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
