package minutas

import (
	"html"
	"strings"
)

// paginaLida é o que sai da página: o <title> e o texto principal.
type paginaLida struct {
	titulo string
	texto  string
}

// ignorados não entram no texto: menu, cabeçalho, rodapé e formulário são da página, não do documento.
var ignorados = map[string]bool{"script": true, "style": true, "nav": true, "header": true, "footer": true,
	"aside": true, "form": true, "head": true, "noscript": true, "template": true, "svg": true}

// blocos quebram a linha no texto, para os parágrafos não se colarem.
var blocos = map[string]bool{"p": true, "div": true, "br": true, "li": true, "tr": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "section": true, "blockquote": true, "pre": true, "table": true,
	"main": true, "article": true, "body": true}

// leitorHTML varre as tags sem exigir HTML bem formado: tag sobrando ou faltando não corta o texto.
// Junta o texto da página inteira e, à parte, o de <main>/<article>, que vence quando existe.
type leitorHTML struct {
	abertos     map[string]int // ignorados e principais abertos, por nome; fechamento sem abertura não conta
	ignorando   int
	principal   int
	noTitulo    bool
	tituloFeito bool
	titulo      strings.Builder
	corpo       strings.Builder
	destaque    strings.Builder
}

// lerPaginaHTML lê a página inteira, as entidades pelo html.UnescapeString da stdlib.
func lerPaginaHTML(corpo []byte) paginaLida {
	s := paraUTF8(corpo)
	l := &leitorHTML{abertos: map[string]int{}}
	for s != "" {
		i := strings.IndexByte(s, '<')
		if i < 0 {
			l.escrever(s)
			break
		}
		l.escrever(s[:i])
		s = l.tag(s[i:])
	}
	texto := l.destaque.String()
	if strings.TrimSpace(texto) == "" {
		texto = l.corpo.String()
	}
	return paginaLida{titulo: strings.Join(strings.Fields(l.titulo.String()), " "), texto: arrumarTexto(texto)}
}

// tag consome a tag (ou comentário) no começo de s e devolve o resto; "<" que não abre tag é texto.
func (l *leitorHTML) tag(s string) string {
	switch {
	case strings.HasPrefix(s, "<!--"):
		return depoisDe(s[4:], "-->")
	case strings.HasPrefix(s, "<!") || strings.HasPrefix(s, "<?"):
		return depoisDe(s, ">")
	}
	inicio := 1
	fecha := strings.HasPrefix(s, "</")
	if fecha {
		inicio = 2
	}
	nome := nomeDaTag(s[inicio:])
	if nome == "" {
		l.escrever("<")
		return s[1:]
	}
	resto := fimDaTag(s[inicio+len(nome):])
	nome = strings.ToLower(nome)
	switch {
	case fecha:
		l.fechar(nome)
	case nome == "script" || nome == "style":
		return depoisDoFechamento(resto, nome) // conteúdo bruto: o "<" do JavaScript não é tag
	default:
		l.abrir(nome)
	}
	return resto
}

func (l *leitorHTML) abrir(nome string) {
	switch {
	case nome == "title":
		l.noTitulo = l.abertos["svg"] == 0 && !l.tituloFeito
	case nome == "body":
		l.fimDoTitulo()
		l.ignorando -= l.abertos["head"]
		l.abertos["head"] = 0
	case ignorados[nome]:
		l.abertos[nome]++
		l.ignorando++
	case nome == "main" || nome == "article":
		l.abertos[nome]++
		l.principal++
	}
	if blocos[nome] {
		l.escrever("\n")
	}
}

func (l *leitorHTML) fechar(nome string) {
	if nome == "title" || nome == "head" {
		l.fimDoTitulo()
	}
	if l.abertos[nome] > 0 {
		l.abertos[nome]--
		if ignorados[nome] {
			l.ignorando--
		} else {
			l.principal--
		}
	}
	if blocos[nome] {
		l.escrever("\n")
	}
}

// fimDoTitulo: o título é o primeiro <title> com texto; o que vem depois é corpo ou é ignorado.
func (l *leitorHTML) fimDoTitulo() {
	l.noTitulo = false
	l.tituloFeito = strings.TrimSpace(l.titulo.String()) != ""
}

func (l *leitorHTML) escrever(s string) {
	s = html.UnescapeString(s)
	if l.noTitulo {
		l.titulo.WriteString(s)
		return
	}
	if l.ignorando > 0 {
		return
	}
	l.corpo.WriteString(s)
	if l.principal > 0 {
		l.destaque.WriteString(s)
	}
}

// nomeDaTag lê o nome inteiro (letra e depois letra, dígito, "-", ":" ou "_"): <styled-x> não é <style>.
func nomeDaTag(s string) string {
	i := 0
	for i < len(s) && (letraASCII(s[i]) || (i > 0 && (s[i] >= '0' && s[i] <= '9' || strings.IndexByte("-:_", s[i]) >= 0))) {
		i++
	}
	return s[:i]
}

func letraASCII(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

// fimDaTag pula os atributos até o ">", respeitando aspas só logo depois do "=" (como o navegador).
func fimDaTag(s string) string {
	var aspas, anterior byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case aspas != 0:
			if c == aspas {
				aspas = 0
			}
		case (c == '"' || c == '\'') && anterior == '=':
			aspas = c
		case c == '>':
			return s[i+1:]
		}
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			anterior = c
		}
	}
	return ""
}

// depoisDe devolve o que vem depois de fim; sem fim, a página acabou.
func depoisDe(s, fim string) string {
	if i := strings.Index(s, fim); i >= 0 {
		return s[i+len(fim):]
	}
	return ""
}

// depoisDoFechamento acha o </nome> (maiúscula ou minúscula, com o nome inteiro) e devolve o resto depois do ">".
func depoisDoFechamento(s, nome string) string {
	baixo := minusculasASCII(s)
	for i := 0; ; {
		j := strings.Index(baixo[i:], "</"+nome)
		if j < 0 {
			return ""
		}
		fim := i + j + 2 + len(nome)
		if fim >= len(s) || nomeDaTag("a"+s[fim:fim+1]) == "a" {
			return fimDaTag(s[fim:])
		}
		i = fim
	}
}
