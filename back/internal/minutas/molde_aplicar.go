package minutas

import (
	"bytes"
	"encoding/xml"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// edicao é um trecho do texto original do parágrafo ([ini, fim)) e o que entra no lugar.
type edicao struct {
	ini, fim int
	novo     string
}

// reXMLSpace acha o xml:space que já existe na tag do w:t, para reescrever em vez de duplicar.
var reXMLSpace = regexp.MustCompile(`xml:space\s*=\s*("[^"]*"|'[^']*')`)

// localizar acha no texto original a primeira ocorrência do trecho que não sobrepõe as já tomadas.
func localizar(texto, trecho string, tomadas []edicao) (int, int, bool) {
	if trecho == "" {
		return 0, 0, false
	}
	for i := 0; i < len(texto); {
		if fim, ok := casar(texto, i, trecho); ok && !sobrepoe(i, fim, tomadas) {
			return i, fim, true
		}
		_, n := utf8.DecodeRuneInString(texto[i:])
		i += n
	}
	return 0, 0, false
}

// casar compara a partir de i sem diferenciar maiúsculas e ignorando ponto, hífen e barra depois de dígito (o CPF
// com ou sem pontuação é o mesmo dado); devolve onde o trecho acaba no texto.
func casar(texto string, i int, trecho string) (int, bool) {
	j, anterior := 0, rune(0)
	for j < len(trecho) {
		rt, nt := utf8.DecodeRuneInString(trecho[j:])
		if i < len(texto) {
			rx, nx := utf8.DecodeRuneInString(texto[i:])
			if unicode.ToLower(rx) == unicode.ToLower(rt) {
				i, j, anterior = i+nx, j+nt, rx
				continue
			}
			if pontuacaoDeNumero(rx, anterior) {
				i += nx
				continue
			}
		}
		if !pontuacaoDeNumero(rt, anterior) {
			return 0, false
		}
		j += nt
	}
	return i, true
}

func pontuacaoDeNumero(r, anterior rune) bool {
	return strings.ContainsRune(".-/", r) && unicode.IsDigit(anterior)
}

func sobrepoe(ini, fim int, tomadas []edicao) bool {
	for _, t := range tomadas {
		if ini < t.fim && t.ini < fim {
			return true
		}
	}
	return false
}

// cruzaSeparador: o trecho pega um w:tab ou w:br, que a troca apagaria.
func (p *paragrafoMolde) cruzaSeparador(ini, fim int) bool {
	pos := 0
	for _, t := range p.ts {
		if t.sep && pos < fim && ini < pos+len(t.texto) {
			return true
		}
		pos += len(t.texto)
	}
	return false
}

// aplicar troca os w:t pelas edições (não sobrepostas, no texto original): o w:t onde a edição começa recebe o texto
// novo com a formatação dele; os seguintes perdem só o pedaço do trecho.
func (p *paragrafoMolde) aplicar(eds []edicao) {
	slices.SortFunc(eds, func(a, b edicao) int { return a.ini - b.ini })
	so := 0
	for _, t := range p.ts {
		eo := so + len(t.texto)
		if !t.sep {
			t.novo, t.mudou = editar(t.texto, so, eds)
		}
		so = eo
	}
}

// editar aplica ao pedaço que começa em so as edições que o tocam.
func editar(texto string, so int, eds []edicao) (string, bool) {
	var b strings.Builder
	eo, cur, mudou := so+len(texto), so, false
	for _, e := range eds {
		if e.fim <= so || e.ini >= eo {
			continue
		}
		b.WriteString(texto[cur-so : max(e.ini, so)-so])
		if e.ini >= so {
			b.WriteString(e.novo)
		}
		cur, mudou = min(e.fim, eo), true
	}
	b.WriteString(texto[cur-so:])
	return b.String(), mudou
}

// textoEditado é o texto original com as edições, para a versão do TipTap.
func textoEditado(texto string, eds []edicao) string {
	s, _ := editar(texto, 0, slices.SortedFunc(slices.Values(eds), func(a, b edicao) int { return a.ini - b.ini }))
	return s
}

// escreverMolde devolve o document.xml com só os w:t trocados reescritos, na ordem dos bytes; o resto, byte a byte.
func escreverMolde(doc []byte, ps []*paragrafoMolde) []byte {
	var ts []*textoW
	for _, p := range ps {
		for _, t := range p.ts {
			if t.mudou {
				ts = append(ts, t)
			}
		}
	}
	slices.SortFunc(ts, func(a, b *textoW) int { return a.ini - b.ini })
	var out bytes.Buffer
	pos := 0
	for _, t := range ts {
		if t.tag < pos || t.fim > len(doc) {
			continue
		}
		out.Write(doc[pos:t.tag])
		out.Write(tagDoTexto(doc[t.tag:t.ini], t))
		_ = xml.EscapeText(&out, []byte(t.novo)) // bytes.Buffer nunca falha ao escrever
		pos = t.fim
	}
	out.Write(doc[pos:])
	return out.Bytes()
}

// tagDoTexto mantém a tag do w:t, salvo quando o texto novo tem espaço na ponta e a tag não o preserva: aí o
// xml:space vira preserve (o Word comeria o espaço e juntaria as palavras).
func tagDoTexto(tag []byte, t *textoW) []byte {
	if t.preserva || strings.TrimSpace(t.novo) == t.novo || !bytes.HasSuffix(tag, []byte(">")) {
		return tag
	}
	if reXMLSpace.Match(tag) {
		return reXMLSpace.ReplaceAll(tag, []byte(`xml:space="preserve"`))
	}
	return append(bytes.Clone(tag[:len(tag)-1]), []byte(` xml:space="preserve">`)...)
}

// preservaEspacos diz se o w:t já tem xml:space="preserve".
func preservaEspacos(e xml.StartElement) bool {
	for _, a := range e.Attr {
		if a.Name.Space == "xml" && a.Name.Local == "space" && a.Value == "preserve" {
			return true
		}
	}
	return false
}
