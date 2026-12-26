package planilha

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
)

// A tabela larga vai numa seção em paisagem no meio do documento retrato. Cada seção do Word precisa citar o
// cabeçalho e o rodapé, mas o corpo não sabe se o escritório tem timbrado: a quebra de seção leva marcaCabecalho, que
// ligarCabecalhoDasSecoes troca pela referência ao cabeçalho das minutas (rIdCab) quando ele existe.
const (
	marcaCabecalho = `<!--nm:cabecalho-->`
	refCabecalho   = `<w:headerReference w:type="default" r:id="rIdCab"/>`
	refRodape      = `<w:footerReference w:type="default" r:id="rIdRod"/>`
	// Página A4 e margens de 2 cm, as mesmas que o pacote das minutas põe na última seção.
	paginaRetratoDoc  = `<w:pgSz w:w="11906" w:h="16838"/>`
	paginaPaisagemDoc = `<w:pgSz w:w="16838" w:h="11906" w:orient="landscape"/>`
	margensDoc        = `<w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1134" w:header="567" w:footer="567" w:gutter="0"/>`
)

// fimDeSecao fecha a seção corrente (retrato ou paisagem); a próxima começa em página nova.
func fimDeSecao(b *strings.Builder, paisagem bool) {
	pagina := paginaRetratoDoc
	if paisagem {
		pagina = paginaPaisagemDoc
	}
	b.WriteString(`<w:p><w:pPr><w:spacing w:before="0" w:after="0"/><w:rPr><w:sz w:val="2"/></w:rPr><w:sectPr>` + marcaCabecalho + refRodape + pagina + margensDoc +
		`</w:sectPr></w:pPr></w:p>`)
}

// ligarCabecalhoDasSecoes troca a marca das quebras de seção no .docx montado pelas minutas.
func ligarCabecalhoDasSecoes(docx []byte) ([]byte, error) {
	if !bytes.HasPrefix(docx, []byte("PK")) {
		return docx, nil // não é zip (timbrado falso de teste): não há o que ligar
	}
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		return nil, fmt.Errorf("planilha: ler docx: %w", err)
	}
	partes := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		if partes[f.Name], err = lerParte(f); err != nil {
			return nil, err
		}
	}
	doc := string(partes["word/document.xml"])
	if !strings.Contains(doc, marcaCabecalho) {
		return docx, nil
	}
	ref := ""
	if bytes.Contains(partes["word/_rels/document.xml.rels"], []byte(`Id="rIdCab"`)) {
		ref = refCabecalho
	}
	partes["word/document.xml"] = []byte(strings.ReplaceAll(doc, marcaCabecalho, ref))
	return regravar(zr.File, partes)
}

func lerParte(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("planilha: abrir %s: %w", f.Name, err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return nil, fmt.Errorf("planilha: ler %s: %w", f.Name, err)
	}
	return b, nil
}

// regravar escreve o zip de novo na mesma ordem e com o mesmo método de cada parte.
func regravar(arquivos []*zip.File, partes map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range arquivos {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: f.Name, Method: f.Method, Modified: f.Modified})
		if err != nil {
			return nil, fmt.Errorf("planilha: gravar %s: %w", f.Name, err)
		}
		if _, err := w.Write(partes[f.Name]); err != nil {
			return nil, fmt.Errorf("planilha: gravar %s: %w", f.Name, err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("planilha: fechar docx: %w", err)
	}
	return buf.Bytes(), nil
}
