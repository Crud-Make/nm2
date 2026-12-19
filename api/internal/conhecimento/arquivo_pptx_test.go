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
	texto, err := extrairTexto(context.Background(), buf.Bytes(), prazoPDF)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(texto); strings.Join(got, " ") != "um dois dez" {
		t.Fatalf("texto = %q", texto)
	}
}

func TestExtrairTexto_VideoFicaSemTextoPedindoAudio(t *testing.T) {
	mov := append([]byte("\x00\x00\x00\x14ftypqt  "), make([]byte, 64)...)
	_, err := extrairTexto(context.Background(), mov, prazoPDF)
	st, ok := errors.AsType[*semTextoPorque](err)
	if !ok || st.detalhe != motivoVideo || !errors.Is(err, errSemTexto) {
		t.Fatalf("err = %v", err)
	}
	if tipo, _ := mimeDaMidia(append([]byte("\x00\x00\x00\x14ftypM4A "), make([]byte, 64)...)); tipo != tipoAudio {
		t.Fatalf("m4a virou %q", tipo)
	}
}
