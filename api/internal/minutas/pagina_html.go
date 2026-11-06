package minutas

import (
	"bytes"
	"encoding/xml"
	"strings"
	"unicode/utf8"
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
	"h3": true, "h4": true, "h5": true, "h6": true, "section": true, "blockquote": true, "pre": true, "table": true}

// leitorHTML junta o texto da página inteira e, à parte, o de <main>/<article>, que vence quando existe.
type leitorHTML struct {
	pilha     []string
	ignorando int
	principal int
	noTitulo  bool
	titulo    strings.Builder
	corpo     strings.Builder
	destaque  strings.Builder
}

// lerPaginaHTML usa o leitor de XML da stdlib em modo HTML; página quebrada vale até onde deu para ler.
func lerPaginaHTML(corpo []byte) paginaLida {
	if !utf8.Valid(corpo) {
		corpo = deLatin1(corpo) // página antiga em ISO-8859-1 / Windows-1252, comum nos sites brasileiros
	}
	d := xml.NewDecoder(bytes.NewReader(tirarBrutos(corpo)))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	l := &leitorHTML{}
	for {
		tok, err := d.Token()
		if err != nil {
			break // io.EOF ou HTML que nem o modo tolerante lê: fica o que já saiu
		}
		l.ler(tok)
	}
	texto := l.destaque.String()
	if strings.TrimSpace(texto) == "" {
		texto = l.corpo.String()
	}
	return paginaLida{titulo: strings.Join(strings.Fields(l.titulo.String()), " "), texto: arrumarTexto(texto)}
}

func (l *leitorHTML) ler(tok xml.Token) {
	switch t := tok.(type) {
	case xml.StartElement:
		l.abrir(strings.ToLower(t.Name.Local))
	case xml.EndElement:
		l.fechar(strings.ToLower(t.Name.Local))
	case xml.CharData:
		l.escrever(string(t))
	}
}

func (l *leitorHTML) abrir(nome string) {
	l.pilha = append(l.pilha, nome)
	switch {
	case nome == "title":
		l.noTitulo = true
	case ignorados[nome]:
		l.ignorando++
	case nome == "main" || nome == "article":
		l.principal++
	}
	if blocos[nome] {
		l.escrever("\n")
	}
}

// fechar desempilha até o elemento aberto; fim sem começo é ignorado.
func (l *leitorHTML) fechar(nome string) {
	for i := len(l.pilha) - 1; i >= 0; i-- {
		if l.pilha[i] != nome {
			continue
		}
		for _, n := range l.pilha[i:] {
			l.sair(n)
		}
		l.pilha = l.pilha[:i]
		return
	}
}

func (l *leitorHTML) sair(nome string) {
	switch {
	case nome == "title":
		l.noTitulo = false
	case ignorados[nome]:
		l.ignorando--
	case nome == "main" || nome == "article":
		l.principal--
	}
	if blocos[nome] {
		l.escrever("\n")
	}
}

func (l *leitorHTML) escrever(s string) {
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

// tirarBrutos apaga o conteúdo de <script> e <style> antes do parser: o "<" do JavaScript não é tag.
func tirarBrutos(corpo []byte) []byte {
	for _, tag := range []string{"script", "style"} {
		corpo = tirarBloco(corpo, "<"+tag, "</"+tag+">")
	}
	return corpo
}

func tirarBloco(corpo []byte, abre, fecha string) []byte {
	var saida []byte
	baixo := minusculasASCII(corpo)
	for {
		i := bytes.Index(baixo, []byte(abre))
		if i < 0 {
			return append(saida, corpo...)
		}
		j := bytes.Index(baixo[i:], []byte(fecha))
		saida = append(saida, corpo[:i]...)
		if j < 0 {
			return saida
		}
		corpo, baixo = corpo[i+j+len(fecha):], baixo[i+j+len(fecha):]
	}
}

// minusculasASCII mantém o tamanho em bytes (o bytes.ToLower pode mudar o de runas fora do ASCII).
func minusculasASCII(b []byte) []byte {
	saida := make([]byte, len(b))
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		saida[i] = c
	}
	return saida
}

// deLatin1 converte byte a byte: em Latin-1 cada byte é a runa de mesmo número.
func deLatin1(b []byte) []byte {
	var s strings.Builder
	for _, c := range b {
		s.WriteRune(rune(c))
	}
	return []byte(s.String())
}

// arrumarTexto junta os espaços de cada linha e tira as linhas vazias seguidas.
func arrumarTexto(texto string) string {
	var linhas []string
	for linha := range strings.SplitSeq(texto, "\n") {
		if l := strings.Join(strings.Fields(linha), " "); l != "" {
			linhas = append(linhas, l)
		}
	}
	return strings.Join(linhas, "\n")
}
