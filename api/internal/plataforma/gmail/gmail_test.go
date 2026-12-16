package gmail

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func caixaFalsa(t *testing.T, h http.HandlerFunc) *Caixa {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := Novo(Config{ClientID: "id", ClientSecret: "s", RedirectURL: "http://x"})
	c.ApontarPara(srv.URL)
	tok, _ := json.Marshal(oauth2.Token{AccessToken: "a", RefreshToken: "r", Expiry: time.Now().Add(time.Hour)}) //nolint:gosec // token falso do teste
	cx, err := c.Caixa(t.Context(), tok)
	if err != nil {
		t.Fatal(err)
	}
	return cx
}

func TestNovosEMensagem(t *testing.T) {
	corpo := base64.URLEncoding.EncodeToString([]byte("Processo 0001234-56.2024.8.26.0100 intimado"))
	cx := caixaFalsa(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer a" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/history":
			if r.URL.Query().Get("startHistoryId") != "10" || r.URL.Query().Get("historyTypes") != "messageAdded" {
				t.Errorf("query = %v", r.URL.Query())
			}
			_, _ = w.Write([]byte(`{"history":[{"messagesAdded":[{"message":{"id":"m1"}}]}],"historyId":"12"}`))
		case "/messages/m1":
			_, _ = w.Write([]byte(`{"id":"m1","internalDate":"1700000000000","payload":{"mimeType":"multipart/alternative",
				"headers":[{"name":"From","value":"TJSP <Intima@TJSP.jus.br>"},{"name":"Subject","value":"Intimação"}],
				"parts":[{"mimeType":"text/html","body":{"data":"PGI-b2k8L2I-"}},{"mimeType":"text/plain","body":{"data":"` + corpo + `"}}]}}`))
		default:
			http.NotFound(w, r)
		}
	})
	ids, ultimo, err := cx.Novos(t.Context(), "10")
	if err != nil || len(ids) != 1 || ultimo != "12" {
		t.Fatalf("Novos = %v %q %v", ids, ultimo, err)
	}
	conferirMensagem(t, cx)
}

func conferirMensagem(t *testing.T, cx *Caixa) {
	t.Helper()
	e, err := cx.Mensagem(t.Context(), "m1")
	if err != nil {
		t.Fatal(err)
	}
	if e.ID != "gmail:m1" || e.Remetente != "intima@tjsp.jus.br" || e.Assunto != "Intimação" || e.Texto != "Processo 0001234-56.2024.8.26.0100 intimado" || e.RecebidoEm.UnixMilli() != 1700000000000 {
		t.Errorf("Mensagem = %+v", e)
	}
}

func TestHistoricoVencidoERevogado(t *testing.T) {
	cx := caixaFalsa(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("startHistoryId") == "1" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	})
	if _, _, err := cx.Novos(t.Context(), "1"); !errors.Is(err, ErrHistoricoVencido) {
		t.Errorf("404 = %v, quero ErrHistoricoVencido", err)
	}
	if _, _, err := cx.Novos(t.Context(), "2"); !errors.Is(err, ErrRevogado) {
		t.Errorf("401 = %v, quero ErrRevogado", err)
	}
}

func TestTextoDoHTML(t *testing.T) {
	p := parte{MimeType: "text/html"}
	p.Body.Data = base64.RawURLEncoding.EncodeToString([]byte("<p>Olá&amp;<b>mundo</b></p>"))
	if s := texto(p); s != "Olá& mundo" && s != "Olá&mundo" {
		t.Errorf("texto = %q", s)
	}
}

func TestCotaEstourada(t *testing.T) {
	cx := caixaFalsa(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"errors":[{"reason":"rateLimitExceeded"}],"message":"Quota exceeded: Units per minute per user"}}`))
	})
	if _, _, err := cx.Antigos(t.Context(), ""); !errors.Is(err, ErrCota) {
		t.Errorf("403 de cota = %v, quero ErrCota", err)
	}
}
