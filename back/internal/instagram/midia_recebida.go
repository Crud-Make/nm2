package instagram

import (
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia"
)

// anexosComArquivo são os tipos de anexo que trazem arquivo para baixar; share, reel e story são links.
var anexosComArquivo = map[string]bool{"image": true, "video": true, "audio": true, "file": true}

// midiaRecebida pega o primeiro anexo com arquivo: a conversa guarda uma mídia por mensagem.
func midiaRecebida(tenant, mensagem pgtype.UUID, bruta json.RawMessage) (midia.Recebida, bool) {
	var m struct {
		Attachments []struct {
			Type    string `json:"type"`
			Payload struct {
				URL string `json:"url"`
			} `json:"payload"`
		} `json:"attachments"`
	}
	if json.Unmarshal(bruta, &m) != nil {
		return midia.Recebida{}, false
	}
	for _, a := range m.Attachments {
		if anexosComArquivo[a.Type] && a.Payload.URL != "" {
			return midia.Recebida{TenantID: tenant, MensagemID: mensagem, Canal: canal, Origem: a.Payload.URL}, true
		}
	}
	return midia.Recebida{}, false
}
