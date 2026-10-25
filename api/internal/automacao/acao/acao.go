// Package acao executa as ações de uma regra de automação e diz por que cada uma pulou ou falhou (spec 018).
package acao

import (
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// Tipos de ação do contrato (AcaoAutomacao.tipo).
const (
	MandarMensagem = "mandar_mensagem"
	PorEtiqueta    = "por_etiqueta"
	DeixarNota     = "deixar_nota"
	PassarHumano   = "passar_humano"
	AvisarSistema  = "avisar_sistema"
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
}

// Contexto é de onde a ação vem: a execução da regra sobre uma conversa.
type Contexto struct {
	TenantID, RegraID, ExecucaoID, ConversaID, ContatoID pgtype.UUID
	RegraNome                                            string
}

// Resultado é o desfecho da ação; Motivo é um código estável com frase em Frase.
type Resultado struct {
	Status string
	Motivo string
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
