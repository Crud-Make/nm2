package ia

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Formato da Messages API (skill claude-api, curl/examples.md: tool use e cache_control no system).
type corpoPedido struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	System    []blocoTexto    `json:"system,omitempty"`
	Messages  []mensagemAPI   `json:"messages"`
	Tools     []ferramentaAPI `json:"tools,omitempty"`
	Output    *configSaida    `json:"output_config,omitempty"`
	Stream    bool            `json:"stream,omitempty"`
}

// configSaida é o output_config da Messages API; nele vai o esforço (raciocínio adaptativo, sem budget_tokens).
type configSaida struct {
	Effort string `json:"effort"`
}

type blocoTexto struct {
	Type         string        `json:"type"`
	Text         string        `json:"text"`
	CacheControl *cacheControl `json:"cache_control,omitempty"`
}

type cacheControl struct {
	Type string `json:"type"`
}

type mensagemAPI struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// ferramentaAPI é a ferramenta do cliente (name, description, input_schema) ou a de servidor (type, name, max_uses).
type ferramentaAPI struct {
	Type        string          `json:"type,omitempty"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema,omitempty"`
	MaxUses     int             `json:"max_uses,omitempty"`
	// AllowedDomains só na web_search (decisão 022, spec 066-A).
	AllowedDomains []string `json:"allowed_domains,omitempty"`
}

type blocoAPI struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   string          `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
	Source    *fonteImagem    `json:"source,omitempty"`
}

type corpoResposta struct {
	Content    json.RawMessage `json:"content"`
	StopReason string          `json:"stop_reason"`
	Usage      struct {
		Input       int `json:"input_tokens"`
		Output      int `json:"output_tokens"`
		CacheRead   int `json:"cache_read_input_tokens"`
		CacheCreate int `json:"cache_creation_input_tokens"`
		Servidor    struct {
			BuscasWeb int `json:"web_search_requests"`
		} `json:"server_tool_use"`
	} `json:"usage"`
}

var errMensagemVazia = errors.New("ia: mensagem sem conteúdo")

// montar traduz o Pedido; o ponto de cache fica no fim do Estavel, então ferramentas e instruções entram no cache.
func montar(p Pedido) (corpoPedido, error) {
	c := corpoPedido{Model: p.Modelo, MaxTokens: p.MaxTokens}
	if p.Esforco != "" {
		c.Output = &configSaida{Effort: p.Esforco}
	}
	if p.Estavel != "" {
		c.System = append(c.System, blocoTexto{Type: "text", Text: p.Estavel, CacheControl: &cacheControl{Type: "ephemeral"}})
	}
	if p.Volatil != "" {
		c.System = append(c.System, blocoTexto{Type: "text", Text: p.Volatil})
	}
	for _, f := range p.Ferramentas {
		c.Tools = append(c.Tools, ferramentaAPI{Name: f.Nome, Description: f.Descricao, InputSchema: f.Esquema})
	}
	if p.PesquisaWeb {
		busca := ferramentaPesquisaWeb
		busca.AllowedDomains = p.DominiosWeb
		c.Tools = append(c.Tools, busca)
	}
	for i, m := range p.Mensagens {
		api, err := mensagem(m)
		if err != nil {
			return corpoPedido{}, fmt.Errorf("mensagem %d: %w", i, err)
		}
		c.Messages = append(c.Messages, api)
	}
	return c, nil
}

func mensagem(m Mensagem) (mensagemAPI, error) {
	switch m.Papel {
	case PapelAssistente:
		if len(m.Bruto) > 0 {
			return mensagemAPI{Role: "assistant", Content: m.Bruto}, nil
		}
		return conteudo("assistant", m.blocosAssistente())
	case PapelUsuario:
		return conteudo("user", m.blocosUsuario())
	default:
		return mensagemAPI{}, fmt.Errorf("ia: papel desconhecido %q", m.Papel)
	}
}

func (m Mensagem) blocosAssistente() []blocoAPI {
	var b []blocoAPI
	if m.Texto != "" {
		b = append(b, blocoAPI{Type: "text", Text: m.Texto})
	}
	for _, c := range m.Chamadas {
		entrada := c.Entrada
		if len(entrada) == 0 {
			entrada = json.RawMessage(`{}`) // a API exige input mesmo sem argumento
		}
		b = append(b, blocoAPI{Type: "tool_use", ID: c.ID, Name: c.Nome, Input: entrada})
	}
	return b
}

// blocosUsuario põe os resultados, depois as imagens, antes do texto: a API exige tool_result no começo da mensagem.
func (m Mensagem) blocosUsuario() []blocoAPI {
	var b []blocoAPI
	for _, r := range m.Resultados {
		b = append(b, blocoAPI{Type: "tool_result", ToolUseID: r.ChamadaID, Content: r.Conteudo, IsError: r.Erro})
	}
	for _, i := range m.Imagens {
		b = append(b, blocoImagem(i))
	}
	if m.Texto != "" {
		b = append(b, blocoAPI{Type: "text", Text: m.Texto})
	}
	return b
}

func conteudo(papel string, blocos []blocoAPI) (mensagemAPI, error) {
	if len(blocos) == 0 {
		return mensagemAPI{}, errMensagemVazia
	}
	bruto, err := json.Marshal(blocos)
	if err != nil {
		return mensagemAPI{}, fmt.Errorf("codificar conteúdo: %w", err)
	}
	return mensagemAPI{Role: papel, Content: bruto}, nil
}

// ler extrai texto, chamadas e citações; blocos de raciocínio e de busca ficam só no Bruto, que volta intacto.
func ler(modelo string, c corpoResposta) (Resposta, error) {
	var blocos []blocoLido
	if err := json.Unmarshal(c.Content, &blocos); err != nil {
		return Resposta{}, fmt.Errorf("ia: ler conteúdo: %w", err)
	}
	r := Resposta{Bruto: c.Content, Parada: c.StopReason, Uso: Uso{
		Modelo: modelo, Entrada: c.Usage.Input, Saida: c.Usage.Output,
		CacheLida: c.Usage.CacheRead, CacheEscrita: c.Usage.CacheCreate, BuscasWeb: c.Usage.Servidor.BuscasWeb,
	}}
	for _, b := range blocos {
		if b.Type == "tool_use" {
			r.Chamadas = append(r.Chamadas, Chamada{ID: b.ID, Nome: b.Name, Entrada: b.Input})
		}
	}
	r.Texto, r.Citacoes, r.BuscaFalhou = textoDaResposta(blocos)
	r.Uso.CustoCentavos, _ = custoCentavos(r.Uso)
	if c.StopReason == "refusal" {
		return r, ErrRecusado
	}
	return r, nil
}
