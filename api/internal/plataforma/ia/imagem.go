package ia

import "encoding/base64"

// Formatos e teto da imagem na Messages API (https://platform.claude.com/docs/en/build-with-claude/vision,
// "Supported formats" e "Request limits": JPEG, PNG, GIF e WebP; até 10 MB em base64). HEIC não entra.
var tiposImagem = map[string]bool{"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true}

const imagemMaxBase64 = 10 << 20

// Imagem vai numa Mensagem do usuario, antes do texto.
type Imagem struct {
	Tipo  string // media type, ex.: image/png
	Dados []byte
}

// ImagemAceita diz se o provedor lê a imagem; fora disso quem chama não envia (decisão 010).
func ImagemAceita(tipo string, tamanho int) bool {
	return tiposImagem[tipo] && base64.StdEncoding.EncodedLen(tamanho) <= imagemMaxBase64
}

type fonteImagem struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

func blocoImagem(i Imagem) blocoAPI {
	return blocoAPI{Type: "image", Source: &fonteImagem{
		Type: "base64", MediaType: i.Tipo, Data: base64.StdEncoding.EncodeToString(i.Dados),
	}}
}
