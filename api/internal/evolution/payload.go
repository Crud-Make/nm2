package evolution

import (
	"encoding/json"
	"strings"
)

// Formato do webhook da Evolution v2 com byEvents=false: o nome do evento vem minúsculo e com ponto
// (https://docs.evolutionfoundation.com.br/evolution-api/webhooks; MESSAGES_UPSERT e CONNECTION_UPDATE).
type notificacao struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

type estadoConexao struct {
	State string `json:"state"`
}

type mensagemEvo struct {
	Key struct {
		RemoteJid string `json:"remoteJid"`
		FromMe    bool   `json:"fromMe"`
		ID        string `json:"id"`
	} `json:"key"`
	PushName         string      `json:"pushName"`
	Message          conteudoEvo `json:"message"`
	MessageTimestamp int64       `json:"messageTimestamp"` // segundos
}

type midiaEvo struct {
	Caption  string `json:"caption"`
	Mimetype string `json:"mimetype"`
	FileName string `json:"fileName"`
	PTT      bool   `json:"ptt"`
}

type conteudoEvo struct {
	Conversation        string `json:"conversation"`
	ExtendedTextMessage *struct {
		Text string `json:"text"`
	} `json:"extendedTextMessage"`
	ImageMessage    *midiaEvo `json:"imageMessage"`
	VideoMessage    *midiaEvo `json:"videoMessage"`
	AudioMessage    *midiaEvo `json:"audioMessage"`
	DocumentMessage *midiaEvo `json:"documentMessage"`
}

// deCliente: só conversa individual; grupo (@g.us), status@broadcast e canais ficam de fora.
// shortcut: contato com JID @lid (número oculto) também fica de fora; tratar quando aparecer no escritório.
func (m mensagemEvo) deCliente() bool {
	return !m.Key.FromMe && m.Key.ID != "" && strings.HasSuffix(m.Key.RemoteJid, "@s.whatsapp.net")
}

// tipo usa os nomes da coluna tipo das mensagens (os da Meta), para a caixa mostrar igual.
func (c conteudoEvo) tipo() (string, *midiaEvo) {
	switch {
	case c.ImageMessage != nil:
		return "image", c.ImageMessage
	case c.VideoMessage != nil:
		return "video", c.VideoMessage
	case c.AudioMessage != nil:
		return "audio", c.AudioMessage
	case c.DocumentMessage != nil:
		return "document", c.DocumentMessage
	case c.texto() != "":
		return "text", nil
	}
	return "nao_suportada", nil
}

func (c conteudoEvo) texto() string {
	if c.ExtendedTextMessage != nil {
		return c.ExtendedTextMessage.Text
	}
	return c.Conversation
}
