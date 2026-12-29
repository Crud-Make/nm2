// Package financeiro é dono dos honorários e das parcelas do escritório (spec 038-A).
package financeiro

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// Banco é o pool ou a transação em que o caso de uso roda.
type Banco = db.DBTX

// Transacional é o pool ou a transação: o caso de uso que publica no barramento abre a dele.
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// Eventos da spec 038 ("Eventos"): só ids e a origem; nunca nome, valor ou telefone.
var (
	EventoHonorarioCriado = eventos.Declarar("honorario.criado.v1")
	EventoParcelaBaixada  = eventos.Declarar("parcela.baixada.v1")
)

// formas do honorário; o CHECK da 0079 bate com elas.
var formas = map[string]bool{"avista": true, "parcelado": true, "exito": true}

// Erros dos casos de uso; o handler traduz em 404 e 409.
var (
	ErrHonorarioNaoEncontrado = errors.New("honorário não encontrado")
	ErrParcelaNaoEncontrada   = errors.New("parcela não encontrada")
	ErrContatoNaoEncontrado   = errors.New("contato não encontrado")
)

// ErrSituacao é a ação barrada pela situação atual (parcela paga, honorário cancelado); vira 409 com o título.
type ErrSituacao struct{ Titulo string }

func (e *ErrSituacao) Error() string { return e.Titulo }

// Pessoa é o usuário com o nome (schema Responsavel).
type Pessoa struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Contato é quem paga o honorário (schema ContatoHonorario).
type Contato struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Telefone string `json:"telefone,omitempty"`
}

// Parcela é o schema ParcelaHonorario; vencida é calculada na leitura, nunca gravada (item 6).
type Parcela struct {
	ID            string     `json:"id"`
	Numero        int32      `json:"numero"`
	ValorCentavos int64      `json:"valorCentavos"`
	Vencimento    string     `json:"vencimento"`
	Situacao      string     `json:"situacao"`
	Vencida       bool       `json:"vencida"`
	PagoEm        *time.Time `json:"pagoEm,omitempty"`
	BaixadoPor    *Pessoa    `json:"baixadoPor,omitempty"`
	CobradoEm     *time.Time `json:"cobradoEm,omitempty"`
}

// Honorario é o schema Honorario do contrato, com as parcelas em ordem.
type Honorario struct {
	ID                 string    `json:"id"`
	Contato            Contato   `json:"contato"`
	ClienteID          string    `json:"clienteId,omitempty"`
	ClienteNome        string    `json:"-"` // o nome da pasta, só para o Caco: a tela mostra o do contato
	Descricao          string    `json:"descricao"`
	ValorTotalCentavos int64     `json:"valorTotalCentavos"`
	Forma              string    `json:"forma"`
	Situacao           string    `json:"situacao"`
	Observacao         string    `json:"observacao,omitempty"`
	CriadoPor          *Pessoa   `json:"criadoPor,omitempty"`
	CriadoEm           time.Time `json:"criadoEm"`
	Parcelas           []Parcela `json:"parcelas"`
}

func honorarioDe(l db.ListarHonorariosRow) Honorario {
	h := Honorario{
		ID: l.ID.String(), Contato: Contato{ID: l.ContatoID.String(), Nome: l.ContatoNome}, ClienteID: idOuVazio(l.ClienteID),
		ClienteNome: l.ClienteNome.String, Descricao: l.Descricao, ValorTotalCentavos: l.ValorTotalCentavos, Forma: l.Forma, Situacao: l.Situacao,
		Observacao: l.Observacao.String, CriadoPor: pessoa(l.CriadoPorID, l.CriadoPorNome), CriadoEm: l.CriadoEm.Time,
		Parcelas: []Parcela{},
	}
	if l.ContatoCanal == "whatsapp" {
		h.Contato.Telefone = l.ContatoIDExterno
	}
	return h
}

func parcelaDe(l db.ListarParcelasRow, hoje time.Time) Parcela {
	return Parcela{
		ID: l.ID.String(), Numero: l.Numero, ValorCentavos: l.ValorCentavos, Vencimento: l.Vencimento.Time.Format(time.DateOnly),
		Situacao: l.Situacao, Vencida: l.Situacao == "aberta" && l.Vencimento.Time.Before(hoje),
		PagoEm: instante(l.PagoEm), BaixadoPor: pessoa(l.BaixadoPorID, l.BaixadoPorNome), CobradoEm: instante(l.CobradoEm),
	}
}

func pessoa(id pgtype.UUID, nome pgtype.Text) *Pessoa {
	if !id.Valid {
		return nil
	}
	return &Pessoa{id.String(), nome.String}
}

func instante(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func idOuVazio(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return id.String()
}
