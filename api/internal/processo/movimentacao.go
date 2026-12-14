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

// Movimentacao é uma linha da linha do tempo; Texto só vem no detalhe e Cliente nulo é "sem cliente".
// Assunto e Remetente ficam vazios na manual.
type Movimentacao struct {
	ID            pgtype.UUID
	ProcessoID    pgtype.UUID
	NumeroCNJ     string
	Cliente       *Cliente
	Origem        string
	Assunto       string
	Remetente     string
	RecebidoEm    time.Time
	DataMovimento time.Time
	Texto         string
	Leitura       *Leitura
	Prazo         *Prazo
	Ciencia       *Ciencia
	Advogado      *Cliente // mesmo formato {id, nome}: o Responsavel do contrato
	Caixa         *Cliente // caixa de e-mail por onde chegou, {id, nome} (spec 069)
	Tribunal      string
}

// Leitura é o que o Leitor (ou a equipe, que vence) gravou; nula enquanto não foi lida.
type Leitura struct {
	Situacao          string
	Tipo              string
	ResumoEquipe      string
	ResumoCliente     string
	EditadaPelaEquipe bool
	AvisadaEm         time.Time // zero = não avisada
}

// Prazo é o prazo da movimentação, com a data limite calculada por DataLimite.
type Prazo struct {
	ID         pgtype.UUID
	Dias       int32
	Corrido    bool
	DataLimite time.Time
	CumpridoEm time.Time // zero = em aberto
}

type clienteJSON struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

type leituraJSON struct {
	Situacao          string     `json:"situacao"`
	Tipo              string     `json:"tipo,omitempty"`
	ResumoEquipe      string     `json:"resumoEquipe,omitempty"`
	ResumoCliente     string     `json:"resumoCliente,omitempty"`
	EditadaPelaEquipe bool       `json:"editadaPelaEquipe"`
	AvisadaEm         *time.Time `json:"avisadaEm,omitempty"`
}

type prazoJSON struct {
	ID         string     `json:"id"`
	Dias       int32      `json:"dias"`
	Corrido    bool       `json:"corrido"`
	DataLimite string     `json:"dataLimite"`
	CumpridoEm *time.Time `json:"cumpridoEm,omitempty"`
}

type movimentacaoJSON struct {
	ID            string       `json:"id"`
	ProcessoID    string       `json:"processoId"`
	NumeroCNJ     string       `json:"numeroCnj"`
	Cliente       *clienteJSON `json:"cliente,omitempty"`
	Origem        string       `json:"origem"`
	Assunto       string       `json:"assunto,omitempty"`
	Remetente     string       `json:"remetente,omitempty"`
	RecebidoEm    time.Time    `json:"recebidoEm"`
	DataMovimento string       `json:"dataMovimento"`
	Texto         string       `json:"texto,omitempty"`
	Leitura       *leituraJSON `json:"leitura,omitempty"`
	Prazo         *prazoJSON   `json:"prazo,omitempty"`
	Ciencia       *cienciaJSON `json:"ciencia,omitempty"`
	Advogado      *clienteJSON `json:"advogado,omitempty"`
	Caixa         *clienteJSON `json:"caixa,omitempty"`
	Tribunal      string       `json:"tribunal,omitempty"`
}

func (m Movimentacao) paraJSON() movimentacaoJSON {
	j := movimentacaoJSON{
		ID: m.ID.String(), ProcessoID: m.ProcessoID.String(), NumeroCNJ: m.NumeroCNJ, Origem: m.Origem,
		Assunto: m.Assunto, Remetente: m.Remetente, RecebidoEm: m.RecebidoEm,
		DataMovimento: m.DataMovimento.Format(time.DateOnly), Texto: m.Texto, Tribunal: m.Tribunal,
	}
	if c := m.Ciencia; c != nil {
		j.Ciencia = &cienciaJSON{Em: c.Em, Por: clienteJSON{ID: c.Por.ID.String(), Nome: c.Por.Nome}}
	}
	if a := m.Advogado; a != nil {
		j.Advogado = &clienteJSON{ID: a.ID.String(), Nome: a.Nome}
	}
	if c := m.Caixa; c != nil {
		j.Caixa = &clienteJSON{ID: c.ID.String(), Nome: c.Nome}
	}
	if m.Cliente != nil {
		j.Cliente = &clienteJSON{ID: m.Cliente.ID.String(), Nome: m.Cliente.Nome}
	}
	if l := m.Leitura; l != nil {
		j.Leitura = &leituraJSON{Situacao: l.Situacao, Tipo: l.Tipo, ResumoEquipe: l.ResumoEquipe,
			ResumoCliente: l.ResumoCliente, EditadaPelaEquipe: l.EditadaPelaEquipe, AvisadaEm: horaOuNada(l.AvisadaEm)}
	}
	if m.Prazo != nil {
		p := m.Prazo.paraJSON()
		j.Prazo = &p
	}
	return j
}

func (p Prazo) paraJSON() prazoJSON {
	return prazoJSON{ID: p.ID.String(), Dias: p.Dias, Corrido: p.Corrido,
		DataLimite: p.DataLimite.Format(time.DateOnly), CumpridoEm: horaOuNada(p.CumpridoEm)}
}

func horaOuNada(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// leituraDe monta a leitura das colunas do LEFT JOIN; situação nula = ainda não lida.
func leituraDe(situacao, tipo, resumoEquipe, resumoCliente pgtype.Text, editada bool, avisadaEm pgtype.Timestamptz) *Leitura {
	if !situacao.Valid {
		return nil
	}
	return &Leitura{Situacao: situacao.String, Tipo: tipo.String, ResumoEquipe: resumoEquipe.String,
		ResumoCliente: resumoCliente.String, EditadaPelaEquipe: editada, AvisadaEm: avisadaEm.Time}
}

// prazoDe monta o prazo das colunas do LEFT JOIN; id nulo = sem prazo.
func prazoDe(id pgtype.UUID, dias pgtype.Int4, corrido pgtype.Bool, limite pgtype.Date, cumprido pgtype.Timestamptz) *Prazo {
	if !id.Valid {
		return nil
	}
	return &Prazo{ID: id, Dias: dias.Int32, Corrido: corrido.Bool, DataLimite: limite.Time, CumpridoEm: cumprido.Time}
}
