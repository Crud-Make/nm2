package whatsapp

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// Formato do webhook messages: docs/referencia/meta/whatsapp/webhook-messages.md.

type notificacao struct {
	Entry []struct {
		Changes []struct {
			Value valor `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

type valor struct {
	Metadata struct {
		PhoneNumberID string `json:"phone_number_id"`
	} `json:"metadata"`
	Contacts []contatoMeta     `json:"contacts"`
	Messages []json.RawMessage `json:"messages"`
	Statuses []statusMeta      `json:"statuses"`
}

type contatoMeta struct {
	Profile struct {
		Name string `json:"name"`
	} `json:"profile"`
	WaID string `json:"wa_id"`
}

type mensagemMeta struct {
	From      string `json:"from"`
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Text      struct {
		Body string `json:"body"`
	} `json:"text"`
	// Toque em botão de template (messages/button) e em botão ou lista de mensagem interativa (messages/interactive).
	Button struct {
		Text string `json:"text"`
	} `json:"button"`
	Interactive struct {
		ButtonReply tituloMeta `json:"button_reply"`
		ListReply   tituloMeta `json:"list_reply"`
	} `json:"interactive"`
}

type tituloMeta struct {
	Title string `json:"title"`
}

type statusMeta struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Errors []struct {
		Code int32 `json:"code"`
	} `json:"errors"`
}

var tiposConhecidos = map[string]bool{
	"text": true, "image": true, "audio": true, "video": true, "document": true, "sticker": true,
	"location": true, "contacts": true, "interactive": true, "button": true, "reaction": true,
}

var statusDaMeta = map[string]conversa.Status{
	"sent": conversa.Enviada, "delivered": conversa.Entregue, "read": conversa.Lida, "played": conversa.Tocada,
	"failed": conversa.Falhou,
}

// tipo desconhecido vira "nao_suportada": a mensagem entra e não trava as próximas.
func (m mensagemMeta) tipo() string {
	if tiposConhecidos[m.Type] {
		return m.Type
	}
	return "nao_suportada"
}

// texto é o que o cliente disse: o que escreveu, ou o rótulo do botão ou do item de lista que tocou.
func (m mensagemMeta) texto() string {
	return cmp.Or(m.Text.Body, m.Button.Text, m.Interactive.ButtonReply.Title, m.Interactive.ListReply.Title)
}

func (m mensagemMeta) previa() string {
	if texto := m.texto(); texto != "" {
		return conversa.Previa("text", texto)
	}
	return conversa.Previa(m.tipo(), "")
}

func (m mensagemMeta) enviadaEm() (time.Time, error) {
	segundos, err := strconv.ParseInt(m.Timestamp, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("timestamp %q: %w", m.Timestamp, err)
	}
	return time.Unix(segundos, 0).UTC(), nil
}

func nomeDe(contatos []contatoMeta, waID string) string {
	for _, c := range contatos {
		if c.WaID == waID {
			return c.Profile.Name
		}
	}
	return ""
}
