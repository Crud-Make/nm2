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
