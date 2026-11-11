package whatsapp

import (
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia"
)

// anexoMeta é o objeto de mídia do webhook (image, audio, video, document, sticker): o arquivo fica na Meta pelo id.
type anexoMeta struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	Filename string `json:"filename"`
	Caption  string `json:"caption"`
	Voice    bool   `json:"voice"`
}

// midiaRecebida acha a mídia da mensagem; false quando o tipo não traz arquivo.
func midiaRecebida(tenant, mensagem pgtype.UUID, bruta json.RawMessage) (midia.Recebida, bool) {
	var m struct {
		Image, Audio, Video, Document, Sticker *anexoMeta
	}
	if json.Unmarshal(bruta, &m) != nil {
		return midia.Recebida{}, false
	}
	for _, a := range []*anexoMeta{m.Image, m.Audio, m.Video, m.Document, m.Sticker} {
		if a != nil && a.ID != "" {
			return midia.Recebida{
				TenantID: tenant, MensagemID: mensagem, Canal: canal, Origem: a.ID,
				Mime: a.MimeType, NomeArquivo: a.Filename, Legenda: a.Caption, Voz: a.Voice,
			}, true
		}
	}
	return midia.Recebida{}, false
}
