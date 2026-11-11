package financeiro

import (
	"bytes"
	"fmt"
	"strings"
)

// PDF mínimo (PDF 1.4, A4, Helvetica com WinAnsiEncoding) escrito com a biblioteca padrão: a tabela dos recebíveis
// não precisa de imagem, fonte embutida nem compressão, e assim não entra dependência nova.

const (
	larguraA4, alturaA4 = 595, 842
	margem              = 40
	alturaLinha         = 14
	corpoFonte          = 9
)

// linhaPDF é uma linha de texto em x, y com o tamanho da fonte; direita alinha o fim do texto em x.
type linhaPDF struct {
	x, y    float64
	tamanho int
	negrito bool
	direita bool
	texto   string
}

// montarPDF escreve as páginas (cada uma uma lista de linhas) num arquivo PDF.
func montarPDF(paginas [][]linhaPDF) []byte {
	var b bytes.Buffer
	var offsets []int
	obj := func(corpo string) {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offsets), corpo)
	}
	b.WriteString("%PDF-1.4\n")
	kids := make([]string, len(paginas))
	for i := range paginas {
		kids[i] = fmt.Sprintf("%d 0 R", 5+2*i)
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(paginas)))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	for i, linhas := range paginas {
		conteudo := conteudoDaPagina(linhas)
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>",
			larguraA4, alturaA4, 6+2*i))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(conteudo), conteudo))
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return b.Bytes()
}

func conteudoDaPagina(linhas []linhaPDF) string {
	var c strings.Builder
	for _, l := range linhas {
		fonte, x := "F1", l.x
		if l.negrito {
			fonte = "F2"
		}
		texto := textoPDF(l.texto)
		if l.direita {
			x -= larguraAproximada(texto, l.tamanho)
		}
		fmt.Fprintf(&c, "BT /%s %d Tf %.1f %.1f Td (%s) Tj ET\n", fonte, l.tamanho, x, l.y, texto)
	}
	return c.String()
}

// textoPDF passa para WinAnsi (Latin-1 cobre o português) e escapa os delimitadores da string do PDF.
func textoPDF(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r >= 0x20 && r < 0x7f:
			b.WriteRune(r)
		case r >= 0xa0 && r <= 0xff:
			b.WriteByte(byte(r))
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}

// larguraAproximada usa a largura dos dígitos da Helvetica (556/1000): basta para alinhar valores à direita.
func larguraAproximada(s string, tamanho int) float64 {
	return float64(len(s)) * 0.556 * float64(tamanho)
}

// cortar limita o texto a n letras, com reticências.
func cortar(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-3]) + "..."
}
