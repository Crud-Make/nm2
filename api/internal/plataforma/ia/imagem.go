package ia

import "encoding/base64"

// Formatos que a Responses API lê (https://developers.openai.com/api/docs/guides/images-vision, "Image input
// requirements"); HEIC não entra. O teto é nosso: a API aceita mais, mas a foto precisa subir dentro do PrazoChamada.
var tiposImagem = map[string]bool{"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true}

const imagemMaxBase64 = 10 << 20

// TipoPDF vai como input_file, com o PDF inteiro (https://developers.openai.com/api/docs/guides/file-inputs: até 50 MB
// somando os arquivos do pedido).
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

func parteAnexo(i Imagem) parteAPI {
	dados := "data:" + i.Tipo + ";base64," + base64.StdEncoding.EncodeToString(i.Dados)
	if i.Tipo == TipoPDF {
		return parteAPI{Type: "input_file", Filename: "documento.pdf", FileData: dados}
	}
	return parteAPI{Type: "input_image", ImageURL: dados}
}
