package minutas

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
)

// Mimes aceitos, sempre decididos pelos bytes, nunca pela extensão (spec 019).
const (
	mimePDF  = "application/pdf"
	mimeDOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	mimePNG  = "image/png"
	mimeJPEG = "image/jpeg"
)

// mimeDoArquivo olha o começo do arquivo; zip só vale como .docx se tiver word/document.xml.
func mimeDoArquivo(f *os.File, tamanho int64) string {
	cabeca := make([]byte, 8)
	n, _ := f.ReadAt(cabeca, 0) // arquivo curto devolve EOF com o que leu
	cabeca = cabeca[:n]
	switch {
	case bytes.HasPrefix(cabeca, []byte("%PDF-")):
		return mimePDF
	case bytes.HasPrefix(cabeca, []byte("\x89PNG\r\n\x1a\n")):
		return mimePNG
	case bytes.HasPrefix(cabeca, []byte{0xFF, 0xD8, 0xFF}):
		return mimeJPEG
	case bytes.HasPrefix(cabeca, []byte("PK\x03\x04")) && ehDocx(f, tamanho):
		return mimeDOCX
	}
	return ""
}

// ehDocx confere a parte principal do Word dentro do zip.
func ehDocx(r io.ReaderAt, tamanho int64) bool {
	z, err := zip.NewReader(r, tamanho)
	if err != nil {
		return false
	}
	for _, f := range z.File {
		if f.Name == "word/document.xml" {
			return true
		}
	}
	return false
}
