package registros

import (
	"slices"
	"strings"
	"unicode"
)

// campoVazioDito: a frase de campo vazio com o ID e o campo que o modelo disse, quando o ID veio do módulo e o campo é
// do ClickUp (P0.4: "a tarefa c04 não tem prazo preenchido"); senão "a tarefa pedida não tem o dado pedido". O ID é o
// devolvido, não o do texto: ecoado não ecoa dígito, mas o ID que o módulo devolveu não é valor da pergunta.
func campoVazioDito(n string, c *colhido) string {
	m := reNaoPreenchido.FindStringSubmatch(n)
	if m == nil || c.itemDe(m[1]) == nil || chavesDoCampo(m[2]) == nil {
		return FraseCampoVazio(idUnico(c), "")
	}
	id := idDevolvido(m[1], c)
	if id == "" || !ecoavel(strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return 'x'
		}
		return r
	}, id)) {
		return FraseCampoVazio("", ecoado(m[2], ""))
	}
	return PrefixoSemInformacao + "a tarefa " + id + " não tem " + ecoado(m[2], "o dado pedido") + " preenchido no registro."
}

// idDevolvido: o ID como o módulo o devolveu, pelo normalizado; "" se não veio.
func idDevolvido(n string, c *colhido) string {
	for _, f := range c.fontes {
		if i := slices.IndexFunc(f.itens, func(id string) bool { return normalizar(id) == n }); i >= 0 {
			return f.itens[i]
		}
	}
	return ""
}
