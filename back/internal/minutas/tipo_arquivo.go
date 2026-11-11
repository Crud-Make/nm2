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

// Mimes de áudio e vídeo do processo (056-C2); vídeo só quando o ffprobe acha a trilha de imagem.
const (
	mimeMP3  = "audio/mpeg"
	mimeM4A  = "audio/mp4"
	mimeMP4  = "video/mp4"
	mimeOGG  = "audio/ogg"
	mimeWAV  = "audio/wav"
	mimeWEBA = "audio/webm"
	mimeWEBM = "video/webm"
	mimeMOV  = "video/quicktime"
)

// mimeDoArquivo olha o começo do arquivo; zip só vale como .docx se tiver word/document.xml.
func mimeDoArquivo(f *os.File, tamanho int64) string {
	cabeca := make([]byte, 12)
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
	return mimeMidia(cabeca)
}

// mimeMidia reconhece mp3, m4a/mp4, mov, ogg/opus, wav e webm pelo começo do arquivo.
func mimeMidia(c []byte) string {
	switch {
	case bytes.HasPrefix(c, []byte("ID3")), len(c) > 1 && c[0] == 0xFF && c[1]&0xE0 == 0xE0:
		return mimeMP3
	case len(c) >= 12 && string(c[4:8]) == "ftyp" && string(c[8:12]) == "qt  ":
		return mimeMOV
	case len(c) >= 12 && string(c[4:8]) == "ftyp":
		return mimeM4A
	case bytes.HasPrefix(c, []byte("OggS")):
		return mimeOGG
	case len(c) >= 12 && string(c[:4]) == "RIFF" && string(c[8:12]) == "WAVE":
		return mimeWAV
	case bytes.HasPrefix(c, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return mimeWEBA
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
