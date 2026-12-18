package minutas

import (
	"context"
	"html"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// Exportação de texto avulso (spec 090, item 5): a Produção Jurídica guarda texto puro ou HTML e reaproveita aqui o
// mesmo .docx com timbrado e a mesma conversão para PDF das minutas.

var (
	reQuebraHTML  = regexp.MustCompile(`(?i)<br\s*/?>|</(p|div|li|h[1-6]|tr|blockquote)>`)
	reTituloHTML  = regexp.MustCompile(`(?i)<h([1-3])[^>]*>`)
	reItemHTML    = regexp.MustCompile(`(?i)<li[^>]*>`)
	reNegritoHTML = regexp.MustCompile(`(?i)</?(b|strong)(\s[^>]*)?>`)
	reTagHTML     = regexp.MustCompile(`<[^>]*>`)
	reEhHTML      = regexp.MustCompile(`(?i)<(p|br|div|h[1-6]|ul|ol|li|strong|b|em|i|span|table)[\s/>]`)
)

// textoDeHTML converte o HTML do editor no Markdown simples que o documento entende; texto puro passa igual.
func textoDeHTML(s string) string {
	if !reEhHTML.MatchString(s) {
		return s
	}
	s = reQuebraHTML.ReplaceAllString(s, "\n")
	s = reTituloHTML.ReplaceAllStringFunc(s, func(t string) string { return "\n" + strings.Repeat("#", int(t[2]-'0')) + " " })
	s = reItemHTML.ReplaceAllString(s, "\n- ")
	s = reNegritoHTML.ReplaceAllString(s, "**")
	return html.UnescapeString(reTagHTML.ReplaceAllString(s, ""))
}

// DocxDeTexto monta o .docx de um texto (puro ou HTML) com o timbrado do escritório, quando houver.
func (m *Modulo) DocxDeTexto(ctx context.Context, tenant pgtype.UUID, texto string) ([]byte, error) {
	t, err := m.timbrado(ctx, tenant)
	if err != nil {
		return nil, err
	}
	return gerarDocx(documento(textoDeHTML(texto)), t)
}

// PDFDeDocx converte o .docx no soffice, um por vez por escritório (a mesma vez das minutas); ErrPDFOcupado ou
// ErrPDFIndisponivel quando não dá.
func (m *Modulo) PDFDeDocx(ctx context.Context, tenant pgtype.UUID, docx []byte) ([]byte, error) {
	if _, ocupado := m.pdfEmCurso.LoadOrStore(tenant, struct{}{}); ocupado {
		return nil, ErrPDFOcupado
	}
	defer m.pdfEmCurso.Delete(tenant)
	return paraPDF(ctx, docx)
}
