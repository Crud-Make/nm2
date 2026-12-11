package minutas

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

const docComTabela = `{"type":"doc","content":[
{"type":"paragraph","content":[{"type":"text","text":"trecho","marks":[{"type":"bold"},{"type":"comentario","attrs":{"id":"c1","texto":"conferir valor","autor":"Dra. Ana"}}]}]},
{"type":"table","content":[{"type":"tableRow","content":[
 {"type":"tableHeader","attrs":{"colspan":1,"rowspan":1,"colwidth":null},"content":[{"type":"paragraph","content":[{"type":"text","text":"Pedido"}]}]},
 {"type":"tableCell","attrs":{"colspan":1,"rowspan":1,"colwidth":null},"content":[{"type":"paragraph"}]}]}]}]}`

func partesDocx(t *testing.T, raw string) map[string]string {
	t.Helper()
	var doc No
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatal(err)
	}
	b, err := gerarDocx(doc, nil)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("docx não abre: %v", err)
	}
	partes := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		c, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		partes[f.Name] = string(c)
	}
	return partes
}

func TestDocxTabelaRodapeEComentario(t *testing.T) {
	p := partesDocx(t, docComTabela)
	corpo := p["word/document.xml"]
	for _, quer := range []string{"<w:tbl>", "<w:tc>", "Pedido", "trecho", `w:fill="D9D9D9"`, `r:id="rIdRod"`} {
		if !strings.Contains(corpo, quer) {
			t.Errorf("document.xml sem %q", quer)
		}
	}
	if strings.Contains(corpo, "conferir valor") || strings.Contains(corpo, "Dra. Ana") {
		t.Error("comentário vazou para o .docx")
	}
	rodape := p["word/footer1.xml"]
	if !strings.Contains(rodape, `w:instr="PAGE"`) || !strings.Contains(rodape, `w:instr="NUMPAGES"`) {
		t.Errorf("rodapé sem PAGE/NUMPAGES: %s", rodape)
	}
	if !strings.Contains(p["[Content_Types].xml"], "/word/footer1.xml") {
		t.Error("footer sem content type")
	}
	if !strings.Contains(p["word/_rels/document.xml.rels"], "footer1.xml") {
		t.Error("footer sem relação")
	}
}

func TestDocumentoValidoAceitaSoOConhecido(t *testing.T) {
	if !documentoValido(json.RawMessage(docComTabela)) {
		t.Error("tabela e comentário recusados")
	}
	for _, ruim := range []string{
		`{"type":"doc","content":[{"type":"sugestao"}]}`,
		`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"strike"}]}]}]}`,
	} {
		if documentoValido(json.RawMessage(ruim)) {
			t.Errorf("aceitou %s", ruim)
		}
	}
}

func TestDocxVisualLaw(t *testing.T) {
	doc := No{Type: "doc", Content: []No{
		{Type: "quadroResumo", Content: []No{paragrafo("Ponto")}},
		{Type: "paragraph", Content: []No{{Type: "text", Text: "chave", Marks: []Marca{{Type: "destaque"}}}}},
	}}
	if !conhecido(doc) {
		t.Fatal("quadroResumo e destaque devem ser aceitos")
	}
	var b strings.Builder
	corpoWord(&b, doc)
	for _, want := range []string{`w:fill="EAF1FB"`, `<w:highlight w:val="yellow"/>`, ">Ponto<"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("faltou %s em %s", want, b.String())
		}
	}
}
