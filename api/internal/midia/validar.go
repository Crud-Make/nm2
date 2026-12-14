package midia

import (
	"fmt"
	"slices"
)

// regra é o que um canal aceita num tipo de mídia.
type regra struct {
	maximo int64
	mimes  []string
	rotulo string // como o motivo do 422 descreve a lista
}

const mb = 1 << 20

// regras vem da spec 005 (cenário 5) e do x-limites do contrato; áudio só como voz convertida (cenário 7).
var regras = map[string]map[string]regra{
	CanalWhatsApp: {
		TipoDocumento: {100 * mb, []string{
			"application/pdf", "application/msword", "application/vnd.ms-excel", "application/vnd.ms-powerpoint",
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			"application/vnd.openxmlformats-officedocument.presentationml.presentation",
			"text/plain",
		}, "pdf, doc, docx, xls, xlsx, ppt, pptx ou txt"},
		TipoImagem: {5 * mb, []string{"image/jpeg", "image/png"}, "jpeg ou png"},
		TipoVideo:  {16 * mb, []string{"video/mp4"}, "mp4"},
		TipoAudio:  {16 * mb, []string{"audio/ogg"}, "gravação de voz"},
	},
	CanalInstagram: {
		TipoDocumento: {25 * mb, []string{"application/pdf"}, "só PDF"},
		TipoImagem:    {8 * mb, []string{"image/jpeg", "image/png"}, "jpeg ou png"},
		TipoVideo:     {25 * mb, []string{"video/mp4", "video/webm"}, "mp4 ou webm"},
		TipoAudio:     {25 * mb, []string{"audio/mp4"}, "gravação de voz"},
	},
}

func init() { regras[CanalEvolution] = regras[CanalWhatsApp] } // é WhatsApp: mesmos limites

// Validar diz se o canal aceita o arquivo; recusa com o motivo que a tela mostra.
func Validar(canal, tipo, mime string, tamanho int64) error {
	r, ok := regras[canal][tipo]
	if !ok {
		return &RecusadaError{Motivo: fmt.Sprintf("canal %q não aceita %s", canal, tipo)}
	}
	if !slices.Contains(r.mimes, mime) {
		return &RecusadaError{Motivo: fmt.Sprintf("%s aceito: %s", tipo, r.rotulo)}
	}
	if tamanho > r.maximo {
		return &RecusadaError{Motivo: fmt.Sprintf("%s acima de %d MB", tipo, r.maximo/mb)}
	}
	return nil
}
