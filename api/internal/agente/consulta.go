package agente

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Eventos da consulta à equipe (spec 021, "Valor e medição"): só ids e códigos, nunca texto nem dado pessoal.
const (
	EventoConsultaAberta     = "consulta.aberta.v1"
	EventoConsultaAtualizada = "consulta.atualizada.v1"
	EventoConsultaRespondida = "consulta.respondida.v1"
)

// Estados da consulta (seção "Dados"): as duas primeiras são abertas, as outras fechadas.
const (
	ConsultaAguardandoEquipe  = "aguardando_equipe"
	ConsultaAguardandoCliente = "aguardando_cliente"
	ConsultaResolvida         = "resolvida"
	ConsultaAssumida          = "assumida"
	ConsultaCancelada         = "cancelada"
)

// Origem da consulta: o agente chamou a ferramenta, ou o sistema abriu no 2º veto de promessa (cenário 4).
const (
	OrigemAgente = "agente"
	OrigemVeto   = "veto"
)

// Quem fez cada evento da consulta.
const (
	QuemAgente  = "agente"
	QuemEquipe  = "equipe"
	QuemCliente = "cliente"
	QuemSistema = "sistema"
)

// Tipos de evento da consulta, como o contrato os lista.
const (
	EventoAberta     = "aberta"
	EventoRespondida = "respondida"
	EventoAtualizada = "atualizada"
	EventoFechada    = "fechada"
	EventoCobrada    = "cobrada"
)

// TiposDeConsulta são os tipos aceitos em ConsultaNova.
var TiposDeConsulta = []string{"agendamento", "duvida", "documento", "financeiro", "outro"}

// ErrConsultaNaoEncontrada vira 404: a consulta não existe no escritório (a de outro também não existe).
var ErrConsultaNaoEncontrada = errors.New("agente: consulta não encontrada")

// ErrJaTemConsulta vira 409 (cenário 3): uma consulta aberta por conversa.
var ErrJaTemConsulta = errors.New("agente: já existe consulta aberta nesta conversa")

// ErrConsultaForaDoEstado vira 409: a consulta não está no estado que a ação pede.
var ErrConsultaForaDoEstado = errors.New("agente: consulta fora do estado")

// Fala é uma das últimas falas congeladas ao abrir; Autor é cliente, agente ou equipe.
type Fala struct {
	Autor     string    `json:"autor"`
	Texto     string    `json:"texto"`
	EnviadaEm time.Time `json:"enviadaEm"`
}

// EventoConsulta é uma linha do histórico da consulta; Usuario inválido quando não foi alguém da equipe.
type EventoConsulta struct {
	Tipo, Quem string
	Usuario    pgtype.UUID
	Acao       string // só na resposta da equipe: resolvi, preciso_do_cliente ou assumir
	Texto      string // a resposta da equipe, o que o cliente trouxe ou o motivo de fechar
	CriadoEm   time.Time
}

// Consulta é a consulta à equipe como a tela e o turno a veem.
type Consulta struct {
	ID, ConversaID          pgtype.UUID
	Status, Tipo, Origem    string
	Titulo, Situacao, Falta string
	Falas                   []Fala
	Cobrancas               int
	AbertaEm                time.Time
	FechadaEm               time.Time // zero: aberta
	Eventos                 []EventoConsulta
}

// Aberta diz se a consulta ainda espera alguém (equipe ou cliente).
func (c Consulta) Aberta() bool {
	return c.Status == ConsultaAguardandoEquipe || c.Status == ConsultaAguardandoCliente
}

// ConsultaJSON é o schema Consulta do contrato.
type ConsultaJSON struct {
	ID         string               `json:"id"`
	ConversaID string               `json:"conversaId"`
	Status     string               `json:"status"`
	Tipo       string               `json:"tipo"`
	Titulo     string               `json:"titulo"`
	Situacao   string               `json:"situacao"`
	Falta      string               `json:"falta"`
	Origem     string               `json:"origem"`
	Falas      []Fala               `json:"falas"`
	Cobrancas  int                  `json:"cobrancas"`
	AbertaEm   time.Time            `json:"abertaEm"`
	FechadaEm  *time.Time           `json:"fechadaEm,omitempty"`
	Eventos    []EventoConsultaJSON `json:"eventos"`
}

// EventoConsultaJSON é o item de eventos do schema Consulta.
type EventoConsultaJSON struct {
	Tipo        string    `json:"tipo"`
	Quem        string    `json:"quem"`
	UsuarioNome string    `json:"usuarioNome,omitempty"`
	Acao        string    `json:"acao,omitempty"`
	Texto       string    `json:"texto,omitempty"`
	CriadoEm    time.Time `json:"criadoEm"`
}

// Usuarios são os ids de quem da equipe aparece nos eventos, para buscar os nomes de uma vez.
func (c Consulta) Usuarios() []pgtype.UUID {
	var ids []pgtype.UUID
	for _, e := range c.Eventos {
		if e.Usuario.Valid {
			ids = append(ids, e.Usuario)
		}
	}
	return ids
}

// JSON converte para o contrato; nomes traz o nome de cada usuário dos eventos.
func (c Consulta) JSON(nomes map[pgtype.UUID]string) ConsultaJSON {
	j := ConsultaJSON{
		ID: c.ID.String(), ConversaID: c.ConversaID.String(), Status: c.Status, Tipo: c.Tipo, Titulo: c.Titulo,
		Situacao: c.Situacao, Falta: c.Falta, Origem: c.Origem, Falas: c.Falas, Cobrancas: c.Cobrancas,
		AbertaEm: c.AbertaEm, Eventos: make([]EventoConsultaJSON, 0, len(c.Eventos)),
	}
	if j.Falas == nil {
		j.Falas = []Fala{}
	}
	if !c.FechadaEm.IsZero() {
		j.FechadaEm = &c.FechadaEm
	}
	for _, e := range c.Eventos {
		j.Eventos = append(j.Eventos, EventoConsultaJSON{
			Tipo: e.Tipo, Quem: e.Quem, UsuarioNome: nomes[e.Usuario], Acao: e.Acao, Texto: e.Texto,
			CriadoEm: e.CriadoEm,
		})
	}
	return j
}

// RespostaDaEquipe é o que a equipe decidiu, levado ao turno do retorno da consulta (cenário 7).
type RespostaDaEquipe struct{ Acao, Titulo, Falta, Texto string }
