package agente

import (
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// Eventos do retorno (spec 028, "Valor e medição"): só ids e o código do motivo, nunca texto nem dado pessoal.
const (
	EventoRetornoAgendado  = "retorno.agendado.v1"
	EventoRetornoDisparado = "retorno.disparado.v1"
	EventoRetornoCancelado = "retorno.cancelado.v1"
)

// Faixa válida da data do retorno (cenário 2) e os tamanhos do contrato (RetornoNovo).
const (
	antecedenciaMinima = 5 * time.Minute
	horizonteMaximo    = 180 * 24 * time.Hour
	motivoMaximo       = 500
	prometidoMaximo    = 1000
)

// ErrSemRetorno quer dizer que a conversa não tem retorno agendado (204 no ver, 404 no remarcar e no cancelar).
var ErrSemRetorno = errors.New("agente: sem retorno agendado")

// ErrConversaNaoEncontrada vira 404: a conversa não existe no escritório (a de outro também não existe).
var ErrConversaNaoEncontrada = errors.New("agente: conversa não encontrada")

// JaTemRetornoError vira 409 (cenário 3): um retorno vivo por conversa; ParaQuando é o que já está agendado.
type JaTemRetornoError struct{ ParaQuando time.Time }

func (e *JaTemRetornoError) Error() string {
	return "Já há retorno agendado para " + dataDoEscritorio(e.ParaQuando)
}

// ForaDaFaixaError vira 422 (cenário 2): o modelo não sabe a data de hoje, então a recusa ensina agora e a faixa.
type ForaDaFaixaError struct{ Agora time.Time }

func (e *ForaDaFaixaError) Error() string {
	return fmt.Sprintf("Agora é %s; a faixa válida vai de %s a %s.", dataDoEscritorio(e.Agora),
		dataDoEscritorio(e.Agora.Add(antecedenciaMinima)), dataDoEscritorio(e.Agora.Add(horizonteMaximo)))
}

// NovoRetorno é o que a equipe ou o agente combinou: motivo, quando e o que foi prometido.
type NovoRetorno struct {
	Motivo     string
	Prometido  string
	ParaQuando time.Time
}

// validar confere os campos (400) e a faixa da data (422) contra o relógio de quem pede.
func (n NovoRetorno) validar(agora time.Time) error {
	switch {
	case n.Motivo == "" || utf8.RuneCountInString(n.Motivo) > motivoMaximo:
		return &ErroCampo{"motivo", "informe o motivo, até 500 caracteres"}
	case n.Prometido == "" || utf8.RuneCountInString(n.Prometido) > prometidoMaximo:
		return &ErroCampo{"prometido", "informe o que foi combinado, até 1000 caracteres"}
	case n.ParaQuando.Before(agora.Add(antecedenciaMinima)) || n.ParaQuando.After(agora.Add(horizonteMaximo)):
		return &ForaDaFaixaError{Agora: agora}
	}
	return nil
}

// Retorno é o retorno agendado como a tela e o modelo o veem.
type Retorno struct {
	ID, ConversaID     pgtype.UUID
	Motivo, Prometido  string
	ParaQuando         time.Time
	AgendadoPor        pgtype.UUID // inválido: o agente agendou
	CriadoEm           time.Time
	CanceladoEm        time.Time // zero: não cancelado
	MotivoCancelamento string
}

func retornoDe(r db.Retorno) Retorno {
	return Retorno{
		ID: r.ID, ConversaID: r.ConversaID, Motivo: r.Motivo, Prometido: r.Prometido, ParaQuando: r.ParaQuando.Time,
		AgendadoPor: r.AgendadoPorUsuario, CriadoEm: r.CriadoEm.Time, CanceladoEm: r.CanceladoEm.Time,
		MotivoCancelamento: r.MotivoCancelamento.String,
	}
}

// dataDoEscritorio escreve a data no fuso de São Paulo, como o escritório e o cliente falam.
func dataDoEscritorio(t time.Time) string {
	return t.In(fusoDoMes).Format("02/01/2006 15:04") + " (horário de Brasília)"
}

// quemFez é o valor do log: agente ou equipe, nunca o nome.
func quemFez(usuario pgtype.UUID) string {
	if usuario.Valid {
		return "equipe"
	}
	return "agente"
}
