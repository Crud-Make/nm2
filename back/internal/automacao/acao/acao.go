// Package acao executa as ações de uma regra de automação e diz por que cada uma pulou ou falhou (spec 018).
package acao

import (
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// Tipos de ação do contrato (AcaoAutomacao.tipo).
const (
	MandarMensagem = "mandar_mensagem"
	PorEtiqueta    = "por_etiqueta"
	DeixarNota     = "deixar_nota"
	PassarHumano   = "passar_humano"
	AvisarSistema  = "avisar_sistema"
)

// Tipos de ação de tarefa (spec 055-E2).
const (
	MudarStatus        = "mudar_status"
	DefinirResponsavel = "definir_responsavel"
	DefinirPrioridade  = "definir_prioridade"
	Comentar           = "comentar"
	MoverLista         = "mover_lista"
	PorTag             = "por_tag"
	TirarTag           = "tirar_tag"
	Triar              = "triar"
	// MandarParaSprintAtual é da spec 055-J.
	MandarParaSprintAtual = "mandar_para_sprint_atual"
)

// Status de uma ação executada.
const (
	Sucesso = "sucesso"
	Falhou  = "falhou"
	Pulada  = "pulada"
)

// Config espelha AcaoAutomacao do contrato; o motor lê o jsonb da regra direto nela.
type Config struct {
	Tipo       string      `json:"tipo"`
	Texto      string      `json:"texto,omitempty"`
	TemplateID pgtype.UUID `json:"templateId,omitzero"`
	Etiquetas  []string    `json:"etiquetas,omitempty"`
	Nota       string      `json:"nota,omitempty"`
	Motivo     string      `json:"motivo,omitempty"`
	DestinoID  pgtype.UUID `json:"destinoId,omitzero"`
	// Os da tarefa; comentar usa o Texto.
	StatusID   pgtype.UUID   `json:"statusId,omitzero"`
	Modo       string        `json:"modo,omitempty"`
	UsuarioIDs []pgtype.UUID `json:"usuarioIds,omitempty"`
	Prioridade string        `json:"prioridade,omitempty"`
	ListaID    pgtype.UUID   `json:"listaId,omitzero"`
	TagID      pgtype.UUID   `json:"tagId,omitzero"`
	// Os do triar (spec 055-L1); a prioridade é a de cima, opcional nele.
	Candidatos     []pgtype.UUID `json:"candidatos,omitempty"`
	Criterio       string        `json:"criterio,omitempty"`
	PrazoDiasUteis *int          `json:"prazoDiasUteis,omitempty"` // nulo = sem prazo; 0 é 422
	PastaID        pgtype.UUID   `json:"pastaId,omitzero"`
}

// Contexto é de onde a ação vem: a execução da regra sobre uma conversa ou uma tarefa. AlvoTipo vazio é conversa.
type Contexto struct {
	TenantID, RegraID, ExecucaoID, ConversaID, ContatoID pgtype.UUID
	RegraNome                                            string
	AlvoTipo                                             gatilho.Alvo
	TarefaID                                             pgtype.UUID
	Fonte                                                string
}

func (c Contexto) alvo() gatilho.Alvo {
	if c.AlvoTipo == "" {
		return gatilho.AlvoConversa
	}
	return c.AlvoTipo
}

// CabeNoAlvo diz se a ação roda no alvo da regra; a regra que não cabe é recusada ao salvar.
func CabeNoAlvo(tipo string, alvo gatilho.Alvo) bool {
	return motivoDoAlvo(Contexto{AlvoTipo: alvo}, tipo) == ""
}

// motivoDoAlvo diz por que a ação não roda no alvo da execução; vazio é que roda (o tipo desconhecido a validação
// recusa).
func motivoDoAlvo(c Contexto, tipo string) string {
	dono, ok := alvoDe(tipo)
	switch {
	case !ok || dono == AlvoAmbos || dono == c.alvo():
		return ""
	case dono == gatilho.AlvoConversa:
		return MotivoSoDeConversa
	}
	return MotivoSoDeTarefa
}

// Resultado é o desfecho da ação; Motivo é um código estável com frase em Frase.
type Resultado struct {
	Status string
	Motivo string
	// Escolhido é quem o triar pôs de responsável; fica gravado na execução para o rodízio da próxima.
	Escolhido pgtype.UUID
}

// Executor roda as ações; precisa da conversa porque é ela quem manda mensagem e guarda templates.
type Executor struct {
	pool      *pgxpool.Pool
	conversas *conversa.Modulo
}

// New monta o executor com o pool e a caixa já ligada à Meta pelo main.
func New(pool *pgxpool.Pool, conversas *conversa.Modulo) *Executor {
	return &Executor{pool: pool, conversas: conversas}
}

// MandaMensagem diz se a ação fala com o cliente; o motor segura a execução fora do horário de envio.
func MandaMensagem(a Config) bool { return a.Tipo == MandarMensagem }
