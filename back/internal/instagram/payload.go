package instagram

import (
	"encoding/json"

	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// Formato do webhook do Direct: docs/referencia/meta/instagram/messaging-webhooks.md.

type notificacao struct {
	Entry []struct {
		ID        string   `json:"id"`
		Messaging []evento `json:"messaging"`
	} `json:"entry"`
}

type evento struct {
	Sender struct {
		ID string `json:"id"`
	} `json:"sender"`
	Recipient struct {
		ID string `json:"id"`
	} `json:"recipient"`
	Timestamp int64           `json:"timestamp"` // milissegundos
	Message   json.RawMessage `json:"message"`
	Read      *struct {
		Mid string `json:"mid"`
	} `json:"read"`
	Reaction *struct {
		Mid    string `json:"mid"`
		Action string `json:"action"`
		Emoji  string `json:"emoji"`
	} `json:"reaction"`
}

type mensagemMeta struct {
	Mid         string `json:"mid"`
	Text        string `json:"text"`
	Attachments []struct {
		Type string `json:"type"`
	} `json:"attachments"`
	IsEcho        bool `json:"is_echo"`
	IsDeleted     bool `json:"is_deleted"`
	IsUnsupported bool `json:"is_unsupported"`
}

var tiposDeAnexo = map[string]string{
	"image": "image", "video": "video", "audio": "audio", "file": "document",
	"share": "share", "ig_post": "share", "story_mention": "story_mention",
	"reel": "reel", "ig_reel": "reel", "story": "story", "ig_story": "story",
	"ephemeral": "midia_temporaria",
}

// tipo desconhecido vira "nao_suportada": a mensagem entra e não trava as próximas.
func (m mensagemMeta) tipo() string {
	switch {
	case m.IsUnsupported:
		return "nao_suportada"
	case len(m.Attachments) > 0:
		if tipo, ok := tiposDeAnexo[m.Attachments[0].Type]; ok {
			return tipo
		}
		return "nao_suportada"
	case m.Text != "":
		return "text"
	}
	return "nao_suportada"
}

func (m mensagemMeta) previa() string {
	return conversa.Previa(m.tipo(), m.Text)
}
