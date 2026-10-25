package minutas

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// Tamanho da fonte em meios-pontos por nível de título; o corpo fica em 12 pt.
var tamanhoTitulo = map[int]int{1: 32, 2: 28, 3: 26}

// corpoWord escreve os parágrafos do documento.xml a partir do documento do TipTap.
func corpoWord(b *strings.Builder, doc No) {
	for _, n := range doc.Content {
		bloco(b, n)
	}
}

func bloco(b *strings.Builder, n No) {
	switch n.Type {
	case "heading":
		nivel := 1
		if v, ok := n.Attrs["level"].(float64); ok {
			nivel = int(v)
		} else if v, ok := n.Attrs["level"].(int); ok {
			nivel = v
		}
		paragrafoWord(b, "", n.Content, true, tamanhoTitulo[nivel])
	case "bulletList", "orderedList":
		for i, item := range n.Content {
			prefixo := "• "
			if n.Type == "orderedList" {
				prefixo = strconv.Itoa(i+1) + ". "
			}
			for j, filho := range item.Content {
				if j > 0 {
					prefixo = ""
				}
				if filho.Type == "paragraph" {
					paragrafoWord(b, prefixo, filho.Content, false, 0)
				} else {
					bloco(b, filho)
				}
			}
		}
	case "blockquote":
		for _, filho := range n.Content {
			bloco(b, filho)
		}
	default:
		paragrafoWord(b, "", n.Content, false, 0)
	}
}

func paragrafoWord(b *strings.Builder, prefixo string, trechos []No, negrito bool, tamanho int) {
	b.WriteString("<w:p>")
	if prefixo != "" {
		run(b, prefixo, negrito, false, tamanho)
	}
	for _, t := range trechos {
		if t.Type == "hardBreak" {
			b.WriteString("<w:r><w:br/></w:r>")
			continue
		}
		run(b, t.Text, negrito || temMarca(t, "bold"), temMarca(t, "italic"), tamanho)
	}
	b.WriteString("</w:p>")
}

func run(b *strings.Builder, texto string, negrito, italico bool, tamanho int) {
	b.WriteString("<w:r>")
	if negrito || italico || tamanho > 0 {
		b.WriteString("<w:rPr>")
		if negrito {
			b.WriteString("<w:b/>")
		}
		if italico {
			b.WriteString("<w:i/>")
		}
		if tamanho > 0 {
			b.WriteString(`<w:sz w:val="` + strconv.Itoa(tamanho) + `"/>`)
		}
		b.WriteString("</w:rPr>")
	}
	b.WriteString(`<w:t xml:space="preserve">`)
	_ = xml.EscapeText(escritor{b}, []byte(texto)) // strings.Builder nunca falha ao escrever
	b.WriteString("</w:t></w:r>")
}

// escritor adapta o strings.Builder ao io.Writer do xml.EscapeText.
type escritor struct{ b *strings.Builder }

func (e escritor) Write(p []byte) (int, error) { return e.b.Write(p) }

func temMarca(n No, tipo string) bool {
	for _, m := range n.Marks {
		if m.Type == tipo {
			return true
		}
	}
	return false
}
