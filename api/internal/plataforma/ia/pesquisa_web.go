package ia

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
)

// MaxBuscasWeb é o max_tool_calls do pedido com pesquisa na web (decisão 022).
const MaxBuscasWeb = 5

// filtrosWeb restringe a web_search aos sites permitidos (até 100; subdomínios entram).
type filtrosWeb struct {
	AllowedDomains []string `json:"allowed_domains"`
}

// localWeb diz de onde é a busca: sem ele, a OpenAI pesquisa como se estivesse nos Estados Unidos.
type localWeb struct {
	Type    string `json:"type"`
	Country string `json:"country"`
}

func pesquisaWeb(dominios []string) ferramentaAPI {
	f := ferramentaAPI{Type: "web_search", Location: &localWeb{Type: "approximate", Country: "BR"}}
	if len(dominios) > 0 {
		f.Filters = &filtrosWeb{AllowedDomains: dominios}
	}
	return f
}

// Citacao é uma url_citation: a página citada. Trecho fica vazio, porque a OpenAI não devolve o texto da página.
type Citacao struct {
	URL    string
	Titulo string
	Trecho string
}

// Limites da fonte mostrada, os do schema FonteWeb do contrato.
const (
	maxURLFonte    = 2048
	maxTituloFonte = 500
)

// Fontes são as citações que podem virar link: sem repetir endereço, na ordem do texto, até o máximo, com título (o
// endereço, na falta dele ou se vier marcação HTML). Só http e https com site e sem credencial.
func Fontes(cs []Citacao, maximo int) []Citacao {
	fontes := make([]Citacao, 0, min(len(cs), maximo))
	for _, c := range cs {
		c.URL = strings.TrimSpace(c.URL)
		u, err := url.Parse(c.URL)
		if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || u.User != nil || len(c.URL) > maxURLFonte ||
			slices.ContainsFunc(fontes, func(f Citacao) bool { return f.URL == c.URL }) {
			continue
		}
		if len(fontes) == maximo {
			break
		}
		if r := []rune(c.Titulo); len(r) > maxTituloFonte {
			c.Titulo = string(r[:maxTituloFonte])
		}
		if c.Titulo = strings.TrimSpace(c.Titulo); c.Titulo == "" || strings.HasPrefix(c.Titulo, "<") {
			c.Titulo = c.URL
		}
		fontes = append(fontes, c)
	}
	return fontes
}

// anotacao é a url_citation: start_index e end_index contam code points do texto da parte, com o fim exclusivo.
type anotacao struct {
	Type  string `json:"type"`
	Start int    `json:"start_index"`
	End   int    `json:"end_index"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

// textoDaResposta junta as mensagens em parágrafos, sem as marcas de link, com as fontes na ordem do texto. Havendo
// resposta final (phase), os comentários do meio do caminho ficam de fora.
func textoDaResposta(itens []itemLido) (string, []Citacao) {
	soFinal := slices.ContainsFunc(itens, func(i itemLido) bool { return i.Phase == "final_answer" })
	var textos []string
	var citacoes []Citacao
	for _, i := range itens {
		if i.Type != "message" || soFinal && i.Phase != "final_answer" {
			continue
		}
		var texto strings.Builder
		for _, p := range i.Content {
			limpo, fontes := semMarcas(p.Text, p.Annotations)
			texto.WriteString(limpo)
			citacoes = append(citacoes, fontes...)
		}
		if texto.Len() > 0 {
			textos = append(textos, texto.String())
		}
	}
	return strings.Join(textos, "\n\n"), citacoes
}

// semMarcas tira do texto a marca de cada citação e o espaço antes dela; índice fora do texto não tira nada.
func semMarcas(texto string, marcas []anotacao) (string, []Citacao) {
	var limpo strings.Builder
	var fontes []Citacao
	runas, pos := []rune(texto), 0
	slices.SortStableFunc(marcas, func(a, b anotacao) int { return cmp.Compare(a.Start, b.Start) })
	for _, m := range marcas {
		if m.Type != "url_citation" {
			continue
		}
		fontes = append(fontes, Citacao{URL: semUTM(m.URL), Titulo: m.Title})
		if m.Start < pos || m.End < m.Start || m.End > len(runas) {
			continue
		}
		limpo.WriteString(strings.TrimRight(string(runas[pos:m.Start]), " "))
		pos = m.End
	}
	limpo.WriteString(string(runas[pos:]))
	return limpo.String(), fontes
}

// semUTM tira o utm_source que a OpenAI acrescenta ao endereço citado; o resto do endereço fica como veio.
func semUTM(endereco string) string {
	u, err := url.Parse(endereco)
	if err != nil || !strings.Contains(u.RawQuery, "utm_source=") {
		return endereco
	}
	partes := slices.DeleteFunc(strings.Split(u.RawQuery, "&"), func(p string) bool { return strings.HasPrefix(p, "utm_source=") })
	u.RawQuery = strings.Join(partes, "&")
	return u.String()
}

// pesquisaWebDesligada reconhece o 400 invalid_request_error que fala da pesquisa web (desligada na conta, ferramenta
// recusada): quem pediu refaz sem ela.
func pesquisaWebDesligada(tipo, mensagem string) bool {
	m := strings.ToLower(mensagem)
	return tipo == "invalid_request_error" && (strings.Contains(m, "web search") || strings.Contains(m, "web_search"))
}
