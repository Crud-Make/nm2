package microsoft

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func clienteFalso(t *testing.T, rotas *http.ServeMux) *Cliente {
	t.Helper()
	srv := httptest.NewServer(rotas)
	t.Cleanup(srv.Close)
	c := New("app-teste")
	c.login, c.graph = srv.URL+"/login", srv.URL+"/graph"
	return c
}

func TestLoginPorCodigo(t *testing.T) {
	rotas := http.NewServeMux()
	rotas.HandleFunc("POST /login/devicecode", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("client_id") != "app-teste" || !strings.Contains(r.FormValue("scope"), "Mail.Read") {
			t.Errorf("devicecode com form %v", r.Form)
		}
		_, _ = fmt.Fprint(w, `{"device_code":"dc","message":"Acesse e digite ABC","interval":0}`)
	})
	pedidos := 0
	carga := base64.RawURLEncoding.EncodeToString([]byte(`{"preferred_username":"escritorio@exemplo.com"}`))
	rotas.HandleFunc("POST /login/token", func(w http.ResponseWriter, _ *http.Request) {
		pedidos++
		if pedidos == 1 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprint(w, `{"error":"authorization_pending"}`)
			return
		}
		_, _ = fmt.Fprintf(w, `{"access_token":"a","refresh_token":"r","expires_in":3600,"id_token":"x.%s.y"}`, carga)
	})
	c := clienteFalso(t, rotas)
	codigo, err := c.IniciarLogin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	tok, endereco, err := c.EsperarLogin(t.Context(), codigo)
	if err != nil {
		t.Fatal(err)
	}
	if codigo.Mensagem != "Acesse e digite ABC" || tok.Acesso != "a" || tok.Renovacao != "r" || endereco != "escritorio@exemplo.com" || pedidos != 2 {
		t.Errorf("login = %+v, %+v, %q, %d pedidos", codigo, tok, endereco, pedidos)
	}
}

func TestLoginRecusado(t *testing.T) {
	rotas := http.NewServeMux()
	rotas.HandleFunc("POST /login/token", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprint(w, `{"error":"authorization_declined"}`)
	})
	if _, _, err := clienteFalso(t, rotas).EsperarLogin(t.Context(), Codigo{}); err == nil {
		t.Error("EsperarLogin recusado = nil, quero erro")
	}
}

func TestRenovar(t *testing.T) {
	rotas := http.NewServeMux()
	rotas.HandleFunc("POST /login/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("grant_type") != "refresh_token" || r.FormValue("refresh_token") != "r1" {
			t.Errorf("renovar com form %v", r.Form)
		}
		_, _ = fmt.Fprint(w, `{"access_token":"a2","refresh_token":"r2","expires_in":3600}`)
	})
	tok, err := clienteFalso(t, rotas).Renovar(t.Context(), "r1")
	if err != nil {
		t.Fatal(err)
	}
	if tok.Acesso != "a2" || tok.Renovacao != "r2" {
		t.Errorf("Renovar = %+v", tok)
	}
}

func TestLerPagina_SegueAteODeltaLink(t *testing.T) {
	rotas := http.NewServeMux()
	var base string
	rotas.HandleFunc("GET /graph/me/mailFolders/inbox/messages/delta", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer a" || r.URL.Query().Get("changeType") != "created" ||
			(r.URL.Query().Get("$skiptoken") == "" && r.URL.Query().Get("$filter") != "receivedDateTime ge 2026-10-22T13:00:00Z") {
			t.Errorf("pedido ao graph: %v %v", r.Header, r.URL)
		}
		if r.URL.Query().Get("$skiptoken") == "" {
			_, _ = fmt.Fprintf(w, `{"value":[{"id":"m1","subject":"Intimação","receivedDateTime":"2026-10-22T10:00:00Z",
				"body":{"content":"texto"},"from":{"emailAddress":{"address":"tj@jus.br"}}}],
				"@odata.nextLink":"%s/graph/me/mailFolders/inbox/messages/delta?changeType=created&$skiptoken=p2"}`, base)
			return
		}
		_, _ = fmt.Fprintf(w, `{"value":[],"@odata.deltaLink":"%s/graph/me/mailFolders/inbox/messages/delta?$deltatoken=d"}`, base)
	})
	c := clienteFalso(t, rotas)
	base = strings.TrimSuffix(c.graph, "/graph")
	p1, err := c.LerPagina(t.Context(), "a", "", time.Date(2026, 10, 22, 10, 0, 0, 0, time.FixedZone("BRT", -3*3600)))
	if err != nil {
		t.Fatal(err)
	}
	if p1.Fim || len(p1.Emails) != 1 || p1.Emails[0].Remetente != "tj@jus.br" || p1.Emails[0].Texto != "texto" {
		t.Fatalf("página 1 = %+v", p1)
	}
	p2, err := c.LerPagina(t.Context(), "a", p1.Proxima, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if !p2.Fim || !strings.Contains(p2.Proxima, "$deltatoken=d") {
		t.Errorf("página 2 = %+v", p2)
	}
}

func TestLerPagina_CursorDeOutroHostNaoLevaOToken(t *testing.T) {
	c := clienteFalso(t, http.NewServeMux())
	if _, err := c.LerPagina(t.Context(), "a", "https://atacante.exemplo/roubar", time.Time{}); err == nil {
		t.Error("LerPagina com cursor de outro host = nil, quero erro")
	}
}

func TestLerPagina_CursorVencido(t *testing.T) {
	for nome, resposta := range map[string]func(http.ResponseWriter){
		"410": func(w http.ResponseWriter) { w.WriteHeader(http.StatusGone) },
		"syncStateNotFound": func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprint(w, `{"error":{"code":"SyncStateNotFound"}}`)
		},
	} {
		t.Run(nome, func(t *testing.T) {
			rotas := http.NewServeMux()
			rotas.HandleFunc("GET /graph/", func(w http.ResponseWriter, _ *http.Request) { resposta(w) })
			c := clienteFalso(t, rotas)
			if _, err := c.LerPagina(t.Context(), "a", c.graph+"/me/delta?$deltatoken=velho", time.Time{}); !errors.Is(err, ErrCursorVencido) {
				t.Errorf("LerPagina = %v, quero ErrCursorVencido", err)
			}
		})
	}
}

func TestLerPagina_OutroErroNaoZeraCursor(t *testing.T) {
	rotas := http.NewServeMux()
	rotas.HandleFunc("GET /graph/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) })
	c := clienteFalso(t, rotas)
	if _, err := c.LerPagina(t.Context(), "a", "", time.Time{}); err == nil || errors.Is(err, ErrCursorVencido) {
		t.Errorf("LerPagina com 503 = %v, quero erro comum", err)
	}
}
