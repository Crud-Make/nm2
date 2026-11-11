package minutas

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// xmlMaximo barra o zip-bomba: o document.xml de uma peça não chega perto disso.
const xmlMaximo = 50 << 20

// lerDocx tira o texto de word/document.xml só com a stdlib (decisão 011); parágrafo vira quebra de linha.
func lerDocx(caminho string) (extracao, error) {
	z, err := zip.OpenReader(caminho)
	if err != nil {
		return extracao{estado: arqIlegivel, motivo: "docx corrompido"}, nil //nolint:nilerr // o arquivo é que não serve
	}
	defer z.Close() //nolint:errcheck // só leitura
	f, err := z.Open("word/document.xml")
	if err != nil {
		return extracao{estado: arqIlegivel, motivo: "docx sem documento"}, nil //nolint:nilerr // idem
	}
	defer f.Close() //nolint:errcheck // só leitura
	texto, err := textoDoXML(io.LimitReader(f, xmlMaximo))
	if err != nil {
		return extracao{estado: arqIlegivel, motivo: "docx corrompido"}, nil //nolint:nilerr // idem
	}
	return comTexto(texto, 0), nil
}

// textoDoXML junta os w:t; w:p fecha a linha, w:tab e w:br viram tab e quebra.
func textoDoXML(r io.Reader) (string, error) {
	dec := xml.NewDecoder(r)
	var b strings.Builder
	dentroDeT := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return b.String(), nil
		}
		if err != nil {
			return "", fmt.Errorf("xml do docx: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			dentroDeT = t.Name.Local == "t"
			escreverMarca(&b, t.Name.Local)
		case xml.EndElement:
			dentroDeT = false
			if t.Name.Local == "p" {
				b.WriteByte('\n')
			}
		case xml.CharData:
			if dentroDeT {
				b.Write(t)
			}
		}
	}
}

// escreverMarca traduz as marcas de espaço do Word.
func escreverMarca(b *strings.Builder, nome string) {
	switch nome {
	case "tab":
		b.WriteByte('\t')
	case "br", "cr":
		b.WriteByte('\n')
	}
}
