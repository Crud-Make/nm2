package conhecimento

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestExtrairTexto_PPTXNaOrdemDosSlides(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, s := range []struct{ nome, texto string }{{"ppt/slides/slide10.xml", "dez"}, {"ppt/slides/slide2.xml", "dois"}, {"ppt/slides/slide1.xml", "um"}} {
		w, _ := z.Create(s.nome)
		_, _ = w.Write([]byte(`<p:sld xmlns:p="p" xmlns:a="a"><a:p><a:r><a:t>` + s.texto + `</a:t></a:r></a:p></p:sld>`))
	}
	_ = z.Close()
	texto, err := extrairTexto(context.Background(), emMemoria(buf.Bytes()), prazoPDF)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(texto); strings.Join(got, " ") != "um dois dez" {
		t.Fatalf("texto = %q", texto)
	}
}

func TestExtrairTexto_VideoFicaSemTextoPedindoAudio(t *testing.T) {
	mov := append([]byte("\x00\x00\x00\x14ftypqt  "), make([]byte, 64)...)
	_, err := extrairTexto(context.Background(), emMemoria(mov), prazoPDF)
	st, ok := errors.AsType[*semTextoPorque](err)
	if !ok || st.detalhe != motivoVideo || !errors.Is(err, errSemTexto) {
		t.Fatalf("err = %v", err)
	}
	if tipo, _ := mimeDaMidia(append([]byte("\x00\x00\x00\x14ftypM4A "), make([]byte, 64)...)); tipo != tipoAudio {
		t.Fatalf("m4a virou %q", tipo)
	}
}

// pptx como o PowerPoint grava (declaração XML, namespaces reais, forma agrupada, tabela e anotações), vindo do Drive.
func TestExtrairTexto_PPTXReal(t *testing.T) {
	const ns = `xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"`
	partes := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		"ppt/slides/slide1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><p:sld ` + ns + `><p:cSld><p:spTree>` +
			`<p:grpSp><p:sp><p:txBody><a:p><a:r><a:t>agrupado</a:t></a:r></a:p></p:txBody></p:sp></p:grpSp>` +
			`<p:graphicFrame><a:graphic><a:graphicData><a:tbl><a:tr><a:tc><a:txBody><a:p><a:r><a:t>celula</a:t></a:r></a:p></a:txBody></a:tc></a:tr></a:tbl></a:graphicData></a:graphic></p:graphicFrame>` +
			`</p:spTree></p:cSld></p:sld>`,
		"ppt/notesSlides/notesSlide1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><p:notes ` + ns + `><a:p><a:r><a:t>anotacao</a:t></a:r></a:p></p:notes>`,
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, nome := range []string{"[Content_Types].xml", "ppt/slides/slide1.xml", "ppt/notesSlides/notesSlide1.xml"} {
		w, _ := z.Create(nome)
		_, _ = w.Write([]byte(partes[nome]))
	}
	_ = z.Close()
	if tipo, _ := mimeDaMidia(buf.Bytes()); tipo != "" {
		t.Fatalf("pptx virou mídia %q", tipo)
	}
	texto, err := extrairTexto(context.Background(), emMemoria(buf.Bytes()), prazoPDF)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"agrupado", "celula", "anotacao"} {
		if !strings.Contains(texto, w) {
			t.Fatalf("falta %q em %q", w, texto)
		}
	}
}
