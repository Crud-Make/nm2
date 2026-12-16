package jurisprudencia

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	mcp "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
)

// servidor MCP falso do mcp-brasil: guarda o nome da ferramenta chamada.
func falso(t *testing.T, chamadas *[]string) *mcp.Cliente {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m struct {
			Method string
			Params struct{ Name string }
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		switch m.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "s1")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
		case "tools/call":
			*chamadas = append(*chamadas, m.Params.Name)
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"REsp 1 - ementa"}]}}`))
		default:
			w.WriteHeader(http.StatusAccepted)
		}
	}))
	t.Cleanup(s.Close)
	return mcp.Novo(s.URL, s.Client())
}

func TestTrechosPedePrecedente(t *testing.T) {
	var ch []string
	ts, err := Trechos(t.Context(), falso(t, &ch), "qual o entendimento do TST sobre horas in itinere?")
	if err != nil || len(ts) != 1 || len(ch) != 1 || ch[0] != "jurisprudencia_buscar_jurisprudencia_tst" {
		t.Fatalf("ts=%v err=%v ch=%v", ts, err, ch)
	}
	if ts, _ := Trechos(t.Context(), falso(t, &ch), "quem cuida do cliente João?"); ts != nil || len(ch) != 1 {
		t.Fatalf("pergunta sem precedente foi ao servidor: %v", ch)
	}
}

func TestNoServidor(t *testing.T) {
	a := map[string]any{"tribunal": "stj", "query": "x"}
	if n, ok := noServidor("buscar_jurisprudencia", a); !ok || n != "jurisprudencia_buscar_jurisprudencia_stj" || a["tribunal"] != nil {
		t.Fatalf("n=%s a=%v", n, a)
	}
	if _, ok := noServidor("buscar_jurisprudencia", map[string]any{"tribunal": "trf1"}); ok {
		t.Fatal("tribunal fora da lista passou")
	}
	if n, _ := noServidor("buscar_sumulas", map[string]any{}); n != "jurisprudencia_buscar_sumulas" {
		t.Fatal(n)
	}
}
