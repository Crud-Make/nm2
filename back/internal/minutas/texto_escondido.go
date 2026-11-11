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
	// motivoEscondidoInseparavel: o trecho escondido não foi achado no texto; na dúvida o documento todo fica fora da IA.
	motivoEscondidoInseparavel = "texto escondido que não deu para separar do visível; o documento não vai à IA"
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

// semEscondido tira do texto os trechos invisíveis e as linhas com frase dirigida à IA; devolve o que saiu, para o
// advogado ver. separou falso: um trecho está no texto mas partido entre linhas (hifenização); na dúvida, o documento
// não vai à IA.
func semEscondido(texto string, invisiveis []string) (limpo string, retirados []string, separou bool) {
	linhas := strings.Split(texto, "\n")
	for _, t := range invisiveis {
		var ok bool
		if linhas, ok = tirarTrecho(linhas, t); !ok {
			return "", append(retirados, t), false
		}
		retirados = append(retirados, t)
	}
	ficam := linhas[:0]
	for _, l := range linhas {
		if frasesParaIA.MatchString(l) {
			retirados = append(retirados, strings.TrimSpace(l))
			continue
		}
		ficam = append(ficam, l)
	}
	return strings.Join(ficam, "\n"), retirados, true
}

// tirarTrecho compara com os espaços colapsados, em três passos: o trecho entre palavras sai só ele; achado colado a
// outra letra, ou só sem espaço, hífen e ligadura (pdftohtml e pdftotext cortam diferente), a linha inteira sai.
// ok falso: achado só partido entre linhas.
func tirarTrecho(linhas []string, trecho string) ([]string, bool) {
	alvo := strings.Join(strings.Fields(trecho), " ")
	if alvo == "" {
		return linhas, true
	}
	for i, l := range linhas {
		if k, ok := entrePalavras(l, alvo); ok {
			norm := strings.Join(strings.Fields(l), " ")
			linhas[i] = strings.Join(strings.Fields(norm[:k]+" "+norm[k+len(alvo):]), " ")
			return linhas, true
		}
	}
	junto := compacto(alvo)
	for i, l := range linhas {
		if strings.Contains(strings.Join(strings.Fields(l), " "), alvo) || strings.Contains(compacto(l), junto) {
			linhas[i] = ""
			return linhas, true
		}
	}
	// Nem no texto todo (sem espaço, hífen e ligadura): o pdftotext não o tirou (fora da folha), nada a fazer. Achado
	// partido entre linhas: não dá para separar.
	return linhas, !strings.Contains(compacto(strings.Join(linhas, "")), junto)
}

// ligaduras abre as ligaduras que um extrator dá e o outro não.
var ligaduras = strings.NewReplacer("ﬀ", "ff", "ﬁ", "fi", "ﬂ", "fl", "ﬃ", "ffi", "ﬄ", "ffl", "-", "", "\u00ad", "")

// compacto é o texto sem espaço, hífen e ligadura, para achar o trecho cortado de outro jeito.
func compacto(s string) string { return ligaduras.Replace(strings.Join(strings.Fields(s), "")) }

// entrePalavras acha o alvo na linha colapsada com espaço (ou a ponta da linha) dos dois lados.
func entrePalavras(linha, alvo string) (int, bool) {
	norm := strings.Join(strings.Fields(linha), " ")
	for de := 0; de <= len(norm)-len(alvo); {
		k := strings.Index(norm[de:], alvo)
		if k < 0 {
			return 0, false
		}
		k += de
		fim := k + len(alvo)
		if (k == 0 || norm[k-1] == ' ') && (fim == len(norm) || norm[fim] == ' ') {
			return k, true
		}
		de = k + 1
	}
	return 0, false
}

// trechoOculto junta o que saiu, cortado em 500 caracteres sem partir um caractere.
func trechoOculto(retirados []string) string {
	t := strings.Join(retirados, " ")
	if utf8.RuneCountInString(t) <= maxTrechoOculto {
		return t
	}
	return string([]rune(t)[:maxTrechoOculto])
}
