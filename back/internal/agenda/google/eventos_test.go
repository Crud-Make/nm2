package google

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

const chave = "3F2504E0-4F89-11D3-9A0C-0305E82C3301"

func TestCriarEventoUsaIDDaChave(t *testing.T) {
	c := novoTeste(t, func(w http.ResponseWriter, r *http.Request) {
		var e eventoGoogle
		_ = json.NewDecoder(r.Body).Decode(&e)
		if r.URL.Path != "/calendars/esc@x/events" || e.ID != "3f2504e04f8911d39a0c0305e82c3301" || e.Summary != "Reunião — Ana" {
			t.Errorf("pedido %s %+v", r.URL.Path, e)
		}
		responder(w, 200, `{"id":"`+e.ID+`","htmlLink":"https://calendar.google.com/e","status":"confirmed","start":{"dateTime":"2026-10-30T17:00:00Z"},"end":{"dateTime":"2026-10-30T18:00:00Z"}}`)
	})
	ini := time.Date(2026, 10, 30, 17, 0, 0, 0, time.UTC)
	ev, err := agendaTeste(t, c, time.Now().Add(time.Hour)).CriarEvento(context.Background(), "esc@x", chave,
		NovoEvento{Titulo: "Reunião — Ana", Inicio: ini, Fim: ini.Add(time.Hour)})
	if err != nil || ev.Link == "" || !ev.Inicio.Equal(ini) {
		t.Fatalf("evento = %+v, err = %v", ev, err)
	}
}

func TestCriarEventoDuplicadoDevolveOExistente(t *testing.T) {
	c := novoTeste(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			responder(w, 409, `{"error":{"code":409,"errors":[{"reason":"duplicate"}]}}`)
			return
		}
		if r.URL.Path != "/calendars/esc@x/events/"+IDEvento(chave) {
			t.Errorf("get em %s", r.URL.Path)
		}
		responder(w, 200, `{"id":"`+IDEvento(chave)+`","htmlLink":"l","start":{"dateTime":"2026-10-30T17:00:00Z"},"end":{"dateTime":"2026-10-30T18:00:00Z"}}`)
	})
	ev, err := agendaTeste(t, c, time.Now().Add(time.Hour)).CriarEvento(context.Background(), "esc@x", chave, NovoEvento{})
	if err != nil || ev.ID != IDEvento(chave) {
		t.Fatalf("evento = %+v, err = %v", ev, err)
	}
}

func TestApagarEventoJaApagadoNaoEErro(t *testing.T) {
	for _, status := range []int{204, 404, 410} {
		c := novoTeste(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodDelete {
				t.Errorf("método %s", r.Method)
			}
			w.WriteHeader(status)
		})
		if err := agendaTeste(t, c, time.Now().Add(time.Hour)).ApagarEvento(context.Background(), "esc@x", "ev1"); err != nil {
			t.Fatalf("status %d: %v", status, err)
		}
	}
}

func TestEventoSumidoENaoEncontrado(t *testing.T) {
	c := novoTeste(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(410) })
	if _, err := agendaTeste(t, c, time.Now().Add(time.Hour)).Evento(context.Background(), "esc@x", "ev1"); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("erro = %v", err)
	}
}

func TestCalendariosSegueAsPaginas(t *testing.T) {
	c := novoTeste(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pageToken") == "" {
			responder(w, 200, `{"items":[{"id":"esc@x","summary":"Escritório","primary":true}],"nextPageToken":"p2"}`)
			return
		}
		responder(w, 200, `{"items":[{"id":"outro","summary":"Outro"}]}`)
	})
	cals, err := agendaTeste(t, c, time.Now().Add(time.Hour)).Calendarios(context.Background())
	if err != nil || len(cals) != 2 || !cals[0].Principal || cals[1].Nome != "Outro" {
		t.Fatalf("calendários = %+v, err = %v", cals, err)
	}
}

func TestCotaTentaDeNovoAteTres(t *testing.T) {
	casos := []struct {
		nome, corpo string
		status      int
		falhas      int
		quer        error
	}{
		{"429 passa na terceira", `{}`, 429, 2, nil},
		{"403 rateLimit esgota", `{"error":{"errors":[{"reason":"rateLimitExceeded"}]}}`, 403, 5, ErrIndisponivel},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			chamadas := 0
			c := novoTeste(t, func(w http.ResponseWriter, _ *http.Request) {
				chamadas++
				if chamadas <= caso.falhas {
					responder(w, caso.status, caso.corpo)
					return
				}
				responder(w, 200, `{"items":[]}`)
			})
			_, err := agendaTeste(t, c, time.Now().Add(time.Hour)).Calendarios(context.Background())
			if !errors.Is(err, caso.quer) || chamadas != 3 {
				t.Fatalf("erro = %v, chamadas = %d", err, chamadas)
			}
		})
	}
}

func TestErroDoServidorEIndisponivel(t *testing.T) {
	c := novoTeste(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) })
	if _, err := agendaTeste(t, c, time.Now().Add(time.Hour)).Calendarios(context.Background()); !errors.Is(err, ErrIndisponivel) {
		t.Fatalf("erro = %v", err)
	}
}
