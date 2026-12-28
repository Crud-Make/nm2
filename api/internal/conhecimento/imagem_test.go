package conhecimento

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestReduzirImagem(t *testing.T) {
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewGray(image.Rect(0, 0, 4000, 1000)))
	mime, dados, err := reduzirImagem("image/png", emMemoria(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(dados))
	if mime != "image/jpeg" || err != nil || cfg.Width != ladoMaximo || cfg.Height != 392 {
		t.Fatalf("mime %s cfg %+v err %v", mime, cfg, err)
	}
	if _, _, err := reduzirImagem("image/png", emMemoria([]byte("\x89PNG\r\n\x1a\nlixo"))); !errors.Is(err, errSemTexto) {
		t.Fatalf("png quebrado: %v", err)
	}
}
