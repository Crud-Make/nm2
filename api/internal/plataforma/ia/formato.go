package ia

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// folgaRaciocinio soma ao teto de quem chama: o raciocínio conta no max_output_tokens (guides/reasoning, "Allocating
// space for reasoning"), e sem ela uma resposta curta voltaria vazia.
const folgaRaciocinio = 25_000

// corpoPedido é o pedido da Responses API (https://developers.openai.com/api/reference/resources/responses/methods/create).
type corpoPedido struct {
	Model           string          `json:"model"`
	Input           []any           `json:"input"` // itemAPI, ou o item cru de uma resposta anterior
	Tools           []ferramentaAPI `json:"tools,omitempty"`
	Reasoning       raciocinioAPI   `json:"reasoning"`
	MaxOutputTokens int             `json:"max_output_tokens"`
	MaxToolCalls    int             `json:"max_tool_calls,omitempty"`
	Store           bool            `json:"store"` // sempre false e sempre escrito: omitido, a OpenAI guarda a resposta
	Stream          bool            `json:"stream,omitempty"`
}

type raciocinioAPI struct {
	Effort string `json:"effort"`
}

// itemAPI é uma mensagem (message), uma chamada (function_call) ou o resultado dela (function_call_output).
type itemAPI struct {
	Type      string  `json:"type"`
	Role      string  `json:"role,omitempty"`
	Content   any     `json:"content,omitempty"` // []parteAPI, ou o texto puro do assistente
	CallID    string  `json:"call_id,omitempty"`
	Name      string  `json:"name,omitempty"`
	Arguments string  `json:"arguments,omitempty"`
	Output    *string `json:"output,omitempty"` // ponteiro: a API exige o campo mesmo com o resultado vazio
}

// parteAPI é um input_text, input_image ou input_file.
type parteAPI struct {
	Type       string      `json:"type"`
	Text       string      `json:"text,omitempty"`
	Breakpoint *pontoCache `json:"prompt_cache_breakpoint,omitempty"`
	ImageURL   string      `json:"image_url,omitempty"`
	Filename   string      `json:"filename,omitempty"`
	FileData   string      `json:"file_data,omitempty"`
}

type pontoCache struct {
	Mode string `json:"mode"`
}

// ferramentaAPI é a função do cliente (function) ou a pesquisa da OpenAI (web_search).
type ferramentaAPI struct {
	Type        string          `json:"type"`
	Name        string          `json:"name,omitempty"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
	Strict      *bool           `json:"strict,omitempty"` // só na function: omitido, a API tenta o modo estrito
	Filters     *filtrosWeb     `json:"filters,omitempty"`
	Location    *localWeb       `json:"user_location,omitempty"`
}

var errMensagemVazia = errors.New("ia: mensagem sem conteúdo")

// montar traduz o Pedido; o ponto de cache fica no fim do Estavel, então ferramentas e instruções entram no cache.
func montar(p Pedido) (corpoPedido, error) {
	c := corpoPedido{
		Model: p.Modelo, MaxOutputTokens: p.MaxTokens + folgaRaciocinio,
		Reasoning: raciocinioAPI{Effort: cmp.Or(p.Esforco, EsforcoBaixo)},
	}
	var sistema []parteAPI
	if p.Estavel != "" {
		sistema = append(sistema, parteAPI{Type: "input_text", Text: p.Estavel, Breakpoint: &pontoCache{Mode: "explicit"}})
	}
	if p.Volatil != "" {
		sistema = append(sistema, parteAPI{Type: "input_text", Text: p.Volatil})
	}
	if len(sistema) > 0 {
		c.Input = append(c.Input, itemAPI{Type: "message", Role: "developer", Content: sistema})
	}
	for _, f := range p.Ferramentas {
		c.Tools = append(c.Tools, ferramentaAPI{
			Type: "function", Name: f.Nome, Description: f.Descricao, Parameters: f.Esquema, Strict: new(bool),
		})
	}
	if p.PesquisaWeb {
		c.Tools, c.MaxToolCalls = append(c.Tools, pesquisaWeb(p.DominiosWeb)), MaxBuscasWeb
	}
	for i, m := range p.Mensagens {
		itens, err := m.itens()
		if err != nil {
			return corpoPedido{}, fmt.Errorf("mensagem %d: %w", i, err)
		}
		c.Input = append(c.Input, itens...)
	}
	return c, nil
}

func (m Mensagem) itens() ([]any, error) {
	var itens []any
	switch {
	case m.Papel == PapelUsuario:
		itens = m.itensUsuario()
	case m.Papel != PapelAssistente:
		return nil, fmt.Errorf("ia: papel desconhecido %q", m.Papel)
	case len(m.Bruto) > 0:
		return itensCrus(m.Bruto)
	default:
		itens = m.itensAssistente()
	}
	if len(itens) == 0 {
		return nil, errMensagemVazia
	}
	return itens, nil
}

// itensCrus devolve o output de uma resposta item por item: o raciocínio cifrado só vale intacto e na ordem.
func itensCrus(bruto json.RawMessage) ([]any, error) {
	var crus []json.RawMessage
	if err := json.Unmarshal(bruto, &crus); err != nil {
		return nil, fmt.Errorf("ia: ler resposta anterior: %w", err)
	}
	itens := make([]any, len(crus))
	for i, c := range crus {
		itens[i] = c
	}
	return itens, nil
}

func (m Mensagem) itensAssistente() []any {
	var itens []any
	if m.Texto != "" {
		itens = append(itens, itemAPI{Type: "message", Role: "assistant", Content: m.Texto})
	}
	for _, c := range m.Chamadas {
		argumentos := cmp.Or(string(c.Entrada), "{}") // a API exige JSON mesmo sem argumento
		itens = append(itens, itemAPI{Type: "function_call", CallID: c.ID, Name: c.Nome, Arguments: argumentos})
	}
	return itens
}

// itensUsuario põe os resultados logo depois das chamadas, e na mensagem os anexos antes do texto.
func (m Mensagem) itensUsuario() []any {
	var itens []any
	for _, r := range m.Resultados {
		saida := r.Conteudo
		if r.Erro {
			saida = "ERRO: " + saida // a OpenAI não tem marca de erro no resultado
		}
		itens = append(itens, itemAPI{Type: "function_call_output", CallID: r.ChamadaID, Output: &saida})
	}
	var partes []parteAPI
	for _, i := range m.Imagens {
		partes = append(partes, parteAnexo(i))
	}
	if m.Texto != "" {
		partes = append(partes, parteAPI{Type: "input_text", Text: m.Texto})
	}
	if len(partes) > 0 {
		itens = append(itens, itemAPI{Type: "message", Role: "user", Content: partes})
	}
	return itens
}

type corpoResposta struct {
	Status     string          `json:"status"`
	Output     json.RawMessage `json:"output"`
	Error      erroAPI         `json:"error"`
	Incomplete struct {
		Reason string `json:"reason"`
	} `json:"incomplete_details"`
	Usage struct {
		Input   int `json:"input_tokens"`
		Output  int `json:"output_tokens"`
		Details struct {
			Cached     int `json:"cached_tokens"`
			CacheWrite int `json:"cache_write_tokens"`
		} `json:"input_tokens_details"`
	} `json:"usage"`
}

// itemLido é um item do output: message, function_call, web_search_call ou reasoning.
type itemLido struct {
	Type      string      `json:"type"`
	Status    string      `json:"status"`
	Phase     string      `json:"phase"`
	CallID    string      `json:"call_id"`
	Name      string      `json:"name"`
	Arguments string      `json:"arguments"`
	Action    acaoWeb     `json:"action"`
	Content   []parteLida `json:"content"`
}

// parteLida é um output_text ou refusal.
type parteLida struct {
	Type        string     `json:"type"`
	Text        string     `json:"text"`
	Annotations []anotacao `json:"annotations"`
}

// ler traduz o objeto response; raciocínio e buscas ficam só no Bruto, que volta intacto.
func ler(modelo string, lido []byte) (Resposta, error) {
	var c corpoResposta
	if err := json.Unmarshal(lido, &c); err != nil {
		return Resposta{}, fmt.Errorf("ia: ler resposta: %w", err)
	}
	if c.Status == "failed" {
		return Resposta{}, erroDaFalha(c.Error)
	}
	var itens []itemLido
	if err := json.Unmarshal(c.Output, &itens); err != nil {
		return Resposta{}, fmt.Errorf("ia: ler conteúdo: %w", err)
	}
	cache := c.Usage.Details
	r := Resposta{Bruto: c.Output, Parada: "end_turn", Uso: Uso{
		Modelo: modelo, Entrada: c.Usage.Input - cache.Cached - cache.CacheWrite, // input_tokens já inclui o cache
		Saida: c.Usage.Output, CacheLida: cache.Cached, CacheEscrita: cache.CacheWrite,
	}}
	recusou := c.Incomplete.Reason == "content_filter"
	for _, i := range itens {
		recusou = recusou || slices.ContainsFunc(i.Content, func(p parteLida) bool { return p.Type == "refusal" })
		r.somar(i)
	}
	if c.Status == "incomplete" {
		r.Parada = "max_tokens"
	}
	r.Texto, r.Citacoes = textoDaResposta(itens)
	r.Uso.CustoCentavos, _ = custoCentavos(r.Uso)
	if recusou {
		return r, ErrRecusado
	}
	return r, nil
}

// somar anota a chamada de ferramenta ou a busca do item; só a ação search é cobrada, abrir página não.
func (r *Resposta) somar(i itemLido) {
	switch i.Type {
	case "function_call":
		r.Chamadas = append(r.Chamadas, Chamada{ID: i.CallID, Nome: i.Name, Entrada: json.RawMessage(i.Arguments)})
		r.Parada = "tool_use"
	case "web_search_call":
		if i.Action.Type == "search" {
			r.Uso.BuscasWeb++
			r.TermosWeb = append(r.TermosWeb, i.Action.termos()...)
		}
		r.BuscaFalhou = r.BuscaFalhou || i.Status == "failed"
	}
}
