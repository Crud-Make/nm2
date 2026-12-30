package leis

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// O leis-mcp devolve a resposta pelo id do pedido: com o id repetido, a consulta de um recebe a do outro.
func TestChamar_ConsultasJuntasNaoTrocamAResposta(t *testing.T) {
	var (
		mu       sync.Mutex
		textoDo  = map[string]string{}
		chegaram sync.WaitGroup
	)
	chegaram.Add(2)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			ID     json.RawMessage
			Method string
			Params struct{ Arguments map[string]string }
		}
		_ = json.NewDecoder(r.Body).Decode(&p)
		if p.Method == "tools/call" {
			mu.Lock()
			textoDo[string(p.ID)] = p.Params.Arguments["norma"]
			mu.Unlock()
			chegaram.Done()
			chegaram.Wait()
		}
		mu.Lock()
		defer mu.Unlock()
		_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":%q}]}}`, textoDo[string(p.ID)])
	}))
	t.Cleanup(s.Close)
	c := Novo(s.URL, s.Client())
	var wg sync.WaitGroup
	for _, norma := range []string{"CPC", "CDC"} {
		wg.Go(func() {
			if texto, err := c.Chamar(t.Context(), "ler_artigo", map[string]any{"norma": norma}); err != nil || texto != norma {
				t.Errorf("pedi %s e recebi %q (%v)", norma, texto, err)
			}
		})
	}
	wg.Wait()
}

// O servidor encerra a sessão parada há 30 min e responde 404: as consultas reabrem e repetem, e ninguém fica sem a lei.
func TestChamar_SessaoEncerradaReabreERepete(t *testing.T) {
	var (
		mu       sync.Mutex
		abertas  int
		valida   string
		chamadas int
	)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct{ Method string }
		_ = json.NewDecoder(r.Body).Decode(&p)
		mu.Lock()
		defer mu.Unlock()
		if p.Method == "initialize" {
			abertas++
			valida = fmt.Sprintf("s%d", abertas)
			w.Header().Set("Mcp-Session-Id", valida)
		} else if r.Header.Get("Mcp-Session-Id") != valida {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if p.Method == "tools/call" {
			chamadas++
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"art. 300"}]}}`))
	}))
	t.Cleanup(s.Close)
	c := Novo(s.URL, s.Client())
	for _, vez := range []string{"primeira", "depois de encerrada"} {
		if texto, err := c.Chamar(t.Context(), "ler_artigo", nil); err != nil || texto != "art. 300" {
			t.Fatalf("%s: %q (%v)", vez, texto, err)
		}
		mu.Lock()
		valida = "encerrada"
		mu.Unlock()
	}
	if abertas != 2 || chamadas != 2 {
		t.Errorf("abriu %d sessões e rodou %d vezes, quero 2 e 2", abertas, chamadas)
	}
}

// Servidor que só responde 404 não pode virar repetição sem fim.
func TestChamar_404SempreDesiste(t *testing.T) {
	var chamadas int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct{ Method string }
		_ = json.NewDecoder(r.Body).Decode(&p)
		if p.Method == "tools/call" {
			chamadas++
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Mcp-Session-Id", "s1")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
	}))
	t.Cleanup(s.Close)
	if _, err := Novo(s.URL, s.Client()).Chamar(t.Context(), "ler_artigo", nil); err == nil || chamadas != 2 {
		t.Errorf("err = %v, chamadas = %d, quero erro depois de 2", err, chamadas)
	}
}
