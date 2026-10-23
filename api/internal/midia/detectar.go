package midia

import (
	"bytes"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
)

// assinaturaOLE abre doc, xls e ppt antigos (Compound File Binary).
var assinaturaOLE = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}

// officePorExtensao: os bytes só dizem "zip" ou "OLE"; a extensão escolhe qual Office dentro dessa família.
var officePorExtensao = map[string]map[string]string{
	"application/zip": {
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	},
	"ole": {
		".doc": "application/msword",
		".xls": "application/vnd.ms-excel",
		".ppt": "application/vnd.ms-powerpoint",
	},
	"text/plain": {".txt": "text/plain"},
}

// detectar devolve o mime pelos bytes; o nome só desempata dentro da família que os bytes já provaram.
func detectar(dados []byte, nome string) string {
	cabeca := dados[:min(len(dados), 512)]
	if len(cabeca) >= 8 && string(cabeca[4:8]) == "ftyp" {
		return "video/mp4" // MP4 e M4A (o sniff da stdlib não reconhece a marca M4A)
	}
	familia, _, err := mime.ParseMediaType(http.DetectContentType(cabeca))
	if err != nil {
		return "application/octet-stream"
	}
	if bytes.HasPrefix(cabeca, assinaturaOLE) {
		familia = "ole"
	}
	if porExt, ok := officePorExtensao[familia]; ok {
		if m, ok := porExt[strings.ToLower(filepath.Ext(nome))]; ok {
			return m
		}
		if familia == "ole" {
			return "application/octet-stream"
		}
	}
	if familia == "application/ogg" {
		return "audio/ogg" // o sniff não separa; vídeo em ogg não entra em nenhum canal
	}
	return familia
}

// tipoDe classifica o mime no tipo de mídia que a Meta entende.
func tipoDe(m string) string {
	switch {
	case strings.HasPrefix(m, "image/"):
		return TipoImagem
	case strings.HasPrefix(m, "video/"):
		return TipoVideo
	case strings.HasPrefix(m, "audio/"):
		return TipoAudio
	default:
		return TipoDocumento
	}
}
