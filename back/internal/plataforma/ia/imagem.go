package ia

import "encoding/base64"

// Formatos e teto da imagem na Messages API (https://platform.claude.com/docs/en/build-with-claude/vision,
// "Supported formats" e "Request limits": JPEG, PNG, GIF e WebP; até 10 MB em base64). HEIC não entra.
var tiposImagem = map[string]bool{"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true}

const imagemMaxBase64 = 10 << 20

// TipoPDF vai como bloco document, com o PDF inteiro (https://platform.claude.com/docs/en/build-with-claude/pdf-support,
// "base64": type document, source base64, media_type application/pdf; pedido até 128 MB).
const TipoPDF = "application/pdf"

// Imagem vai numa Mensagem do usuario, antes do texto; com Tipo TipoPDF vira documento.
type Imagem struct {
	Tipo  string // media type, ex.: image/png ou application/pdf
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
	tipo := "image"
	if i.Tipo == TipoPDF {
		tipo = "document"
	}
	return blocoAPI{Type: tipo, Source: &fonteImagem{
		Type: "base64", MediaType: i.Tipo, Data: base64.StdEncoding.EncodeToString(i.Dados),
	}}
}
