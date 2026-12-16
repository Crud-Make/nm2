package datajud

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTribunal(t *testing.T) {
	casos := map[string]string{
		"0000001-02.2023.8.26.0100": "tjsp", "0000001-02.2023.8.07.0001": "tjdft",
		"0000001-02.2023.4.01.3400": "trf1", "0000001-02.2023.5.02.0001": "trt2", "0000001-02.2023.5.00.0000": "tst",
	}
	for n, quer := range casos {
		d, _ := Digitos(n)
		if got, err := Tribunal(d); err != nil || got != quer {
			t.Errorf("%s = %q, %v; quer %q", n, got, err, quer)
		}
	}
	if _, err := Digitos("123"); !errors.Is(err, ErrNumeroInvalido) {
		t.Error("número curto aceito")
	}
}

func TestConsultar(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/api_publica_tjsp/_search" || r.Header.Get("Authorization") != "APIKey k" || !strings.Contains(string(b), "00000010220238260100") {
			http.Error(w, "x", 400)
			return
		}
		_, _ = io.WriteString(w, `{"hits":{"hits":[{"_source":{"numeroProcesso":"00000010220238260100","classe":{"nome":"Procedimento Comum"},
		"orgaoJulgador":{"nome":"1a Vara"},"assuntos":[{"nome":"Dano Moral"}],
		"movimentos":[{"nome":"Distribuição","dataHora":"2023-01-01T10:00:00"},{"nome":"Sentença","dataHora":"2024-05-01T10:00:00"}]}}]}}`)
	}))
	defer srv.Close()
	p, err := Novo(srv.URL, "k").Consultar(t.Context(), "0000001-02.2023.8.26.0100", 1)
	if err != nil || p.Classe != "Procedimento Comum" || len(p.Movimentacoes) != 1 || p.Movimentacoes[0].Nome != "Sentença" {
		t.Fatalf("%+v %v", p, err)
	}
	if _, err := Novo(srv.URL, "").Consultar(t.Context(), "0000001-02.2023.8.26.0100", 1); !errors.Is(err, ErrSemChave) {
		t.Error("sem chave passou")
	}
	if _, err := Novo(srv.URL, "errada").Consultar(t.Context(), "0000001-02.2023.8.26.0100", 1); err == nil {
		t.Error("status 400 virou sucesso")
	}
}
