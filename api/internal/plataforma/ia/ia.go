// Package ia é o único lugar que chama o provedor de IA (decisão 038); os módulos dependem só de Modelo.
package ia

import (
	"context"
	"encoding/json"
	"errors"
)

// Modelos usados pelos agentes (decisão 038): o mesmo em tudo, "pra não gastar muito" (Thiago, 13/12/2026).
const (
	ModeloConversa = "gpt-6-luna"
	ModeloRapido   = "gpt-6-luna"
)

// Esforços de raciocínio do Pedido (reasoning.effort da Responses API).
const (
	EsforcoBaixo = "low"
	EsforcoMedio = "medium"
	EsforcoAlto  = "high"
)

// Papéis de Mensagem.
const (
	PapelUsuario    = "usuario"
	PapelAssistente = "assistente"
)

var (
	// ErrChaveRecusada é a chave ausente, recusada (401, 403) ou sem crédito (429 de crédito ou teto de gasto, que sai
	// no texto como "status 402"): o agente não liga.
	ErrChaveRecusada = errors.New("ia: chave recusada pelo provedor")
	// ErrIndisponivel é o provedor fora do ar, sobrecarregado ou lento (429 de ritmo, 5xx, timeout): tentar de novo depois.
	ErrIndisponivel = errors.New("ia: provedor indisponível")
	// ErrRecusado é o modelo recusando o pedido por política; a Resposta volta com o Uso para gravar o custo.
	ErrRecusado = errors.New("ia: o modelo recusou o pedido")
	// ErrPedidoInvalido é o 400/4xx de pedido que a API nunca vai aceitar (imagem grande demais etc.): não retentar.
	ErrPedidoInvalido = errors.New("ia: pedido recusado pela API")
	// ErrPesquisaWebDesligada é o 400 da conta com a pesquisa web desligada pelo administrador (decisão 022).
	ErrPesquisaWebDesligada = errors.New("ia: pesquisa web desligada na conta")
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
	MaxTokens   int    // teto do texto; a folga do raciocínio é somada no envio
	Esforco     string // reasoning.effort (EsforcoBaixo, EsforcoMedio, EsforcoAlto); vazio = EsforcoBaixo
	PesquisaWeb bool   // liga a web_search da OpenAI (decisão 022)
	// DominiosWeb restringe a web_search a esses sites (allowed_domains; subdomínios entram); vazio = sem restrição.
	DominiosWeb []string
}

// Mensagem é uma vez da conversa: texto, imagens, chamadas de ferramenta (assistente) ou resultados delas (usuario).
type Mensagem struct {
	Papel      string
	Texto      string
	Chamadas   []Chamada
	Resultados []Resultado
	Imagens    []Imagem        // só no papel usuario (ImagemAceita antes)
	Bruto      json.RawMessage // resposta do assistente como o provedor devolveu; vai no lugar de Texto e Chamadas
}

// Ferramenta é o que o modelo pode chamar; Esquema é o JSON Schema da entrada.
type Ferramenta struct {
	Nome      string
	Descricao string
	Esquema   json.RawMessage
	// Nivel é o grau de autonomia da ferramenta do Caco (spec 092): 1 leitura, 2 proposta/minuta, 3 executa com
	// aceite, 4 rotina sem aceite. Zero é sem classificação: o despacho do Caco recusa.
	Nivel int `json:"-"`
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
	Bruto    json.RawMessage // o raciocínio do modelo precisa voltar intacto entre as chamadas de ferramenta
	Citacoes []Citacao       // url_citation, na ordem do texto
	// TermosWeb são os que o provedor diz ter buscado na internet, na ordem; nem sempre ele diz.
	TermosWeb []string
	// Parada é end_turn, tool_use (pediu ferramenta) ou max_tokens (texto cortado): quem chama decide se o texto basta.
	Parada string
	// BuscaFalhou é alguma web_search_call com status failed: a resposta segue sem aquela busca.
	BuscaFalhou bool
}

// Mensagem é a resposta como entrada da próxima chamada do mesmo turno, com o raciocínio preservado.
func (r Resposta) Mensagem() Mensagem {
	return Mensagem{Papel: PapelAssistente, Texto: r.Texto, Chamadas: r.Chamadas, Bruto: r.Bruto}
}

// Uso são os tokens da chamada e o custo em centavos de dólar.
type Uso struct {
	Modelo        string
	Entrada       int // sem o cache, que vem em CacheLida e CacheEscrita
	Saida         int
	CacheLida     int
	CacheEscrita  int
	BuscasWeb     int // web_search_call com ação search; abrir página não conta
	CustoCentavos float64
}
