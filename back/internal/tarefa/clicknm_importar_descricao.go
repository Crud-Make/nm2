package tarefa

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Markdown do ClickUp (markdown_description) para a descrição em blocos da 055-B: um bloco por parágrafo, título,
// item de lista, citação e trecho de código; o que passa dos limites é cortado e a importação avisa no relatório.

var (
	marcaTitulo   = regexp.MustCompile(`^#{1,6}\s+`)
	marcaLista    = regexp.MustCompile(`^\s*[-*+]\s+`)
	marcaNumerada = regexp.MustCompile(`^\s*\d+[.)]\s+`)
	marcaCitacao  = regexp.MustCompile(`^>\s?`)
)

// montadorBlocos junta os blocos dentro dos limites; cortada diz que algo ficou de fora.
type montadorBlocos struct {
	blocos  []BlocoDescricao
	total   int
	cortada bool
}

// descricaoDoMarkdown converte o markdown; vazio devolve nil (a tarefa fica sem descrição rica).
func descricaoDoMarkdown(md string) (d *DescricaoRica, cortada bool) {
	m := &montadorBlocos{}
	var paragrafo, codigo []string
	emCodigo := false
	for linha := range strings.SplitSeq(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(linha), "```") {
			if emCodigo {
				m.por("codigo", strings.Join(codigo, "\n"))
				codigo = nil
			} else {
				m.por("paragrafo", strings.Join(paragrafo, "\n"))
				paragrafo = nil
			}
			emCodigo = !emCodigo
			continue
		}
		if emCodigo {
			codigo = append(codigo, linha)
			continue
		}
		tipo, texto := tipoDaLinha(linha)
		if tipo == "paragrafo" && texto != "" {
			paragrafo = append(paragrafo, texto)
			continue
		}
		m.por("paragrafo", strings.Join(paragrafo, "\n"))
		paragrafo = nil
		m.por(tipo, texto)
	}
	m.por("codigo", strings.Join(codigo, "\n"))
	m.por("paragrafo", strings.Join(paragrafo, "\n"))
	if len(m.blocos) == 0 {
		return nil, m.cortada
	}
	return &DescricaoRica{Blocos: m.blocos}, m.cortada
}

// tipoDaLinha reconhece a marca do começo da linha; linha em branco volta como parágrafo vazio.
func tipoDaLinha(linha string) (string, string) {
	t := strings.TrimRight(linha, " \t")
	marcas := []struct {
		re   *regexp.Regexp
		tipo string
	}{{marcaTitulo, "titulo"}, {marcaLista, "lista"}, {marcaNumerada, "lista_numerada"}, {marcaCitacao, "citacao"}}
	for _, mc := range marcas {
		if loc := mc.re.FindStringIndex(t); loc != nil {
			return mc.tipo, strings.TrimSpace(t[loc[1]:])
		}
	}
	return "paragrafo", strings.TrimSpace(t)
}

// por acrescenta o bloco se o texto não é vazio e cabe: até 500 blocos, 10 mil por bloco e 100 mil no total.
func (m *montadorBlocos) por(tipo, texto string) {
	texto = strings.ReplaceAll(texto, "\x00", "")
	if strings.TrimSpace(texto) == "" {
		return
	}
	if len(m.blocos) == maxBlocos {
		m.cortada = true
		return
	}
	texto, cortouBloco := cortarRunas(texto, min(maxTextoBloco, maxTextoTotal-m.total))
	m.cortada = m.cortada || cortouBloco
	if texto == "" {
		return
	}
	m.total += utf8.RuneCountInString(texto)
	m.blocos = append(m.blocos, BlocoDescricao{ID: "b" + strconv.Itoa(len(m.blocos)+1), Tipo: tipo, Texto: texto})
}

// cortarRunas corta o texto em maximo caracteres; diz se cortou.
func cortarRunas(s string, maximo int) (string, bool) {
	if utf8.RuneCountInString(s) <= maximo {
		return s, false
	}
	return string([]rune(s)[:max(maximo, 0)]), true
}
