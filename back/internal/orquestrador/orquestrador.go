// Package orquestrador junta a mensagem do cliente com as pendências dele e propõe ações que só rodam aprovadas (spec 044).
package orquestrador

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Eventos que o Orquestrador publica (só ids).
var (
	EventoCriada   = eventos.Declarar("proposta.criada.v1")
	EventoAprovada = eventos.Declarar("proposta.aprovada.v1")
	EventoRecusada = eventos.Declarar("proposta.recusada.v1")
)

// Status da proposta; batem com o enum do contrato e o CHECK da 0074.
const (
	statusAberta      = "aberta"
	statusExecutando  = "executando"
	statusAprovada    = "aprovada"
	statusRecusada    = "recusada"
	statusNaoSeAplica = "nao_se_aplica"
)

// Enviador é o envio do agente de atendimento (o mesmo do responder_cliente); interface porque chega à Meta.
type Enviador interface {
	EnviarDoAgente(ctx context.Context, p conversa.PedidoDoAgente) (conversa.Item, error)
}

// Modulo guarda o pool e o envio ao cliente.
type Modulo struct {
	pool     *pgxpool.Pool
	enviador Enviador
}

// New recebe o pool e o módulo de conversa do main.
func New(pool *pgxpool.Pool, enviador Enviador) *Modulo {
	return &Modulo{pool: pool, enviador: enviador}
}

// Responsavel é quem decidiu (schema Responsavel do contrato).
type Responsavel struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Proposta é o schema Proposta do contrato.
type Proposta struct {
	ID           string       `json:"id"`
	Regra        string       `json:"regra"`
	Motivo       string       `json:"motivo"`
	Status       string       `json:"status"`
	Ferramenta   string       `json:"ferramenta"`
	ClienteID    string       `json:"clienteId"`
	ConversaID   string       `json:"conversaId,omitempty"`
	FatoID       string       `json:"fatoId"`
	DecididaPor  *Responsavel `json:"decididaPor,omitempty"`
	DecididaEm   *time.Time   `json:"decididaEm,omitempty"`
	MotivoRecusa string       `json:"motivoRecusa,omitempty"`
	CriadaEm     time.Time    `json:"criadaEm"`
}

func paraJSON(p db.Proposta, nome string) Proposta {
	out := Proposta{ID: p.ID.String(), Regra: p.Regra, Motivo: p.Motivo, Status: p.Status, Ferramenta: p.Ferramenta,
		ClienteID: p.ClienteID.String(), FatoID: p.FatoID.String(), MotivoRecusa: p.MotivoRecusa.String, CriadaEm: p.CriadaEm.Time}
	if p.ConversaID.Valid {
		out.ConversaID = p.ConversaID.String()
	}
	if p.DecididaPor.Valid {
		out.DecididaPor = &Responsavel{ID: p.DecididaPor.String(), Nome: nome}
	}
	if p.DecididaEm.Valid {
		out.DecididaEm = &p.DecididaEm.Time
	}
	return out
}
