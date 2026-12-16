package gmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
)

// Caixa é a sessão da Gmail API de um escritório.
type Caixa struct {
	http *http.Client
	api  string
}

// Perfil devolve o endereço e o historyId atual (https://developers.google.com/gmail/api/reference/rest/v1/users/getProfile).
func (c *Caixa) Perfil(ctx context.Context) (endereco, historyID string, err error) {
	var p struct {
		EmailAddress string `json:"emailAddress"`
		HistoryID    string `json:"historyId"`
	}
	if err := c.get(ctx, "/profile", &p); err != nil {
		return "", "", err
	}
	return p.EmailAddress, p.HistoryID, nil
}

// Novos lista os ids das mensagens adicionadas depois de desde e o historyId para a próxima rodada
// (https://developers.google.com/gmail/api/reference/rest/v1/users.history/list). 404 = ErrHistoricoVencido.
func (c *Caixa) Novos(ctx context.Context, desde string) (ids []string, ultimo string, err error) {
	ultimo, pagina := desde, ""
	for {
		q := url.Values{"startHistoryId": {desde}, "historyTypes": {"messageAdded"}, "labelId": {"INBOX"}}
		if pagina != "" {
			q.Set("pageToken", pagina)
		}
		var r struct {
			History []struct {
				MessagesAdded []struct {
					Message struct {
						ID string `json:"id"`
					} `json:"message"`
				} `json:"messagesAdded"`
			} `json:"history"`
			HistoryID     string `json:"historyId"`
			NextPageToken string `json:"nextPageToken"`
		}
		if err := c.get(ctx, "/history?"+q.Encode(), &r); err != nil {
			if errors.Is(err, ErrNaoEncontrado) {
				return nil, "", ErrHistoricoVencido
			}
			return nil, "", err
		}
		for _, h := range r.History {
			for _, m := range h.MessagesAdded {
				ids = append(ids, m.Message.ID)
			}
		}
		if r.HistoryID != "" {
			ultimo = r.HistoryID
		}
		if r.NextPageToken == "" {
			return ids, ultimo, nil
		}
		pagina = r.NextPageToken
	}
}

type parte struct {
	MimeType string `json:"mimeType"`
	Headers  []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"headers"`
	Filename string `json:"filename"`
	Body     struct {
		Data         string `json:"data"`
		AttachmentID string `json:"attachmentId"`
		Size         int64  `json:"size"`
	} `json:"body"`
	Parts []parte `json:"parts"`
}

// Mensagem lê a mensagem no formato full e devolve o mesmo e-mail que o Outlook entrega à leitura
// (https://developers.google.com/gmail/api/reference/rest/v1/users.messages/get). O id leva o prefixo gmail:.
func (c *Caixa) Mensagem(ctx context.Context, id string) (microsoft.Email, error) {
	var m struct {
		ID           string   `json:"id"`
		InternalDate string   `json:"internalDate"`
		LabelIDs     []string `json:"labelIds"`
		Payload      parte    `json:"payload"`
	}
	if err := c.get(ctx, "/messages/"+url.PathEscape(id)+"?format=full", &m); err != nil {
		return microsoft.Email{}, err
	}
	e := microsoft.Email{ID: "gmail:" + m.ID, Texto: texto(m.Payload), Rotulos: m.LabelIDs}
	if ms, err := strconv.ParseInt(m.InternalDate, 10, 64); err == nil {
		e.RecebidoEm = time.UnixMilli(ms)
	}
	for _, h := range m.Payload.Headers {
		switch strings.ToLower(h.Name) {
		case "subject":
			e.Assunto = h.Value
		case "from":
			e.Remetente = endereco(h.Value)
		case "list-unsubscribe":
			e.EmMassa = true
		case "x-forwarded-for", "resent-from":
			for _, a := range strings.Fields(strings.ReplaceAll(h.Value, ",", " ")) {
				e.Encaminhou = append(e.Encaminhou, endereco(a))
			}
		}
	}
	anexos, err := c.anexos(ctx, m.ID, m.Payload)
	e.Anexos = anexos
	return e, err
}

func endereco(v string) string {
	if a, err := mail.ParseAddress(v); err == nil {
		return strings.ToLower(a.Address)
	}
	return strings.ToLower(strings.TrimSpace(v))
}

var tag = regexp.MustCompile(`(?s)<style.*?</style>|<script.*?</script>|<[^>]*>`)

// texto prefere text/plain; sem ele, o text/html sem tags.
func texto(p parte) string {
	if s := achar(p, "text/plain"); s != "" {
		return s
	}
	return strings.TrimSpace(html.UnescapeString(tag.ReplaceAllString(achar(p, "text/html"), " ")))
}

func achar(p parte, tipo string) string {
	if strings.HasPrefix(p.MimeType, tipo) && p.Body.Data != "" {
		// O corpo vem em base64url (https://developers.google.com/gmail/api/reference/rest/v1/users.messages.attachments).
		b, err := base64.URLEncoding.DecodeString(p.Body.Data)
		if err != nil {
			b, _ = base64.RawURLEncoding.DecodeString(p.Body.Data)
		}
		return string(b)
	}
	for _, f := range p.Parts {
		if s := achar(f, tipo); s != "" {
			return s
		}
	}
	return ""
}

func (c *Caixa) get(ctx context.Context, caminho string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.api+caminho, nil)
	if err != nil {
		return fmt.Errorf("montar requisição do gmail: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return traduzir(err, "chamar gmail")
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return ErrNaoEncontrado
	case resp.StatusCode == http.StatusUnauthorized:
		return ErrRevogado
	case resp.StatusCode != http.StatusOK:
		corpo, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusForbidden && (bytes.Contains(corpo, []byte("ateLimitExceeded")) || bytes.Contains(corpo, []byte("uota"))) {
			return fmt.Errorf("%w: %d", ErrCota, resp.StatusCode)
		}
		return fmt.Errorf("gmail respondeu %d: %s", resp.StatusCode, corpo)
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("ler resposta do gmail: %w", err)
	}
	return nil
}
