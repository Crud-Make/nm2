package conhecimento

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
)

// Ordem do Thiago (16/12/2026): só a aba Principal entra na memória; propaganda, no-reply e lista em massa ficam fora.
func TestServeAMemoria_GmailFalso(t *testing.T) {
	msgs := map[string]string{
		"pessoal": `"labelIds":["INBOX","CATEGORY_PERSONAL"],"payload":{"headers":[{"name":"From","value":"Ana <ana@x.com>"}]}`,
		"promo":   `"labelIds":["INBOX","CATEGORY_PROMOTIONS"],"payload":{"headers":[{"name":"From","value":"loja@aliexpress.com"}]}`,
		"update":  `"labelIds":["INBOX","CATEGORY_UPDATES"],"payload":{"headers":[{"name":"From","value":"conta@google.com"}]}`,
		"spam":    `"labelIds":["SPAM","CATEGORY_PERSONAL"],"payload":{"headers":[{"name":"From","value":"ana@x.com"}]}`,
		"noreply": `"labelIds":["INBOX","CATEGORY_PERSONAL"],"payload":{"headers":[{"name":"From","value":"OLX <no-reply@olx.com.br>"}]}`,
		"lista":   `"labelIds":["INBOX","CATEGORY_PERSONAL"],"payload":{"headers":[{"name":"From","value":"news@tiktok.com"},{"name":"List-Unsubscribe","value":"<mailto:u@tiktok.com>"}]}`,
		"semaba":  `"labelIds":["INBOX"],"payload":{"headers":[{"name":"From","value":"ana@x.com"}]}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/messages/")
		_, _ = w.Write([]byte(`{"id":"` + id + `","internalDate":"0",` + msgs[id] + `}`))
	}))
	t.Cleanup(srv.Close)
	g := gmail.Novo(gmail.Config{ClientID: "id", ClientSecret: "s", RedirectURL: "http://x"})
	g.ApontarPara(srv.URL)
	tok, _ := json.Marshal(oauth2.Token{AccessToken: "a", RefreshToken: "r", Expiry: time.Now().Add(time.Hour)}) //nolint:gosec // token falso do teste
	cx, err := g.Caixa(t.Context(), tok)
	if err != nil {
		t.Fatal(err)
	}
	for id := range msgs {
		e, err := cx.Mensagem(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		if got, quer := serveAMemoria(e), id == "pessoal"; got != quer {
			t.Errorf("%s: serveAMemoria = %v, quer %v", id, got, quer)
		}
	}
}
