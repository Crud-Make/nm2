// Package ia é o único lugar que chama o provedor de IA (decisão 010); os módulos dependem só de Modelo.
package ia

import (
	"context"
	"encoding/json"
	"errors"
)

// Modelos usados pelos agentes (decisão 010).
const (
	ModeloConversa = "claude-sonnet-5-5"
	ModeloRapido   = "claude-haiku-5-5"
)

// Papéis de Mensagem.
const (
	PapelUsuario    = "usuario"
	PapelAssistente = "assistente"
)

var (
	// ErrChaveRecusada é a chave ausente ou recusada pelo provedor (401/403): o agente não liga.
	ErrChaveRecusada = errors.New("ia: chave recusada pelo provedor")
	// ErrIndisponivel é o provedor fora do ar, sobrecarregado ou lento (429, 5xx, timeout): tentar de novo depois.
	ErrIndisponivel = errors.New("ia: provedor indisponível")
)

// Modelo é a fronteira com o provedor de IA.
type Modelo interface {
	Conversar(ctx context.Context, p Pedido) (Resposta, error)
}

// Pedido é uma chamada ao modelo. O sistema vem em duas partes para o cache valer só na parte estável.
type Pedido struct {
	Modelo      string
	Estavel     string // instruções que não mudam entre turnos; recebe o ponto de cache
	Volatil     string // contexto do turno (hora, ficha, resumo); fica depois do cache
	Mensagens   []Mensagem
	Ferramentas []Ferramenta
	MaxTokens   int
}

// Mensagem é uma vez da conversa: texto, chamadas de ferramenta (assistente) ou resultados delas (usuario).
type Mensagem struct {
	Papel      string
	Texto      string
	Chamadas   []Chamada
	Resultados []Resultado
}

// Ferramenta é o que o modelo pode chamar; Esquema é o JSON Schema da entrada.
type Ferramenta struct {
	Nome      string
	Descricao string
	Esquema   json.RawMessage
}

// Chamada é o modelo pedindo para rodar uma ferramenta.
type Chamada struct {
	ID      string
	Nome    string
	Entrada json.RawMessage
}

// Resultado é a resposta de uma ferramenta, devolvida ao modelo na mensagem seguinte.
type Resultado struct {
	ChamadaID string
	Conteudo  string
	Erro      bool
}

// Resposta é o que o modelo devolveu e quanto custou.
type Resposta struct {
	Texto    string
	Chamadas []Chamada
	Uso      Uso
}

// Uso são os tokens da chamada e o custo em centavos de dólar.
type Uso struct {
	Modelo        string
	Entrada       int
	Saida         int
	CacheLida     int
	CacheEscrita  int
	CustoCentavos float64
}
