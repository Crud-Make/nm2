package tarefa

import (
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// maxHistoricoAlvo é o histórico de cada alvo no verMeta (spec 055-H, contrato).
const maxHistoricoAlvo = 50

// Tipos do alvo (TipoAlvoMeta).
const (
	AlvoNumero  = "numero"
	AlvoSimNao  = "sim_nao"
	AlvoMoeda   = "moeda"
	AlvoTarefas = "tarefas"
)

// HistoricoAlvoMeta é o schema HistoricoAlvoMeta.
type HistoricoAlvoMeta struct {
	ID       string      `json:"id"`
	AlvoID   string      `json:"alvoId"`
	Atual    *float64    `json:"atual,omitempty"`
	Feito    *bool       `json:"feito,omitempty"`
	Nota     string      `json:"nota,omitempty"`
	Usuario  Responsavel `json:"usuario"`
	CriadoEm time.Time   `json:"criadoEm"`
}

// AlvoMeta é o schema AlvoMeta; os campos de cada tipo só vêm no tipo dele e o histórico só no verMeta e no atualizar.
type AlvoMeta struct {
	ID                string               `json:"id"`
	MetaID            string               `json:"metaId"`
	Nome              string               `json:"nome"`
	Tipo              string               `json:"tipo"`
	Ordem             int32                `json:"ordem"`
	Progresso         float64              `json:"progresso"`
	Inicio            *float64             `json:"inicio,omitempty"`
	Alvo              *float64             `json:"alvo,omitempty"`
	Atual             *float64             `json:"atual,omitempty"`
	Unidade           *string              `json:"unidade,omitempty"`
	Feito             *bool                `json:"feito,omitempty"`
	ListaID           *string              `json:"listaId,omitempty"`
	TarefaIDs         []string             `json:"tarefaIds,omitempty"`
	TarefasConcluidas *int                 `json:"tarefasConcluidas,omitempty"`
	TarefasTotal      *int                 `json:"tarefasTotal,omitempty"`
	Historico         *[]HistoricoAlvoMeta `json:"historico,omitempty"`
}

// Meta é o schema Meta.
type Meta struct {
	ID           string        `json:"id"`
	Numero       int32         `json:"numero"`
	PastaID      *string       `json:"pastaId,omitempty"`
	Nome         string        `json:"nome"`
	Descricao    *string       `json:"descricao,omitempty"`
	Cor          *string       `json:"cor,omitempty"`
	Prazo        *string       `json:"prazo,omitempty"`
	Privada      bool          `json:"privada"`
	Progresso    float64       `json:"progresso"`
	Alvos        []AlvoMeta    `json:"alvos"`
	Donos        []Responsavel `json:"donos"`
	CriadoPor    Responsavel   `json:"criadoPor"`
	CriadoEm     time.Time     `json:"criadoEm"`
	AtualizadoEm time.Time     `json:"atualizadoEm"`
	ArquivadaEm  *time.Time    `json:"arquivadaEm,omitempty"`
}

// VeMetasPrivadas: o admin vê todas as privadas; os outros, só as de que são donos ou que criaram (a query filtra).
func VeMetasPrivadas(quem sessao.Identidade) bool { return quem.Papel == sessao.Admin }
