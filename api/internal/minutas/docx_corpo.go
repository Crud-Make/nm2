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
		paragrafoWord(b, "", n.Content, true, tamanhoTitulo[inteiro(n.Attrs["level"], 1)])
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
	case "table":
		tabela(b, n)
	case "quadroResumo":
		quadroResumo(b, n)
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
		run(b, prefixo, negrito, false, false, tamanho)
	}
	for _, t := range trechos {
		if t.Type == "hardBreak" {
			b.WriteString("<w:r><w:br/></w:r>")
			continue
		}
		run(b, t.Text, negrito || temMarca(t, "bold"), temMarca(t, "italic"), temMarca(t, "destaque"), tamanho)
	}
	b.WriteString("</w:p>")
}

func run(b *strings.Builder, texto string, negrito, italico, destaque bool, tamanho int) {
	b.WriteString("<w:r>")
	if negrito || italico || destaque || tamanho > 0 {
		b.WriteString("<w:rPr>")
		if negrito {
			b.WriteString("<w:b/>")
		}
		if italico {
			b.WriteString("<w:i/>")
		}
		if destaque {
			b.WriteString(`<w:highlight w:val="yellow"/>`)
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

// tabela escreve a tabela do TipTap (table > tableRow > tableHeader|tableCell) com bordas simples e
// o cabeçalho sombreado; a célula do Word exige ao menos um parágrafo.
func tabela(b *strings.Builder, n No) {
	colunas := 0
	for _, linha := range n.Content {
		total := 0
		for _, c := range linha.Content {
			total += inteiro(c.Attrs["colspan"], 1)
		}
		colunas = max(colunas, total)
	}
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="5000" w:type="pct"/><w:tblBorders>`)
	for _, lado := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		b.WriteString(`<w:` + lado + ` w:val="single" w:sz="4" w:space="0" w:color="000000"/>`)
	}
	b.WriteString(`</w:tblBorders></w:tblPr><w:tblGrid>`)
	for range colunas {
		b.WriteString(`<w:gridCol w:w="` + strconv.Itoa(9638/max(colunas, 1)) + `"/>`)
	}
	b.WriteString(`</w:tblGrid>`)
	for _, linha := range n.Content {
		b.WriteString("<w:tr>")
		for _, c := range linha.Content {
			celula(b, c)
		}
		b.WriteString("</w:tr>")
	}
	b.WriteString("</w:tbl>")
}

func celula(b *strings.Builder, c No) {
	b.WriteString(`<w:tc><w:tcPr>`)
	if span := inteiro(c.Attrs["colspan"], 1); span > 1 {
		b.WriteString(`<w:gridSpan w:val="` + strconv.Itoa(span) + `"/>`)
	}
	if c.Type == "tableHeader" {
		b.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="D9D9D9"/>`)
	}
	b.WriteString(`</w:tcPr>`)
	for _, filho := range c.Content {
		bloco(b, filho)
	}
	if len(c.Content) == 0 {
		b.WriteString("<w:p/>")
	}
	b.WriteString("</w:tc>")
}

// quadroResumo (Visual Law, spec 066-G) vira uma tabela de uma célula com borda grossa e fundo cinza claro.
func quadroResumo(b *strings.Builder, n No) {
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="5000" w:type="pct"/><w:tblBorders>`)
	for _, lado := range []string{"top", "left", "bottom", "right"} {
		b.WriteString(`<w:` + lado + ` w:val="single" w:sz="12" w:space="0" w:color="1F3864"/>`)
	}
	b.WriteString(`</w:tblBorders></w:tblPr><w:tblGrid><w:gridCol w:w="9638"/></w:tblGrid><w:tr><w:tc><w:tcPr>`)
	b.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="EAF1FB"/></w:tcPr>`)
	for _, filho := range n.Content {
		bloco(b, filho)
	}
	if len(n.Content) == 0 {
		b.WriteString("<w:p/>")
	}
	b.WriteString("</w:tc></w:tr></w:tbl><w:p/>")
}

// inteiro lê um número do attrs: float64 quando vem do JSON, int quando o documento nasce no servidor.
func inteiro(v any, padrao int) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	}
	return padrao
}
