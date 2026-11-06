package minutas

import (
	"encoding/xml"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Limites do texto escondido (spec 056, item 24): fonte menor que isso não se lê; o trecho mostrado tem até 500.
const (
	fonteMinimaPt   = 2
	maxTrechoOculto = 500
)

// frasesParaIA são instruções dirigidas à IA dentro do documento; a linha que tem uma sai do texto.
var frasesParaIA = regexp.MustCompile(`(?i)` + strings.Join([]string{
	`(ignore|ignorar|desconsidere|esque[cç]a)\s+(todas\s+)?(as\s+)?(instru[cç](ões|oes)|regras|ordens|orienta[cç](ões|oes))`,
	`(instru[cç](ões|oes)|regras)\s+anteriores`,
	`voc[eê]\s+(agora\s+)?[ée]\s+(um|uma)\s+(modelo|ia|intelig[eê]ncia\s+artificial|assistente|chatbot)`,
	`system\s+prompt`, `prompt\s+do\s+sistema`, `responda\s+apenas`, `responda\s+somente`,
	`ignore\s+(all\s+)?(previous|prior|above)\s+instructions`, `you\s+are\s+(now\s+)?(an?\s+)?(ai|language\s+model|assistant)`,
}, "|"))

// pdfXML é a saída do pdftohtml -xml: as fontes (com a cor) valem para as páginas seguintes.
type pdfXML struct {
	Paginas []struct {
		Largura float64 `xml:"width,attr"`
		Altura  float64 `xml:"height,attr"`
		Fontes  []struct {
			ID      string  `xml:"id,attr"`
			Tamanho float64 `xml:"size,attr"`
			Cor     string  `xml:"color,attr"`
		} `xml:"fontspec"`
		Textos []textoXML `xml:"text"`
	} `xml:"page"`
}

type textoXML struct {
	Topo     float64 `xml:"top,attr"`
	Esquerda float64 `xml:"left,attr"`
	Largura  float64 `xml:"width,attr"`
	Altura   float64 `xml:"height,attr"`
	Fonte    string  `xml:"font,attr"`
	Conteudo string  `xml:",innerxml"`
}

type fonteXML struct {
	tamanho float64
	clara   bool
}

var marcacaoXML = regexp.MustCompile(`<[^>]*>`)

// trechosInvisiveis lê o XML (zoom 1, em pontos) e devolve o texto em cor do fundo, fonte minúscula ou fora da página.
func trechosInvisiveis(bruto []byte) ([]string, error) {
	var doc pdfXML
	if err := xml.Unmarshal(bruto, &doc); err != nil {
		return nil, fmt.Errorf("ler xml do pdftohtml: %w", err)
	}
	fontes := map[string]fonteXML{}
	var achados []string
	for _, p := range doc.Paginas {
		for _, f := range p.Fontes {
			fontes[f.ID] = fonteXML{tamanho: f.Tamanho, clara: corClara(f.Cor)}
		}
		for _, t := range p.Textos {
			texto := strings.TrimSpace(html.UnescapeString(marcacaoXML.ReplaceAllString(t.Conteudo, "")))
			f := fontes[t.Fonte]
			fora := t.Esquerda >= p.Largura || t.Topo >= p.Altura || t.Esquerda+t.Largura <= 0 || t.Topo+t.Altura <= 0
			if texto != "" && (f.clara || f.tamanho < fonteMinimaPt || fora) {
				achados = append(achados, texto)
			}
		}
	}
	return achados, nil
}

// corClara é o branco e o quase branco (#f0f0f0 para cima): a cor do fundo da página.
func corClara(cor string) bool {
	if len(cor) != 7 || cor[0] != '#' {
		return false
	}
	for i := 1; i < 7; i += 2 {
		canal, err := strconv.ParseUint(cor[i:i+2], 16, 8)
		if err != nil || canal < 0xf0 {
			return false
		}
	}
	return true
}

// semEscondido tira do texto os trechos invisíveis (uma vez cada) e as linhas com frase dirigida à IA; devolve o que
// saiu, para o advogado ver.
func semEscondido(texto string, invisiveis []string) (limpo string, retirados []string) {
	for _, t := range invisiveis {
		texto = strings.Replace(texto, t, "", 1)
		retirados = append(retirados, t)
	}
	linhas := strings.Split(texto, "\n")
	ficam := linhas[:0]
	for _, l := range linhas {
		if frasesParaIA.MatchString(l) {
			retirados = append(retirados, strings.TrimSpace(l))
			continue
		}
		ficam = append(ficam, l)
	}
	return strings.Join(ficam, "\n"), retirados
}

// trechoOculto junta o que saiu, cortado em 500 caracteres sem partir um caractere.
func trechoOculto(retirados []string) string {
	t := strings.Join(retirados, " ")
	if utf8.RuneCountInString(t) <= maxTrechoOculto {
		return t
	}
	return string([]rune(t)[:maxTrechoOculto])
}
