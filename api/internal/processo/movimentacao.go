package processo

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Cliente é o contato ligado ao processo; o nome vem do módulo contato.
type Cliente struct {
	ID   pgtype.UUID
	Nome string
}

// Movimentacao é uma linha da aba; Texto só vem no detalhe e Cliente nulo é "sem cliente".
type Movimentacao struct {
	ID         pgtype.UUID
	ProcessoID pgtype.UUID
	NumeroCNJ  string
	Cliente    *Cliente
	Assunto    string
	Remetente  string
	RecebidoEm time.Time
	Texto      string
}

type clienteJSON struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

type movimentacaoJSON struct {
	ID         string       `json:"id"`
	ProcessoID string       `json:"processoId"`
	NumeroCNJ  string       `json:"numeroCnj"`
	Cliente    *clienteJSON `json:"cliente,omitempty"`
	Assunto    string       `json:"assunto"`
	Remetente  string       `json:"remetente"`
	RecebidoEm time.Time    `json:"recebidoEm"`
	Texto      string       `json:"texto,omitempty"`
}

func (m Movimentacao) paraJSON() movimentacaoJSON {
	j := movimentacaoJSON{
		ID: m.ID.String(), ProcessoID: m.ProcessoID.String(), NumeroCNJ: m.NumeroCNJ,
		Assunto: m.Assunto, Remetente: m.Remetente, RecebidoEm: m.RecebidoEm, Texto: m.Texto,
	}
	if m.Cliente != nil {
		j.Cliente = &clienteJSON{ID: m.Cliente.ID.String(), Nome: m.Cliente.Nome}
	}
	return j
}
