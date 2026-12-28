package conhecimento

import (
	"bytes"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testememoria"
)

// ensinar manda o formulário da tela de ensinar como o admin do escritório A, sem guardar o arquivo na memória do teste.
func (b base) ensinar(t *testing.T, campos map[string]string, conteudo io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	corpo, tipo := testememoria.Formulario(t, campos, "a.pdf", conteudo)
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/conhecimento/fontes/arquivo", corpo)
	r.Header.Set("Content-Type", tipo)
	r.Header.Set("Cookie", sessao.NomeCookie+"=adm")
	w := httptest.NewRecorder()
	servidor.New(nil, "teste", b.s.Rotas(sessoesFalsas{"adm": b.a})...).ServeHTTP(w, r)
	return w
}

// Spec 022: o arquivo grande vai aos pedaços para o disco; a memória do envio não acompanha o tamanho dele.
func TestEnviar_ArquivoGrandeNaoEncheAMemoria(t *testing.T) {
	b := novaBase(t)
	var w *httptest.ResponseRecorder
	pico := testememoria.Pico(t, func() {
		w = b.ensinar(t, map[string]string{"nome": "Grande"}, testememoria.Arquivo("%PDF-1.4\n", testememoria.Grande))
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("enviar = %d %s", w.Code, w.Body)
	}
	if pico > testememoria.Teto {
		t.Errorf("pico = %d MB, quero até %d MB", pico>>20, testememoria.Teto>>20)
	}
}

// Formulário recusado, arquivo vazio e envio repetido não deixam arquivo no disco; o nome já usado reaproveita a fonte.
func TestEnviar_QueFalhaNaoDeixaArquivo(t *testing.T) {
	b := novaBase(t)
	noDisco := func() (nomes []string) {
		t.Helper()
		err := fs.WalkDir(b.s.arquivos.raiz.FS(), ".", func(_ string, d fs.DirEntry, err error) error {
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
	pdf := func(n int64) io.Reader { return testememoria.Arquivo("%PDF-1.4\n", n) }
	casos := []struct {
		caso     string
		campos   map[string]string
		conteudo io.Reader
		status   int
	}{
		{"sem nome", nil, pdf(1 << 20), http.StatusUnprocessableEntity},
		{"área inválida", map[string]string{"nome": "A", "areas": "nenhuma"}, pdf(1 << 20), http.StatusBadRequest},
		{"só espaço", map[string]string{"nome": "A"}, bytes.NewReader([]byte(" \n\t\u00a0 ")), http.StatusUnprocessableEntity},
		{"acima de 200 MB", map[string]string{"nome": "A"}, pdf(arquivoMaximo + 1), http.StatusRequestEntityTooLarge},
	}
	for _, c := range casos {
		if w := b.ensinar(t, c.campos, c.conteudo); w.Code != c.status {
			t.Errorf("%s = %d %s, quero %d", c.caso, w.Code, w.Body, c.status)
		}
		if s := noDisco(); len(s) != 0 {
			t.Errorf("%s deixou %v", c.caso, s)
		}
	}
	for range 2 {
		if w := b.ensinar(t, map[string]string{"nome": "A"}, pdf(1<<20)); w.Code != http.StatusCreated {
			t.Errorf("enviar = %d %s", w.Code, w.Body)
		}
	}
	if s := noDisco(); len(s) != 1 || strings.HasPrefix(s[0], ".parcial-") {
		t.Errorf("depois de enviar e repetir ficou %v, quero só a fonte", s)
	}
}

// A extração lê do disco e recusa pelo tamanho antes de carregar: texto acima de 20 MB e áudio acima de 25 MB.
func TestTrechosDe_ArquivoAcimaDoLimiteFicaSemTexto(t *testing.T) {
	s := servicoComDisco(t)
	s.LigarMidia(leitorQueNaoPodeSerChamado{})
	for _, c := range []struct{ inicio, motivo string }{{"texto", "passa de 20 MB"}, {"ID3", "acima de 25 MB"}} {
		p, err := s.arquivos.receber("0199f000-0000-7000-8000-000000000001", testememoria.Arquivo(c.inicio, 60<<20))
		if err != nil {
			t.Fatal(err)
		}
		f := arquivoGuardado(t, s, []byte("x"))
		if err := s.arquivos.gravar(f.TenantID.String(), f.ID.String(), p); err != nil {
			t.Fatal(err)
		}
		p.Fechar()
		var estado, motivo string
		pico := testememoria.Pico(t, func() { _, estado, motivo, err = s.trechosDe(t.Context(), f) })
		if err != nil || estado != estadoSemTexto || !strings.Contains(motivo, c.motivo) || pico > testememoria.Teto {
			t.Errorf("%s: estado %q motivo %q pico %d MB erro %v", c.inicio, estado, motivo, pico>>20, err)
		}
	}
}

// leitorQueNaoPodeSerChamado quebra o teste se o arquivo recusado chegar ao provedor.
type leitorQueNaoPodeSerChamado struct{ LeitorDeMidia }
