package ia

import (
	"encoding/json"
	"strings"
)

// MaxBuscasWeb é o max_uses da ferramenta web_search por pedido (decisão 022).
const MaxBuscasWeb = 5

// ferramentaPesquisaWeb é a busca direta, sem filtragem por código (decisão 022: elegível a retenção zero).
var ferramentaPesquisaWeb = ferramentaAPI{Type: "web_search_20250305", Name: "web_search", MaxUses: MaxBuscasWeb}

// Citacao é uma web_search_result_location: a página citada e o trecho (até 150 caracteres).
type Citacao struct {
	URL    string
	Titulo string
	Trecho string
}

// blocoLido é um bloco de content da resposta; Content é lista ou objeto conforme o tipo, por isso cru.
type blocoLido struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	Content   json.RawMessage `json:"content"`
	Citations []struct {
		Type      string `json:"type"`
		URL       string `json:"url"`
		Title     string `json:"title"`
		CitedText string `json:"cited_text"`
	} `json:"citations"`
}

// textoDaResposta junta os textos. Com busca, o texto vem picado em blocos seguidos (cada um com as suas citações) que
// formam uma frase só e se juntam sem separador; blocos separados por uma busca viram parágrafos.
func textoDaResposta(blocos []blocoLido) (string, []Citacao, bool) {
	busca, falhou := false, false
	for _, b := range blocos {
		if b.Type == "web_search_tool_result" {
			busca = true
			falhou = falhou || buscaComErro(b.Content)
		}
	}
	var texto strings.Builder
	var citacoes []Citacao
	anteriorTexto := false
	for _, b := range blocos {
		if b.Type != "text" {
			anteriorTexto = anteriorTexto && !busca
			continue
		}
		if texto.Len() > 0 {
			texto.WriteString(separador(busca, anteriorTexto))
		}
		texto.WriteString(b.Text)
		anteriorTexto = true
		for _, c := range b.Citations {
			if c.Type == "web_search_result_location" {
				citacoes = append(citacoes, Citacao{URL: c.URL, Titulo: c.Title, Trecho: c.CitedText})
			}
		}
	}
	return texto.String(), citacoes, falhou
}

// separador: sem busca, "\n" como sempre; com busca, nada na continuação e parágrafo depois de uma busca.
func separador(busca, continuacao bool) string {
	switch {
	case !busca:
		return "\n"
	case continuacao:
		return ""
	default:
		return "\n\n"
	}
}

// buscaComErro: no erro, content é um objeto web_search_tool_result_error em vez da lista de resultados.
func buscaComErro(content json.RawMessage) bool {
	var e struct {
		Type string `json:"type"`
	}
	return json.Unmarshal(content, &e) == nil && e.Type == "web_search_tool_result_error"
}

// pesquisaWebDesligada reconhece o 400 invalid_request_error que fala da pesquisa web (desligada na conta, ferramenta
// recusada): quem pediu refaz sem ela.
func pesquisaWebDesligada(tipo, mensagem string) bool {
	m := strings.ToLower(mensagem)
	return tipo == "invalid_request_error" && (strings.Contains(m, "web search") || strings.Contains(m, "web_search"))
}
