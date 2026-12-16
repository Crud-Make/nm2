package gmail

import (
	"context"
	"net/url"
)

// Antigos lista uma página (até 25, para caber na cota por minuto) dos ids da aba Principal (category:primary, support.google.com/mail/answer/7190) dos últimos 90 dias e o token da próxima; "" é a última
// (https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/list).
func (c *Caixa) Antigos(ctx context.Context, pagina string) (ids []string, proxima string, err error) {
	q := url.Values{"labelIds": {"INBOX"}, "q": {"(category:primary OR from:jus.br) newer_than:90d"}, "maxResults": {"25"}}
	if pagina != "" {
		q.Set("pageToken", pagina)
	}
	var r struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
		NextPageToken string `json:"nextPageToken"`
	}
	if err := c.get(ctx, "/messages?"+q.Encode(), &r); err != nil {
		return nil, "", err
	}
	for _, m := range r.Messages {
		ids = append(ids, m.ID)
	}
	return ids, r.NextPageToken, nil
}
