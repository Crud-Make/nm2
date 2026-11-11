package google

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// novoTeste sobe um falso do Google (token e Calendar no mesmo servidor) e devolve o cliente apontado para ele.
func novoTeste(t *testing.T, h http.HandlerFunc) *Cliente {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := Novo(Config{ClientID: "id", ClientSecret: "segredo", RedirectURL: "https://nm/retorno"})
	c.oauth.Endpoint.TokenURL = srv.URL + "/token"
	c.api = srv.URL
	c.espera = time.Millisecond
	return c
}

func agendaTeste(t *testing.T, c *Cliente, expira time.Time) *Agenda {
	t.Helper()
	tok, _ := json.Marshal(map[string]any{"access_token": "acesso", "token_type": "Bearer", "refresh_token": "refresh", "expiry": expira})
	a, err := c.Agenda(context.Background(), tok)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func responder(w http.ResponseWriter, status int, corpo string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, corpo)
}

func TestConfigDoAmbienteExigeAsTres(t *testing.T) {
	_, err := ConfigDoAmbiente(func(string) string { return "" })
	if err == nil || !strings.Contains(err.Error(), "GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, GOOGLE_REDIRECT_URL") {
		t.Fatalf("erro = %v", err)
	}
	cfg, err := ConfigDoAmbiente(func(k string) string { return k })
	if err != nil || cfg.RedirectURL != "GOOGLE_REDIRECT_URL" {
		t.Fatalf("cfg = %+v, err = %v", cfg, err)
	}
}

func TestURLAutorizacaoPedeOfflineConsentEEscopos(t *testing.T) {
	u, err := url.Parse(Novo(Config{ClientID: "id", RedirectURL: "https://nm/retorno"}).URLAutorizacao("estado-1"))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("access_type") != "offline" || q.Get("prompt") != "consent" || q.Get("state") != "estado-1" {
		t.Fatalf("query = %v", q)
	}
	if q.Get("scope") != strings.Join(escopos, " ") || q.Get("redirect_uri") != "https://nm/retorno" {
		t.Fatalf("escopo ou redirect errado: %v", q)
	}
}

func TestTrocarConfereEscopos(t *testing.T) {
	casos := []struct {
		nome, escopo string
		erro         error
	}{
		{"todos concedidos", strings.Join(escopos, " "), nil},
		{"só freebusy", escopos[1], ErrEscopo},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			c := novoTeste(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/token" || r.FormValue("code") != "code-1" {
					t.Errorf("pedido inesperado %s code=%q", r.URL.Path, r.FormValue("code"))
				}
				responder(w, 200, `{"access_token":"a","token_type":"Bearer","refresh_token":"r","expires_in":3600,"scope":"`+caso.escopo+`"}`)
			})
			tok, err := c.Trocar(context.Background(), "code-1")
			if !errors.Is(err, caso.erro) {
				t.Fatalf("erro = %v, quer %v", err, caso.erro)
			}
			if caso.erro == nil && !strings.Contains(string(tok), `"refresh_token":"r"`) {
				t.Fatalf("token sem refresh: %s", tok)
			}
		})
	}
}

func TestInvalidGrantViraErrRevogado(t *testing.T) {
	c := novoTeste(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" {
			t.Errorf("não devia chamar a API com token revogado: %s", r.URL.Path)
		}
		responder(w, 400, `{"error":"invalid_grant","error_description":"Token has been expired or revoked."}`)
	})
	if _, err := c.Trocar(context.Background(), "x"); !errors.Is(err, ErrRevogado) {
		t.Fatalf("trocar: %v", err)
	}
	_, err := agendaTeste(t, c, time.Now().Add(-time.Hour)).Calendarios(context.Background())
	if !errors.Is(err, ErrRevogado) {
		t.Fatalf("refresh: %v", err)
	}
}

func TestRefreshRenovaOAcesso(t *testing.T) {
	c := novoTeste(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			if r.FormValue("grant_type") != "refresh_token" || r.FormValue("refresh_token") != "refresh" {
				t.Errorf("refresh errado: %v", r.Form)
			}
			responder(w, 200, `{"access_token":"novo","token_type":"Bearer","expires_in":3600}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer novo" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		responder(w, 200, `{"items":[]}`)
	})
	if _, err := agendaTeste(t, c, time.Now().Add(-time.Hour)).Calendarios(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestLivresDevolveOcupados(t *testing.T) {
	c := novoTeste(t, func(w http.ResponseWriter, r *http.Request) {
		var p pedidoFreeBusy
		_ = json.NewDecoder(r.Body).Decode(&p)
		if r.Method != http.MethodPost || r.URL.Path != "/freeBusy" || p.Items[0].ID != "esc@x" || p.TimeMin.Hour() != 12 {
			t.Errorf("pedido %s %s %+v", r.Method, r.URL.Path, p)
		}
		responder(w, 200, `{"calendars":{"esc@x":{"busy":[{"start":"2026-10-30T17:00:00Z","end":"2026-10-30T18:00:00Z"}]}}}`)
	})
	sp := time.FixedZone("BRT", -3*3600)
	blocos, err := agendaTeste(t, c, time.Now().Add(time.Hour)).Livres(context.Background(), "esc@x",
		time.Date(2026, 10, 30, 9, 0, 0, 0, sp), time.Date(2026, 10, 30, 18, 0, 0, 0, sp))
	if err != nil || len(blocos) != 1 || blocos[0].Inicio.In(sp).Hour() != 14 {
		t.Fatalf("blocos = %+v, err = %v", blocos, err)
	}
}

func TestLivresComErroDoCalendario(t *testing.T) {
	c := novoTeste(t, func(w http.ResponseWriter, _ *http.Request) {
		responder(w, 200, `{"calendars":{"esc@x":{"busy":[],"errors":[{"domain":"global","reason":"backendError"}]}}}`)
	})
	_, err := agendaTeste(t, c, time.Now().Add(time.Hour)).Livres(context.Background(), "esc@x", time.Now(), time.Now().Add(time.Hour))
	if !errors.Is(err, ErrIndisponivel) {
		t.Fatalf("erro = %v", err)
	}
}
