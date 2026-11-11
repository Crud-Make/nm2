// Package agenda liga a agenda do escritório no Google e marca e desmarca as reuniões das conversas (spec 006).
package agenda

import (
	"context"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // o fuso do atendimento não pode depender do sistema do contêiner

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
)

// Eventos publicados na conversa quando a reunião muda (spec 006, valor e medição).
const (
	EventoMarcada    = "reuniao.marcada.v1"
	EventoDesmarcada = "reuniao.desmarcada.v1"
)

const (
	nomeDoFuso   = "America/Sao_Paulo"
	prazoGoogle  = 20 * time.Second
	statusAtiva  = "conectada"
	statusMarcou = "marcada"
)

// Erros do domínio; viram HTTP num lugar só (erros.go).
var (
	ErrNaoConectada  = errors.New("agenda não conectada")
	ErrOcupado       = errors.New("horário ocupado")
	ErrForaDoHorario = errors.New("horário fora do atendimento")
	ErrJaTemReuniao  = errors.New("a conversa já tem reunião futura")
	ErrNaoEncontrada = errors.New("não encontrada")
	ErrChaveEmUso    = errors.New("chave de idempotência de outra conversa")
	ErrIntervalo     = errors.New("intervalo inválido")
	ErrStateInvalido = errors.New("state inválido")
	ErrCalendario    = errors.New("calendário inexistente na conta")
	ErrGoogleFora    = errors.New("google indisponível")
)

// Calendario é a agenda aberta de um escritório; quem implementa é *google.Agenda.
type Calendario interface {
	Calendarios(ctx context.Context) ([]google.Calendario, error)
	Livres(ctx context.Context, calendario string, de, ate time.Time) ([]google.Bloco, error)
	CriarEvento(ctx context.Context, calendario, chave string, e google.NovoEvento) (google.Evento, error)
	Evento(ctx context.Context, calendario, id string) (google.Evento, error)
	ApagarEvento(ctx context.Context, calendario, id string) error
}

// Google é o login e a abertura da agenda; quem implementa é o adaptador de *google.Cliente.
type Google interface {
	URLAutorizacao(state string) string
	Trocar(ctx context.Context, code string) ([]byte, error)
	Agenda(ctx context.Context, token []byte) (Calendario, error)
}

type clienteGoogle struct{ *google.Cliente }

// NovoGoogle liga o cliente real do Google à interface do módulo.
func NovoGoogle(c *google.Cliente) Google { return clienteGoogle{c} }

func (c clienteGoogle) Agenda(ctx context.Context, token []byte) (Calendario, error) {
	a, err := c.Cliente.Agenda(ctx, token)
	if err != nil {
		return nil, err
	}
	return a, nil
}

// Modulo é o dono das tabelas agendas_google e reunioes.
type Modulo struct {
	pool   *pgxpool.Pool
	cifra  *cifra.Cifra
	google Google
	chave  []byte // assina o state do OAuth
	fuso   *time.Location
	agora  func() time.Time
	// urlPublica e fila servem o link de agendamento (spec 047); ligados por LigarAgendamento.
	urlPublica string
	fila       *river.Client[pgx.Tx]
}

// New recebe o Google por interface; chaveState assina o state do OAuth.
func New(pool *pgxpool.Pool, c *cifra.Cifra, g Google, chaveState []byte) (*Modulo, error) {
	fuso, err := time.LoadLocation(nomeDoFuso)
	if err != nil {
		return nil, fmt.Errorf("carregar fuso %s: %w", nomeDoFuso, err)
	}
	return &Modulo{pool: pool, cifra: c, google: g, chave: chaveState, fuso: fuso, agora: time.Now}, nil
}
