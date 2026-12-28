package evolution

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testememoria"
)

// evolutionComMidia responde o getBase64FromMediaMessage como a Evolution: a mídia vem depois da legenda e do tamanho.
func evolutionComMidia(t *testing.T, conteudo io.Reader, fim string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"mediaType":"documentMessage","caption":"diz \"base64\":\"x\"","size":{"fileLength":"9"},"base64": "`)
		cod := base64.NewEncoder(base64.StdEncoding, w)
		_, _ = io.Copy(cod, conteudo)
		_ = cod.Close()
		_, _ = io.WriteString(w, fim)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// Spec 068: a mídia do QR code é decodificada enquanto chega; a memória não acompanha o tamanho dela.
func TestBaixar_MidiaGrandeNaoEncheAMemoria(t *testing.T) {
	c := novoCenario(t, evolutionComMidia(t, testememoria.Arquivo("%PDF-1.4\n", testememoria.Grande), `","buffer":null}`))
	var n int64
	pico := testememoria.Pico(t, func() {
		corpo, err := c.m.Baixar(t.Context(), c.tenant, `{"id":"1"}`)
		if err != nil {
			t.Error(err)
			return
		}
		defer corpo.Close() //nolint:errcheck // só leitura
		if n, err = io.Copy(io.Discard, corpo); err != nil {
			t.Error(err)
		}
	})
	if n != testememoria.Grande {
		t.Errorf("baixou %d bytes, quero %d", n, testememoria.Grande)
	}
	if pico > testememoria.Teto {
		t.Errorf("pico = %d MB, quero até %d MB", pico>>20, testememoria.Teto>>20)
	}
}

// Resposta cortada no meio ou sem a mídia é erro: o job tenta de novo, nunca guarda arquivo pela metade.
func TestBaixar_RespostaCortadaDaErro(t *testing.T) {
	c := novoCenario(t, evolutionComMidia(t, testememoria.Arquivo("%PDF-1.4\n", 3000), ""))
	corpo, err := c.m.Baixar(t.Context(), c.tenant, `{"id":"1"}`)
	if err != nil {
		t.Fatal(err)
	}
	defer corpo.Close() //nolint:errcheck // só leitura
	if _, err := io.Copy(io.Discard, corpo); err == nil {
		t.Error("resposta cortada passou como arquivo inteiro")
	}
	if _, err := campoBase64(strings.NewReader(`{"mediaType":"imageMessage"}`)); err == nil {
		t.Error("resposta sem base64 passou")
	}
}
