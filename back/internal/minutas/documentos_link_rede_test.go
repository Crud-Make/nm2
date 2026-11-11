package minutas

import (
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Cenário 31 pela rota: redirecionamento demais ou para host interno, porta proibida, 5xx, DNS e prazo dão 422 sem gravar.

func TestDocumentos_LinkRedirecionamentoPortaE5xx422(t *testing.T) {
	bc := novaBancada(t)
	interno := site(t, map[string]http.HandlerFunc{"/": responde("text/html", "<p>segredo</p>")})
	porta := interno.Listener.Addr().String()
	s := site(t, map[string]http.HandlerFunc{
		"/sempre": func(w http.ResponseWriter, r *http.Request) {
			n, _ := strconv.Atoi(r.URL.Query().Get("n"))
			http.Redirect(w, r, fmt.Sprintf("/sempre?n=%d", n+1), http.StatusFound)
		},
		"/vai": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://localhost:"+porta[strings.LastIndex(porta, ":")+1:]+"/", http.StatusFound)
		},
		"/erro": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) },
	})
	u, _ := url.Parse(s.URL)
	publico := netip.MustParseAddrPort(u.Host).Port()
	// Só o primeiro site é "público": o localhost do redirecionamento resolve para um endereço barrado.
	bc.arq.link = novoBaixadorLink(func(_, endereco string, _ syscall.RawConn) error {
		if netip.MustParseAddrPort(endereco).Port() != publico {
			return errIPProibido
		}
		return nil
	})
	casos := map[string]string{
		"/sempre": "o site redireciona demais",
		"/vai":    "o endereço aponta para a rede interna",
		"/erro":   "o site respondeu 503",
	}
	for caminho, detalhe := range casos {
		if st, m := bc.link(t, s.URL+caminho); st != http.StatusUnprocessableEntity || m["detail"] != detalhe {
			t.Errorf("%s: %d %v, quero 422 %q", caminho, st, m, detalhe)
		}
	}
	bc.arq.link = novoBaixadorLink(controlarDiscagem)
	if st, m := bc.link(t, "http://8.8.8.8:8080/"); st != http.StatusUnprocessableEntity || m["detail"] != "use a porta padrão do http ou do https" {
		t.Errorf("porta 8080: %d %v", st, m)
	}
	bc.nadaGravado(t)
}

func TestDocumentos_LinkDNSEPrazo422(t *testing.T) {
	bc := novaBancada(t)
	bc.arq.link = novoBaixadorLink(soLoopback)
	bc.arq.link.prazo = 200 * time.Millisecond
	s := site(t, map[string]http.HandlerFunc{"/lento": func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}})
	if st, m := bc.link(t, s.URL+"/lento"); st != http.StatusUnprocessableEntity || m["detail"] != "o site demorou mais de 15 segundos" {
		t.Errorf("site lento: %d %v", st, m)
	}
	bc.arq.link.prazo = prazoLink
	if st, m := bc.link(t, "http://nao-existe.invalid/"); st != http.StatusUnprocessableEntity || m["title"] != "Link inacessível" {
		t.Errorf("DNS inexistente: %d %v", st, m)
	}
	bc.nadaGravado(t)
}

func TestDocumentos_TextoGrandeESemChave(t *testing.T) {
	bc := novaBancada(t)
	if st, m := bc.colar(t, "Título", strings.Repeat("a", textoMaximo+1)); st != http.StatusUnprocessableEntity || m["title"] != "Texto fora do tamanho" {
		t.Errorf("texto acima de 600 mil: %d %v", st, m)
	}
	if st, m := bc.colar(t, "Peti\x00ção", "conteúdo"); st != http.StatusUnprocessableEntity || m["title"] != "Título inválido" {
		t.Errorf("título com NUL: %d %v", st, m)
	}
	for c, corpo := range map[string]map[string]any{"texto": {"titulo": "x", "texto": "x"}, "link": {"url": "http://exemplo.com/"}} {
		if st, _ := bc.postarJSON(t, "a", c, corpo); st != http.StatusBadRequest {
			t.Errorf("%s sem chaveIdempotencia: %d, quero 400", c, st)
		}
	}
	bc.nadaGravado(t)
}
