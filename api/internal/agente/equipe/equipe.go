// Package equipe tem o que os agentes de domínio da equipe (spec 057) dividem: o pedido, a resposta e o laço de IA.
// Nenhuma ferramenta mora aqui; cada uma é do agente do domínio dono (decisão 017).
package equipe

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Limites de cada resposta de agente da equipe.
const (
	MaxTokens = 1024
	MaxPassos = 6
	Timeout   = 60 * time.Second
)

// Pedido é a conversa com a pessoa que perguntou; a última mensagem é a pergunta. O agente age com a identidade dela.
type Pedido struct {
	Quem      sessao.Identidade
	Mensagens []ia.Mensagem
	Agora     time.Time
	// Identidade é a identidade publicada do escritório (spec 062); vazia, o prompt fica como era.
	Identidade string
}

// Rascunho é a tarefa que o modelo entendeu da conversa.
type Rascunho struct {
	Descricao     string
	ResponsavelID pgtype.UUID
	Prazo         *time.Time
	PrazoComHora  bool
	Prioridade    string
	ListaID       pgtype.UUID
}

// Campos que podem faltar no rascunho.
const (
	FaltaDescricao   = "descricao"
	FaltaResponsavel = "responsavel"
	FaltaPrazo       = "prazo"
)

// PropostaNova é o rascunho com dado faltando: vira cartão para a pessoa completar; nada foi gravado.
type PropostaNova struct {
	Rascunho Rascunho
	Faltando []string
}

// Resposta é o texto para a conversa, as ferramentas usadas (só nomes), o uso somado e, no Tarefas, a proposta ou a
// tarefa criada.
type Resposta struct {
	Texto        string
	Ferramentas  []string
	Uso          ia.Uso
	Proposta     *PropostaNova
	TarefaCriada pgtype.UUID
}

// Regras é o que todo agente da equipe segue, depois do prompt do domínio.
const Regras = `Responda em português do Brasil, curto e direto, para uma pessoa da equipe do escritório.
Só responda com dado que uma ferramenta trouxe nesta conversa; nunca invente número, nome ou data. Se a ferramenta não
trouxe, diga que não achou. Não opine sobre o mérito de processo. Você não manda mensagem a cliente, não edita ficha de
cliente e não lança nem dá baixa em recebimento: se pedirem, diga que isso é feito pela pessoa na tela.
Não mostre ids, nomes de ferramenta nem mensagens de erro.`
