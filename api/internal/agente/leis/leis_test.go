package leis

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mcp "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
)

// servidor MCP falso: initialize devolve sessão; tools/call responde por SSE e confere a sessão.
func falso(t *testing.T, chamadas *[]string) *mcp.Cliente {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m struct {
			Method string
			Params struct {
				Name      string
				Arguments map[string]any
			}
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		switch m.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "s1")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
		case "tools/call":
			if r.Header.Get("Mcp-Session-Id") != "s1" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			*chamadas = append(*chamadas, m.Params.Name+":"+m.Params.Arguments["norma"].(string)+":"+m.Params.Arguments["artigo"].(string))
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"content\":[{\"type\":\"text\",\"text\":\"Art. 482 ... fonte https://normas.leg.br/x\"}]}}\n\n"))
		default:
			w.WriteHeader(http.StatusAccepted)
		}
	}))
	t.Cleanup(s.Close)
	return mcp.Novo(s.URL, s.Client())
}

func TestTrechosLeArtigoCitado(t *testing.T) {
	var chamadas []string
	ts, err := Trechos(t.Context(), falso(t, &chamadas), "o que diz o art. 482 da CLT?")
	if err != nil || len(ts) != 1 || !strings.Contains(ts[0], "normas.leg.br") || !strings.Contains(ts[0], AvisoVigencia) {
		t.Fatalf("trechos = %v, %v", ts, err)
	}
	if len(chamadas) != 1 || chamadas[0] != "ler_artigo:CLT:482" {
		t.Fatalf("chamadas = %v", chamadas)
	}
}

func TestTrechosSemLeiOuDesligado(t *testing.T) {
	var chamadas []string
	if ts, _ := Trechos(t.Context(), falso(t, &chamadas), "quem cuida do cliente João?"); ts != nil || len(chamadas) != 0 {
		t.Fatalf("pergunta sem lei foi ao leis-mcp: %v", chamadas)
	}
	if ts, err := Trechos(t.Context(), mcp.Novo("", nil), "art. 1 da CLT"); ts != nil || err != nil {
		t.Fatal("desligado deveria devolver nada")
	}
}
