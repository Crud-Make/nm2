package agenda

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
)

// ReuniaoMarcada é uma reunião marcada do escritório, com o nome do cliente (spec 063, agente da equipe).
type ReuniaoMarcada struct {
	ID          pgtype.UUID
	ConversaID  pgtype.UUID
	Inicio      time.Time
	Fim         time.Time
	Cliente     string
	Responsavel pgtype.UUID // quem assumiu a conversa; zero = ninguém
}

// MaxReunioesDoPeriodo é o corte de ReunioesDoPeriodo: a lista desse tamanho pode estar incompleta.
const MaxReunioesDoPeriodo = 50

// ReunioesDoPeriodo devolve as reuniões marcadas com início em [de, ate), a mais cedo primeiro, até 50.
func (m *Modulo) ReunioesDoPeriodo(ctx context.Context, tenant pgtype.UUID, de, ate time.Time) ([]ReuniaoMarcada, error) {
	return m.ReunioesDoCliente(ctx, tenant, "", de, ate)
}

// ReunioesDoCliente é a ReunioesDoPeriodo só dos clientes cujo nome contém o texto dito, sem acento nem maiúscula.
func (m *Modulo) ReunioesDoCliente(ctx context.Context, tenant pgtype.UUID, nome string, de, ate time.Time) ([]ReuniaoMarcada, error) {
	rs, err := db.New(m.pool).ListarReunioesDoPeriodo(ctx, db.ListarReunioesDoPeriodoParams{
		TenantID: tenant, De: pgtype.Timestamptz{Time: de, Valid: true}, Ate: pgtype.Timestamptz{Time: ate, Valid: true}, Cliente: nome,
	})
	if err != nil {
		return nil, fmt.Errorf("listar reuniões do período: %w", err)
	}
	itens := make([]ReuniaoMarcada, len(rs))
	for i, r := range rs {
		itens[i] = ReuniaoMarcada{ID: r.ID, ConversaID: r.ConversaID, Inicio: r.Inicio.Time, Fim: r.Fim.Time, Cliente: r.Cliente, Responsavel: r.AssumidaPor}
	}
	return itens, nil
}

// ClienteComConversa é um contato achado pelo nome e a conversa mais recente dele.
type ClienteComConversa struct {
	Nome       string
	ConversaID pgtype.UUID
}

// MaxConversasDoCliente é o corte de ConversasDoCliente: a lista desse tamanho pode estar incompleta.
const MaxConversasDoCliente = 5

// ConversasDoCliente acha até 5 contatos do tenant cujo nome contém o texto dito, sem acento nem maiúscula.
func (m *Modulo) ConversasDoCliente(ctx context.Context, tenant pgtype.UUID, nome string) ([]ClienteComConversa, error) {
	rs, err := db.New(m.pool).BuscarConversasPorCliente(ctx, db.BuscarConversasPorClienteParams{TenantID: tenant, Nome: nome})
	if err != nil {
		return nil, fmt.Errorf("buscar cliente pelo nome: %w", err)
	}
	itens := make([]ClienteComConversa, len(rs))
	for i, r := range rs {
		itens[i] = ClienteComConversa{Nome: r.Nome, ConversaID: r.ConversaID}
	}
	return itens, nil
}
