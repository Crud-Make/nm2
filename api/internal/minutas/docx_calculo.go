package minutas

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// Exportação dos cálculos (spec 094, cenário 36): o pacote calculo/planilha escreve o corpo (parágrafos e tabelas do
// Word) e aqui ele ganha o mesmo timbrado e o mesmo rodapé das minutas. gerarDocx fica como está porque a página dele
// é sempre retrato e o corpo nasce do TipTap; este caminho recebe o XML pronto e aceita paisagem.

// Página A4 em twips: retrato e paisagem, com as margens de 2 cm das minutas.
const (
	paginaRetrato  = `<w:pgSz w:w="11906" w:h="16838"/>`
	paginaPaisagem = `<w:pgSz w:w="16838" w:h="11906" w:orient="landscape"/>`
	margensPagina  = `<w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1134" w:header="567" w:footer="567" w:gutter="0"/>`
)

// DocxComTimbrado monta o .docx de um corpo já em XML do Word (w:p, w:tbl) com o timbrado do escritório, quando houver.
func (m *Modulo) DocxComTimbrado(ctx context.Context, tenant pgtype.UUID, corpo string, paisagem bool) ([]byte, error) {
	t, err := m.timbrado(ctx, tenant)
	if err != nil {
		return nil, err
	}
	return MontarDocx(corpo, t, paisagem)
}

// MontarDocx embrulha o corpo XML no pacote do Word das minutas: timbrado no cabeçalho (se t não for nil) e
// "Página N de M" no rodapé; paisagem gira a página.
func MontarDocx(corpo string, t *Timbrado, paisagem bool) ([]byte, error) {
	partes := map[string]string{
		"_rels/.rels":      relacoes(`<Relationship Id="rId1" Type="` + tipoR + `officeDocument" Target="word/document.xml"/>`),
		"word/footer1.xml": rodapeXML(),
	}
	relDoc := `<Relationship Id="rIdRod" Type="` + tipoR + `footer" Target="footer1.xml"/>`
	cabecalho, ext, imagem := "", "", []byte(nil)
	if t != nil {
		cfg, formato, err := image.DecodeConfig(bytes.NewReader(t.Bytes))
		if err != nil {
			return nil, fmt.Errorf("ler timbrado: %w", err)
		}
		ext, imagem = "png", t.Bytes
		if formato == "jpeg" {
			ext = "jpeg"
		}
		partes["word/header1.xml"] = cabecalhoXML(larguraUtil * cfg.Height / max(cfg.Width, 1))
		partes["word/_rels/header1.xml.rels"] = relacoes(`<Relationship Id="rIdImg" Type="` + tipoR + `image" Target="media/timbrado.` + ext + `"/>`)
		relDoc += `<Relationship Id="rIdCab" Type="` + tipoR + `header" Target="header1.xml"/>`
		cabecalho = `<w:headerReference w:type="default" r:id="rIdCab"/>`
	}
	pagina := paginaRetrato
	if paisagem {
		pagina = paginaPaisagem
	}
	partes["word/_rels/document.xml.rels"] = relacoes(relDoc)
	partes["word/document.xml"] = documentoDeCorpo(corpo, cabecalho, pagina)
	partes["[Content_Types].xml"] = tiposConteudo(ext)
	return compactar(partes, ext, imagem)
}

func documentoDeCorpo(corpo, cabecalho, pagina string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document ` + nsW + ` ` + nsR + `><w:body>`)
	b.WriteString(corpo)
	b.WriteString(`<w:sectPr>` + cabecalho + `<w:footerReference w:type="default" r:id="rIdRod"/>` + pagina + margensPagina)
	b.WriteString(`</w:sectPr></w:body></w:document>`)
	return b.String()
}
