package chat

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testememoria"
)

// enviarFormulario manda o corpo como veio, sem guardar o arquivo na memória do teste.
func (m mesa) enviarFormulario(t *testing.T, conversa string, corpo io.Reader, tipo string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/chat/conversas/"+conversa+"/mensagens/anexo", corpo)
	r.Header.Set("Content-Type", tipo)
	r.Header.Set("Cookie", sessao.NomeCookie+"=ana")
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	return w
}

// Item 12: o arquivo grande vai aos pedaços para o disco; a memória do envio não acompanha o tamanho dele.
func TestChat_AnexoGrandeNaoEncheAMemoria(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	corpo, tipo := testememoria.Formulario(t, map[string]string{"idCliente": "0190a8a0-0000-7000-8000-0000000000a1"}, "g.pdf",
		testememoria.Arquivo("%PDF-1.4\n", testememoria.Grande))
	var w *httptest.ResponseRecorder
	pico := testememoria.Pico(t, func() { w = m.enviarFormulario(t, conversa, corpo, tipo) })
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"tamanho":125829120`) {
		t.Fatalf("enviar = %d %s", w.Code, w.Body)
	}
	if pico > testememoria.Teto {
		t.Errorf("pico = %d MB, quero até %d MB", pico>>20, testememoria.Teto>>20)
	}
}

// arquivosNoDisco lista o que sobrou na pasta da mídia.
func (m mesa) arquivosNoDisco(t *testing.T) []string {
	t.Helper()
	var nomes []string
	err := filepath.WalkDir(m.dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			nomes = append(nomes, d.Name())
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return nomes
}

// Envio cancelado no meio, campo inválido, arquivo vazio ou acima do limite e transação desfeita não deixam arquivo no
// disco; o repetido também não.
func TestChat_AnexoQueFalhaNaoDeixaArquivo(t *testing.T) {
	m := novaMesa(t)
	conversa := m.grupo(t, "ana", "bia")
	id := func(fim string) map[string]string {
		return map[string]string{"idCliente": "0190a8a0-0000-7000-8000-0000000000" + fim}
	}
	pdf := func(n int64) io.Reader { return testememoria.Arquivo("%PDF-1.4\n", n) }
	cortado := io.MultiReader(pdf(1<<20), iotest.ErrReader(errors.New("a pessoa cancelou")))
	respondeOutra := id("b5")
	respondeOutra["respostaAId"] = "0190a8a0-0000-7000-8000-00000000ffff"
	casos := []struct {
		nome     string
		campos   map[string]string
		conteudo io.Reader
		status   int
	}{
		{"cancelado", id("b1"), cortado, http.StatusBadRequest},
		{"idCliente inválido", map[string]string{"idCliente": "x"}, pdf(1 << 20), http.StatusBadRequest},
		{"vazio", id("b3"), strings.NewReader(""), http.StatusUnprocessableEntity},
		{"acima de 200 MB", id("b4"), pdf(anexoMaximo + 1), http.StatusRequestEntityTooLarge},
		{"transação desfeita", respondeOutra, pdf(1 << 20), http.StatusUnprocessableEntity},
	}
	for _, c := range casos {
		corpo, tipo := testememoria.Formulario(t, c.campos, "a.pdf", c.conteudo)
		if w := m.enviarFormulario(t, conversa, corpo, tipo); w.Code != c.status {
			t.Errorf("%s = %d %s, quero %d", c.nome, w.Code, w.Body, c.status)
		}
		if sobrou := m.arquivosNoDisco(t); len(sobrou) != 0 {
			t.Errorf("%s deixou %v", c.nome, sobrou)
		}
	}
	for range 2 { // o segundo é repetição do mesmo idCliente
		corpo, tipo := testememoria.Formulario(t, id("b6"), "a.pdf", pdf(1<<20))
		m.enviarFormulario(t, conversa, corpo, tipo)
	}
	if ficou := m.arquivosNoDisco(t); len(ficou) != 1 || strings.HasPrefix(ficou[0], ".parcial-") {
		t.Errorf("depois de enviar e repetir ficou %v, quero só o anexo", ficou)
	}
}
