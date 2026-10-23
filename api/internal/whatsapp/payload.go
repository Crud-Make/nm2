package whatsapp

import (
	"encoding/json"
	"strconv"
	"time"
	"unicode/utf8"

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
	"sent": conversa.Enviada, "delivered": conversa.Entregue, "read": conversa.Lida, "failed": conversa.Falhou,
}

// tipo desconhecido vira "nao_suportada": a mensagem entra e não trava as próximas.
func (m mensagemMeta) tipo() string {
	if tiposConhecidos[m.Type] {
		return m.Type
	}
	return "nao_suportada"
}

func (m mensagemMeta) previa() string {
	if m.Type != "text" {
		return "[" + m.tipo() + "]"
	}
	const tamanho = 100
	if utf8.RuneCountInString(m.Text.Body) <= tamanho {
		return m.Text.Body
	}
	return string([]rune(m.Text.Body)[:tamanho]) + "…"
}

func (m mensagemMeta) enviadaEm() (time.Time, error) {
	segundos, err := strconv.ParseInt(m.Timestamp, 10, 64)
	if err != nil {
		return time.Time{}, err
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
