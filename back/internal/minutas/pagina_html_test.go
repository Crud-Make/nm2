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

func TestLerPaginaHTML_Windows1252(t *testing.T) {
	p := lerPaginaHTML([]byte("<p>\x93Cita\xe7\xe3o\x94 \x96 prazo\x85 \x80 10</p>"))
	if p.texto != "“Citação” – prazo… € 10" {
		t.Errorf("texto: %q", p.texto)
	}
}

func TestLerPaginaHTML_SoMenuFicaVazio(t *testing.T) {
	if p := lerPaginaHTML([]byte(`<html><body><nav>Menu</nav><script>x()</script></body></html>`)); p.texto != "" {
		t.Errorf("quero vazio: %q", p.texto)
	}
}

// Os casos sujos da revisão: HTML real com tag sobrando não corta o texto.
func TestLerPaginaHTML_TagSobrandoNaoCorta(t *testing.T) {
	if p := lerPaginaHTML([]byte(`<p>um</div><p>dois</p></span></p>`)); p.texto != "um\ndois" {
		t.Errorf("texto: %q", p.texto)
	}
}

func TestLerPaginaHTML_NomeDeTagInteiro(t *testing.T) {
	p := lerPaginaHTML([]byte(`<styled-x>visível</styled-x><STYLE type="text/css">a{}</STYLE ><p>depois</p><scripts>sim</scripts>`))
	if p.texto != "visível\ndepois\nsim" {
		t.Errorf("texto: %q", p.texto)
	}
}

func TestLerPaginaHTML_EntidadeNulaNaoZera(t *testing.T) {
	p := lerPaginaHTML([]byte(`<p>a&#0;b &amp; c&nbsp;d &eacute;</p><p>fim</p>`))
	if p.texto != "a\ufffdb & c d é\nfim" {
		t.Errorf("texto: %q", p.texto)
	}
}

func TestLerPaginaHTML_TituloForaDoSvgEFimDoHead(t *testing.T) {
	p := lerPaginaHTML([]byte(`<html><body><svg><title>Ícone</title></svg><main>texto</main></body></html>`))
	if p.titulo != "" || p.texto != "texto" {
		t.Errorf("título do svg virou o da página: %+v", p)
	}
	p = lerPaginaHTML([]byte(`<head><title>Sem fim<body><p>corpo</p><title>outro</title>`))
	if p.titulo != "Sem fim" || p.texto != "corpo\noutro" {
		t.Errorf("título sem fechamento: %+v", p)
	}
	p = lerPaginaHTML([]byte(`<p title='a>b' data-x=it's>atributo</p><!-- <p>comentário</p> --><p>a < b</p>`))
	if p.texto != "atributo\na < b" {
		t.Errorf("atributos e comentário: %q", p.texto)
	}
}

func TestIPProibido_MesmaListaDoWebhook(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.0.1", "169.254.169.254", "100.64.0.1",
		"0.0.0.0", "::1", "::102:304", "100::1", "fd00::1", "fe80::1", "::ffff:127.0.0.1", "2002::1"} {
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
		{"Peti\x00ção", "conteúdo", errTituloInvalido},
		{"Petição\x1b", "conteúdo", errTituloInvalido},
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
