package leis

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

// O servidor repete na recusa o que foi consultado, e o erro vai ao log: o texto fica só no Motivo, para o modelo.
func TestChamar_ErroDoServidorNaoLevaOConsultado(t *testing.T) {
	const consultado = "guarda da filha de Fulana Fictícia"
	for nome, resposta := range map[string]string{
		"recusa da ferramenta": `{"jsonrpc":"2.0","id":1,"result":{"isError":true,"content":[{"type":"text","text":"Nada achado para '` + consultado + `'."}]}}`,
		"erro do protocolo":    `{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"consulta='` + consultado + `' inválida"}}`,
	} {
		t.Run(nome, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var p struct{ Method string }
				if _ = json.NewDecoder(r.Body).Decode(&p); p.Method == "tools/call" {
					_, _ = w.Write([]byte(resposta))
					return
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
			}))
			t.Cleanup(s.Close)
			_, err := Novo(s.URL, s.Client()).Chamar(t.Context(), "buscar_texto", map[string]any{"consulta": consultado})
			if err == nil || strings.Contains(fmt.Sprintf("%+v", err), "Fulana") {
				t.Fatalf("erro = %v; quero o tipo ou o código, sem o que foi consultado", err)
			}
			var recusa Recusa
			if errors.As(err, &recusa) != errors.Is(err, ErrFerramenta) || nome == "recusa da ferramenta" && !strings.Contains(recusa.Motivo, consultado) {
				t.Errorf("motivo = %q; o modelo precisa dele para se corrigir", recusa.Motivo)
			}
			if nome == "erro do protocolo" && !strings.Contains(err.Error(), "-32602") {
				t.Errorf("erro = %v, sem o código", err)
			}
		})
	}
}
