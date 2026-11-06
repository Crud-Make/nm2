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

// textoDaResposta junta os textos. Com busca, o texto vem picado em blocos (cada um com as suas citações) que formam
// uma frase só, então eles se juntam sem separador, e o que vem antes da última busca é a fala da IA sobre buscar.
func textoDaResposta(blocos []blocoLido) (string, []Citacao, bool) {
	inicio, falhou := 0, false
	for i, b := range blocos {
		if b.Type == "web_search_tool_result" {
			inicio = i + 1
			falhou = falhou || buscaComErro(b.Content)
		}
	}
	separador := "\n"
	if inicio > 0 {
		separador = ""
	}
	var textos []string
	var citacoes []Citacao
	for _, b := range blocos[inicio:] {
		if b.Type != "text" {
			continue
		}
		textos = append(textos, b.Text)
		for _, c := range b.Citations {
			if c.Type == "web_search_result_location" {
				citacoes = append(citacoes, Citacao{URL: c.URL, Titulo: c.Title, Trecho: c.CitedText})
			}
		}
	}
	return strings.Join(textos, separador), citacoes, falhou
}

// buscaComErro: no erro, content é um objeto web_search_tool_result_error em vez da lista de resultados.
func buscaComErro(content json.RawMessage) bool {
	var e struct {
		Type string `json:"type"`
	}
	return json.Unmarshal(content, &e) == nil && e.Type == "web_search_tool_result_error"
}

// pesquisaWebDesligada reconhece o 400 invalid_request_error que diz que a pesquisa web não está habilitada.
func pesquisaWebDesligada(tipo, mensagem string) bool {
	m := strings.ToLower(mensagem)
	return tipo == "invalid_request_error" && strings.Contains(m, "web search") && strings.Contains(m, "not enabled")
}
