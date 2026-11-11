package minutas

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg" // registra o JPEG no image.DecodeConfig do timbrado
	_ "image/png"  // registra o PNG no image.DecodeConfig do timbrado
	"strconv"
	"strings"
)

// Timbrado é a imagem do cabeçalho do escritório.
type Timbrado struct {
	Bytes []byte
	Mime  string
}

// larguraUtil é a largura da página A4 menos as margens de 2 cm, em EMU (914400 por polegada).
const larguraUtil = 6120130

const (
	nsW   = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`
	nsR   = `xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	nsRel = `xmlns="http://schemas.openxmlformats.org/package/2006/relationships"`
	tipoR = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
)

// gerarDocx monta o .docx com o XML do Word escrito à mão (decisão 011); sem timbrado, sai sem cabeçalho.
// O rodapé "Página N de M" sai sempre.
func gerarDocx(doc No, t *Timbrado) ([]byte, error) {
	partes := map[string]string{"_rels/.rels": relacoes(`<Relationship Id="rId1" Type="` + tipoR + `officeDocument" Target="word/document.xml"/>`)}
	var corpo strings.Builder
	corpoWord(&corpo, doc)
	cabecalho := ""
	relDoc := `<Relationship Id="rIdRod" Type="` + tipoR + `footer" Target="footer1.xml"/>`
	partes["word/footer1.xml"] = rodapeXML()
	var imagem []byte
	ext := ""
	if t != nil {
		cfg, formato, err := image.DecodeConfig(bytes.NewReader(t.Bytes))
		if err != nil {
			return nil, fmt.Errorf("ler timbrado: %w", err)
		}
		ext, imagem = map[string]string{"jpeg": "jpeg"}[formato], t.Bytes
		if ext == "" {
			ext = "png"
		}
		altura := larguraUtil * cfg.Height / max(cfg.Width, 1)
		partes["word/header1.xml"] = cabecalhoXML(altura)
		partes["word/_rels/header1.xml.rels"] = relacoes(`<Relationship Id="rIdImg" Type="` + tipoR + `image" Target="media/timbrado.` + ext + `"/>`)
		relDoc += `<Relationship Id="rIdCab" Type="` + tipoR + `header" Target="header1.xml"/>`
		cabecalho = `<w:headerReference w:type="default" r:id="rIdCab"/>`
	}
	partes["word/_rels/document.xml.rels"] = relacoes(relDoc)
	partes["word/document.xml"] = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document ` + nsW + ` ` + nsR +
		`><w:body>` + corpo.String() + `<w:sectPr>` + cabecalho + `<w:footerReference w:type="default" r:id="rIdRod"/>` +
		`<w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1134" w:header="567" w:footer="567" w:gutter="0"/></w:sectPr></w:body></w:document>`
	partes["[Content_Types].xml"] = tiposConteudo(ext)
	return compactar(partes, ext, imagem)
}

func compactar(partes map[string]string, ext string, imagem []byte) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	// [Content_Types].xml primeiro: alguns leitores esperam encontrá-lo no começo do pacote.
	nomes := []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml", "word/_rels/document.xml.rels", "word/footer1.xml", "word/header1.xml", "word/_rels/header1.xml.rels"}
	for _, nome := range nomes {
		conteudo, ok := partes[nome]
		if !ok {
			continue
		}
		if err := escrever(z, nome, []byte(conteudo)); err != nil {
			return nil, err
		}
	}
	if imagem != nil {
		if err := escrever(z, "word/media/timbrado."+ext, imagem); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, fmt.Errorf("fechar docx: %w", err)
	}
	return buf.Bytes(), nil
}

func escrever(z *zip.Writer, nome string, conteudo []byte) error {
	w, err := z.Create(nome)
	if err != nil {
		return fmt.Errorf("criar %s no docx: %w", nome, err)
	}
	if _, err := w.Write(conteudo); err != nil {
		return fmt.Errorf("escrever %s no docx: %w", nome, err)
	}
	return nil
}

func relacoes(itens string) string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships ` + nsRel + `>` + itens + `</Relationships>`
}

func tiposConteudo(ext string) string {
	s := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
		`<Override PartName="/word/footer1.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml"/>`
	if ext != "" {
		s += `<Default Extension="` + ext + `" ContentType="image/` + ext + `"/>` +
			`<Override PartName="/word/header1.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.header+xml"/>`
	}
	return s + `</Types>`
}

// cabecalhoXML põe o timbrado como imagem em linha, na largura útil da página.
func cabecalhoXML(altura int) string {
	cx, cy := strconv.Itoa(larguraUtil), strconv.Itoa(altura)
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:hdr ` + nsW + ` ` + nsR +
		` xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"` +
		` xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"` +
		` xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture">` +
		`<w:p><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="` + cx + `" cy="` + cy + `"/>` +
		`<wp:docPr id="1" name="Timbrado"/><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">` +
		`<pic:pic><pic:nvPicPr><pic:cNvPr id="0" name="timbrado"/><pic:cNvPicPr/></pic:nvPicPr>` +
		`<pic:blipFill><a:blip r:embed="rIdImg"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>` +
		`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + cx + `" cy="` + cy + `"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>` +
		`</pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p></w:hdr>`
}

// rodapeXML numera as páginas com os campos PAGE e NUMPAGES, que o Word calcula ao abrir.
func rodapeXML() string {
	campo := func(instr string) string {
		return `<w:fldSimple w:instr="` + instr + `"><w:r><w:t>1</w:t></w:r></w:fldSimple>`
	}
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:ftr ` + nsW + `><w:p><w:pPr><w:jc w:val="center"/></w:pPr>` +
		`<w:r><w:t xml:space="preserve">Página </w:t></w:r>` + campo("PAGE") +
		`<w:r><w:t xml:space="preserve"> de </w:t></w:r>` + campo("NUMPAGES") + `</w:p></w:ftr>`
}
