// Package audiencia é dono das audiências e do barema de preparação (spec 033).
package audiencia

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Banco é o pool ou a transação em que o caso de uso roda.
type Banco = db.DBTX

// Transacional é o pool ou a transação: o caso de uso que publica no barramento abre a dele.
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// Eventos da spec 033 ("Valor e medição"): só ids, tipo e categoria; nunca nome, CPF ou valor.
const (
	tituloNaoEncontrada     = "Audiência não encontrada"
	tituloItemNaoEncontrado = "Item do barema não encontrado"
)

// EventoCadastrada sai no barramento na transação que criou a audiência; o agente de Tarefas assina (spec 045).
var EventoCadastrada = eventos.Declarar("audiencia.cadastrada.v1")

// EventoItemConcluido sai no barramento (spec 043) na transação que concluiu o item.
var EventoItemConcluido = eventos.Declarar("audiencia.item_barema_concluido.v1")

// ErrNaoEncontrada vira 404: inexistente ou de outro escritório (cenário 13).
var ErrNaoEncontrada = errors.New("audiência não encontrada")

// status que o contrato aceita; o CHECK da 0071 bate com ele. O tipo vale pela lista tipo_audiencia.
var status = map[string]bool{"agendada": true, "realizada": true, "cancelada": true, "redesignada": true}

// Pessoa é o cliente, o advogado, o colaborador ou quem concluiu o item.
type Pessoa struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Audiencia é a linha da lista (schema AudienciaDaLista).
type Audiencia struct {
	ID                   string     `json:"id"`
	Titulo               string     `json:"titulo,omitempty"`
	Cliente              Pessoa     `json:"cliente"`
	ProcessoID           string     `json:"processoId,omitempty"`
	NumeroProcesso       string     `json:"numeroProcesso,omitempty"`
	Tipo                 string     `json:"tipo"`
	DataHora             time.Time  `json:"dataHora"`
	DataHoraFim          *time.Time `json:"dataHoraFim,omitempty"`
	Local                string     `json:"local,omitempty"`
	Link                 string     `json:"link,omitempty"`
	Status               string     `json:"status"`
	Advogado             *Pessoa    `json:"advogado,omitempty"`
	Colaborador          *Pessoa    `json:"colaborador,omitempty"`
	Preparo              int        `json:"preparo"`
	Semaforo             Semaforo   `json:"semaforo"`
	ClienteCiente        bool       `json:"clienteCiente"`
	TestemunhasPendentes int64      `json:"testemunhasPendentes"`
}

// linha são as colunas comuns da lista e do detalhe.
type linha struct {
	ID, ClienteID, ProcessoID, AdvogadoID, ColaboradorID pgtype.UUID
	ClienteNome, Tipo, Status                            string
	NumeroManual, NumeroCnj, Local, Link, Titulo         pgtype.Text
	AdvogadoNome, ColaboradorNome                        pgtype.Text
	DataHora, DataHoraFim                                pgtype.Timestamptz
	TotalItens, ItensFeitos, TestemunhasPendentes        int64
	ClienteCientePendente                                bool
}

// audiencia calcula preparo e semáforo da linha, no servidor (cenários 8 e 9).
func (l linha) audiencia(agora time.Time) Audiencia {
	pct := preparo(l.TotalItens, l.ItensFeitos)
	numero := l.NumeroManual.String
	if l.NumeroCnj.Valid {
		numero = processo.FormatarCNJ(l.NumeroCnj.String)
	}
	a := Audiencia{
		ID: l.ID.String(), Titulo: l.Titulo.String, Cliente: Pessoa{l.ClienteID.String(), l.ClienteNome}, NumeroProcesso: numero, Tipo: l.Tipo,
		DataHora: l.DataHora.Time, Local: l.Local.String, Link: l.Link.String, Status: l.Status,
		Advogado: pessoa(l.AdvogadoID, l.AdvogadoNome), Colaborador: pessoa(l.ColaboradorID, l.ColaboradorNome),
		Preparo: pct, Semaforo: semaforo(l.Status, l.DataHora.Time, agora, pct, l.TestemunhasPendentes),
		ClienteCiente: !l.ClienteCientePendente, TestemunhasPendentes: l.TestemunhasPendentes,
	}
	if l.DataHoraFim.Valid {
		a.DataHoraFim = &l.DataHoraFim.Time
	}
	if l.ProcessoID.Valid {
		a.ProcessoID = l.ProcessoID.String()
	}
	return a
}

func pessoa(id pgtype.UUID, nome pgtype.Text) *Pessoa {
	if !id.Valid {
		return nil
	}
	return &Pessoa{id.String(), nome.String}
}

func textoOuNulo(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
