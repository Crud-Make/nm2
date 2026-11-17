// Package tarefa é dono das tarefas do escritório e das observações delas (spec 045-A).
package tarefa

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Banco é o pool ou a transação em que o caso de uso roda.
type Banco = db.DBTX

// Transacional é o pool ou a transação: o caso de uso que publica no barramento abre a dele.
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// Eventos da spec 045 (item 7): só ids e a origem; nunca a descrição, que pode ter dado pessoal.
var (
	EventoCriada    = eventos.Declarar("tarefa.criada.v1")
	EventoConcluida = eventos.Declarar("tarefa.concluida.v1")
	EventoAtribuida = eventos.Declarar("tarefa.atribuida.v1")
)

// Origens da tarefa (spec 045, item 1; agente_interno, spec 057); o CHECK da 0075 e da 0150 bate com elas.
const (
	OrigemPessoa          = "pessoa"
	OrigemAgenteTarefas   = "agente_tarefas"
	OrigemAgenteProcessos = "agente_processos"
	OrigemOrquestrador    = "orquestrador"
	OrigemAgenteInterno   = "agente_interno"
)

const tituloNaoEncontrada = "Tarefa não encontrada"

// ErrNaoEncontrada vira 404: inexistente ou de outro escritório.
var ErrNaoEncontrada = errors.New("tarefa não encontrada")

// Listas fechadas do contrato (PrioridadeTarefa, StatusTarefa).
var (
	prioridades     = map[string]bool{"baixa": true, "media": true, "alta": true, "urgente": true}
	statusValidos   = map[string]bool{"pendente": true, "em_andamento": true, "concluida": true}
	origensDeAgente = map[string]bool{OrigemAgenteTarefas: true, OrigemAgenteProcessos: true, OrigemOrquestrador: true}
)

// Responsavel é o usuário com o nome (schema Responsavel).
type Responsavel struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Tarefa é o schema Tarefa do contrato.
type Tarefa struct {
	ID             string       `json:"id"`
	Descricao      string       `json:"descricao"`
	Responsavel    *Responsavel `json:"responsavel,omitempty"`
	Prioridade     string       `json:"prioridade"`
	Prazo          *time.Time   `json:"prazo,omitempty"`
	Status         string       `json:"status"`
	PrecisaAjuda   bool         `json:"precisaAjuda"`
	Fatal          bool         `json:"fatal"`
	ClienteID      string       `json:"clienteId,omitempty"`
	ProcessoID     string       `json:"processoId,omitempty"`
	AudienciaID    string       `json:"audienciaId,omitempty"`
	MovimentacaoID string       `json:"movimentacaoId,omitempty"`
	Origem         string       `json:"origem"`
	Motivo         string       `json:"motivo,omitempty"`
	ConcluidaPor   *Responsavel `json:"concluidaPor,omitempty"`
	ConcluidaEm    *time.Time   `json:"concluidaEm,omitempty"`
	CriadaEm       time.Time    `json:"criadaEm"`
	AtualizadaEm   time.Time    `json:"atualizadaEm"`
	Tipo           string       `json:"tipo"`
	Inicio         *time.Time   `json:"inicio,omitempty"`
	DuracaoMin     *int32       `json:"duracaoMin,omitempty"`
	ContatoID      string       `json:"contatoId,omitempty"`
	LinkReuniao    string       `json:"linkReuniao,omitempty"`
	TestemunhaID   string       `json:"testemunhaId,omitempty"`
	ListaID        string       `json:"listaId,omitempty"`
	StatusID       string       `json:"statusId,omitempty"`
	// Spec 055-B: os campos do ClickNM.
	TarefaPaiID   string             `json:"tarefaPaiId,omitempty"`
	TipoID        string             `json:"tipoId,omitempty"`
	DescricaoRica json.RawMessage    `json:"descricaoRica,omitempty"`
	Responsaveis  []Responsavel      `json:"responsaveis"`
	Observadores  []Responsavel      `json:"observadores"`
	Tags          []TagTarefa        `json:"tags"`
	PrazoComHora  bool               `json:"prazoComHora"`
	EstimativaMin *int32             `json:"estimativaMin,omitempty"`
	Pontos        *int32             `json:"pontos,omitempty"`
	Recorrencia   json.RawMessage    `json:"recorrencia,omitempty"`
	ArquivadaEm   *time.Time         `json:"arquivadaEm,omitempty"`
	Subtarefas    ContagemSubtarefas `json:"subtarefas"`
	Checklist     ContagemChecklist  `json:"checklist"`
	Avisos        []string           `json:"avisos,omitempty"`
}

// tarefaDe monta o schema da linha; o fatal vem do banco (cenário 3).
func tarefaDe(l db.BuscarTarefaRow) Tarefa {
	return Tarefa{
		ID: l.ID.String(), Descricao: l.Descricao, Responsavel: responsavel(l.ResponsavelID, l.ResponsavelNome),
		Prioridade: l.Prioridade, Prazo: instante(l.Prazo), Status: l.Status, PrecisaAjuda: l.PrecisaAjuda, Fatal: l.Fatal,
		ClienteID: idOuVazio(l.ClienteID), ProcessoID: idOuVazio(l.ProcessoID), AudienciaID: idOuVazio(l.AudienciaID),
		MovimentacaoID: idOuVazio(l.MovimentacaoID), Origem: l.Origem, Motivo: l.Motivo.String,
		ConcluidaPor: responsavel(l.ConcluidaPor, l.ConcluidaPorNome), ConcluidaEm: instante(l.ConcluidaEm),
		CriadaEm: l.CriadaEm.Time, AtualizadaEm: l.AtualizadaEm.Time,
		Tipo: l.Tipo, Inicio: instante(l.Inicio), DuracaoMin: minutos(l.DuracaoMin), ContatoID: idOuVazio(l.ContatoID),
		LinkReuniao: l.LinkReuniao.String, TestemunhaID: idOuVazio(l.TestemunhaID),
		ListaID: idOuVazio(l.ListaID), StatusID: idOuVazio(l.StatusID), TarefaPaiID: idOuVazio(l.TarefaPaiID),
		TipoID: idOuVazio(l.TipoID), DescricaoRica: l.DescricaoRica, PrazoComHora: l.PrazoComHora,
		EstimativaMin: minutos(l.EstimativaMin), Pontos: minutos(l.Pontos), Recorrencia: l.Recorrencia,
		ArquivadaEm:  instante(l.ArquivadaEm),
		Responsaveis: []Responsavel{}, Observadores: []Responsavel{}, Tags: []TagTarefa{},
	}
}

func responsavel(id pgtype.UUID, nome pgtype.Text) *Responsavel {
	if !id.Valid {
		return nil
	}
	return &Responsavel{id.String(), nome.String}
}

func instante(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func minutos(n pgtype.Int4) *int32 {
	if !n.Valid {
		return nil
	}
	return &n.Int32
}

func idOuVazio(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return id.String()
}

func textoOuNulo(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
