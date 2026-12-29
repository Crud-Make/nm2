package gmail

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Resumo é um e-mail da busca: id, remetente, assunto, data e o trecho que o Gmail devolve (snippet).
type Resumo struct {
	ID         string    `json:"id"`
	Remetente  string    `json:"remetente"`
	Assunto    string    `json:"assunto"`
	RecebidoEm time.Time `json:"recebidoEm"`
	Trecho     string    `json:"trecho"`
}

// Buscar lista até max e-mails pela consulta do Gmail (q, a mesma sintaxe da caixa de busca)
// (https://developers.google.com/gmail/api/reference/rest/v1/users.messages/list) e lê o cabeçalho de cada um no
// formato metadata (https://developers.google.com/gmail/api/reference/rest/v1/users.messages/get). O bool diz se a busca
// tem mais e-mails além desses.
func (c *Caixa) Buscar(ctx context.Context, consulta string, max int) ([]Resumo, bool, error) {
	q := url.Values{"maxResults": {strconv.Itoa(max)}}
	if consulta != "" {
		q.Set("q", consulta)
	}
	var l struct {
		Messages      []struct{ ID string } `json:"messages"`
		NextPageToken string                `json:"nextPageToken"`
	}
	if err := c.get(ctx, "/messages?"+q.Encode(), &l); err != nil {
		return nil, false, fmt.Errorf("listar e-mails: %w", err)
	}
	out := make([]Resumo, 0, len(l.Messages))
	for _, m := range l.Messages {
		var g struct {
			Snippet      string `json:"snippet"`
			InternalDate string `json:"internalDate"`
			Payload      parte  `json:"payload"`
		}
		caminho := "/messages/" + url.PathEscape(m.ID) + "?format=metadata&metadataHeaders=From&metadataHeaders=Subject"
		err := c.get(ctx, caminho, &g)
		if errors.Is(err, ErrNaoEncontrado) {
			continue // apagado entre a lista e a leitura
		}
		if err != nil {
			return nil, false, fmt.Errorf("ler cabeçalho do e-mail: %w", err)
		}
		r := Resumo{ID: m.ID, Trecho: g.Snippet}
		if ms, err := strconv.ParseInt(g.InternalDate, 10, 64); err == nil {
			r.RecebidoEm = time.UnixMilli(ms)
		}
		for _, h := range g.Payload.Headers {
			switch strings.ToLower(h.Name) {
			case "from":
				r.Remetente = h.Value
			case "subject":
				r.Assunto = h.Value
			}
		}
		out = append(out, r)
	}
	return out, l.NextPageToken != "", nil
}
