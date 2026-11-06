package minutas

import (
	"errors"
	"net/netip"
	"strings"
	"testing"
)

func TestLerPaginaHTML_PrincipalSemMenuNemScript(t *testing.T) {
	html := `<!DOCTYPE html><html><head><title> Decisão  do TJ </title><style>p{color:red}</style>
<script>if (a < b && c > d) { document.write("<p>falso</p>") }</script></head>
<body><header>Topo do site</header><nav><ul><li>Início</li></ul></nav>
<main><h1>Acórdão</h1><p>O recurso foi&nbsp;provido.<br>Custas pelo réu.</p></main>
<aside>Veja também</aside><form>Busca</form><footer>Rodapé</footer></body></html>`
	p := lerPaginaHTML([]byte(html))
	if p.titulo != "Decisão do TJ" {
		t.Errorf("título: %q", p.titulo)
	}
	if p.texto != "Acórdão\nO recurso foi provido.\nCustas pelo réu." {
		t.Errorf("texto: %q", p.texto)
	}
}

func TestLerPaginaHTML_SemMainUsaOBody(t *testing.T) {
	p := lerPaginaHTML([]byte(`<html><body><nav>Menu</nav><div>Primeiro<div>Segundo</div></div><p>Terceiro</body></html>`))
	if p.texto != "Primeiro\nSegundo\nTerceiro" {
		t.Errorf("texto: %q", p.texto)
	}
}

func TestLerPaginaHTML_ArticleELatin1(t *testing.T) {
	p := lerPaginaHTML([]byte("<html><body><p>fora</p><article>A\xe7\xe3o de cobran\xe7a</article></body></html>"))
	if p.texto != "Ação de cobrança" {
		t.Errorf("texto: %q", p.texto)
	}
}

func TestLerPaginaHTML_SoMenuFicaVazio(t *testing.T) {
	if p := lerPaginaHTML([]byte(`<html><body><nav>Menu</nav><script>x()</script></body></html>`)); p.texto != "" {
		t.Errorf("quero vazio: %q", p.texto)
	}
}

func TestIPProibido_MesmaListaDoWebhook(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.0.1", "169.254.169.254", "100.64.0.1",
		"0.0.0.0", "::1", "fd00::1", "fe80::1", "::ffff:127.0.0.1", "2002::1"} {
		if !ipProibido(netip.MustParseAddr(ip)) {
			t.Errorf("%s deveria ser proibido", ip)
		}
	}
	if ipProibido(netip.MustParseAddr("8.8.8.8")) {
		t.Error("8.8.8.8 é público")
	}
	if err := controlarDiscagem("tcp", "8.8.8.8:8080", nil); !errors.Is(err, errPortaProibida) {
		t.Errorf("porta 8080: %v", err)
	}
	if err := controlarDiscagem("tcp", "8.8.8.8:443", nil); err != nil {
		t.Errorf("porta 443: %v", err)
	}
}

func TestValidarTextoColado(t *testing.T) {
	casos := []struct {
		titulo, texto string
		erro          error
	}{
		{"Petição", "conteúdo", nil},
		{"Petição", " \n\t ", errTextoVazio},
		{"Petição", "com\x00nulo", errTextoVazio},
		{"   ", "conteúdo", errTextoForaDoTamanho},
		{strings.Repeat("a", 161), "conteúdo", errTextoForaDoTamanho},
		{"Petição", strings.Repeat("é", textoMaximo), nil},
		{"Petição", strings.Repeat("a", textoMaximo+1), errTextoForaDoTamanho},
	}
	for _, c := range casos {
		if _, err := validarTextoColado(c.titulo, c.texto); !errors.Is(err, c.erro) {
			t.Errorf("título %d runas, texto %d bytes: %v, quero %v", len(c.titulo), len(c.texto), err, c.erro)
		}
	}
}
