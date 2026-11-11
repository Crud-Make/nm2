package tarefa

import (
	"errors"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Limites das metas (spec 055-H, contrato).
const (
	maxAlvosMeta       = 50
	maxDonosMeta       = 20
	maxTarefasAlvo     = 500
	maxNotaAlvo        = 1000
	maxHistoricoAlvo   = 50
	corpoMaxMeta       = 16384
	corpoMaxAlvoMeta   = 32768
	moedaPadraoMeta    = "BRL"
	tituloMetaSumiu    = "Meta não encontrada"
	tituloAlvoSumiu    = "Alvo não encontrado"
	tituloPastaSumiu   = "Pasta não encontrada"
	tituloSoDonoDaMeta = "Só os donos, quem criou, o gestor ou o admin mexem na meta"
)

// Tipos do alvo (TipoAlvoMeta).
const (
	alvoNumero  = "numero"
	alvoSimNao  = "sim_nao"
	alvoMoeda   = "moeda"
	alvoTarefas = "tarefas"
)

// Erros das metas; o falharMeta dá o status de cada um.
var (
	ErrMetaNaoEncontrada = errors.New("meta não encontrada")
	ErrAlvoNaoEncontrado = errors.New("alvo da meta não encontrado")
	ErrPastaMetaSumiu    = errors.New("pasta de metas não encontrada")
	ErrSoDonoDaMeta      = errors.New("só os donos, quem criou, o gestor ou o admin mexem na meta")
	errChaveMetaDeOutro  = &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "A Idempotency-Key já foi usada em outro item"}
	errLimiteAlvosMeta   = &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "A meta já tem 50 alvos", Detalhe: "alvos"}
)

// PastaMetas é o schema PastaMetas.
type PastaMetas struct {
	ID       string    `json:"id"`
	Nome     string    `json:"nome"`
	Ordem    int32     `json:"ordem"`
	CriadoEm time.Time `json:"criadoEm"`
}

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

// veMetasPrivadas: o admin vê todas as privadas; os outros, só as de que são donos ou que criaram (a query filtra).
func veMetasPrivadas(quem sessao.Identidade) bool { return quem.Papel == sessao.Admin }

// mexeNaMeta: editar, apagar e atualizar é dos donos e de quem criou (doUsuario), do gestor e do admin (os outros = 403).
func mexeNaMeta(quem sessao.Identidade, doUsuario bool) bool {
	return doUsuario || quem.Papel.Alcanca(sessao.Gestor)
}

// regraCampoMeta é o 422 com o campo no detail.
func regraCampoMeta(titulo, campo string) error {
	return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: titulo, Detalhe: campo}
}
