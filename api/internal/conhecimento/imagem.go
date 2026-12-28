package conhecimento

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // registra o decodificador
	"image/jpeg"
	_ "image/png" // registra o decodificador
	"io"

	"github.com/Crud-Make/nm2/api/internal/midia"
)

// comoVeio carrega a imagem que vai ao modelo sem reduzir.
func comoVeio(mime string, c *io.SectionReader) (string, []byte, error) {
	dados, err := lerAte(c, parteMaxima)
	if errors.Is(err, midia.ErrArquivoGrande) {
		return "", nil, &semTextoPorque{detalhe: "Foto grande demais para a leitura por IA (acima de 20 MB). Envie em resolução menor."}
	}
	return mime, dados, err
}

// ladoMaximo cabe na visão da OpenAI sem ela reduzir: 1568 px são 49x49 blocos de 32 px, abaixo dos 2.500 do detalhe
// alto (guia Images and vision).
const ladoMaximo = 1568

// reduzirImagem devolve a imagem com o lado maior até ladoMaximo, em JPEG; a que já cabe passa igual. PNG, JPEG ou
// GIF que não decodifica vira sem_texto. shortcut: WebP não tem decodificador na stdlib e passa sem reduzir; se a API
// recusar, o 400 vira sem_texto no leitor. Lê do disco; só a imagem que vai sem reduzir é carregada, até parteMaxima.
func reduzirImagem(mime string, c *io.SectionReader) (string, []byte, error) {
	if mime == "image/webp" {
		return comoVeio(mime, c)
	}
	cfg, _, err := image.DecodeConfig(io.NewSectionReader(c, 0, c.Size()))
	if err != nil {
		return "", nil, &semTextoPorque{detalhe: "Imagem corrompida ou ilegível."}
	}
	if max(cfg.Width, cfg.Height) <= ladoMaximo {
		return comoVeio(mime, c)
	}
	img, _, err := image.Decode(io.NewSectionReader(c, 0, c.Size()))
	if err != nil {
		return "", nil, &semTextoPorque{detalhe: "Imagem corrompida ou ilegível."}
	}
	b := img.Bounds()
	w, h := b.Dx()*ladoMaximo/max(b.Dx(), b.Dy()), b.Dy()*ladoMaximo/max(b.Dx(), b.Dy())
	menor := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	for y := range menor.Bounds().Dy() {
		for x := range menor.Bounds().Dx() { // vizinho mais próximo: basta para a IA ler o texto
			menor.Set(x, y, img.At(b.Min.X+x*b.Dx()/w, b.Min.Y+y*b.Dy()/h))
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, menor, &jpeg.Options{Quality: 85}); err != nil {
		return "", nil, fmt.Errorf("reduzir imagem: %w", err)
	}
	return "image/jpeg", buf.Bytes(), nil
}
