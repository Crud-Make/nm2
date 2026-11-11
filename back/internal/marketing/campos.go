package marketing

import (
	"strings"
	"unicode/utf8"
)

// ErrRegra é a regra de negócio barrada; vira 422 com o título.
type ErrRegra struct{ Titulo string }

func (e *ErrRegra) Error() string { return e.Titulo }

// Campos é o que a equipe escreve no conteúdo (cenário 11); vazio em texto opcional = sem valor.
type Campos struct {
	Titulo, Tema, Canal, Formato, Roteiro, Link, FonteNome string
}

// limite de cada texto, igual aos CHECK da 0078 e ao contrato.
var limites = []struct {
	campo  func(Campos) string
	maximo int
	titulo string
}{
	{func(c Campos) string { return c.Tema }, 200, "Tema deve ter até 200 caracteres"},
	{func(c Campos) string { return c.Roteiro }, 4000, "Roteiro deve ter até 4000 caracteres"},
	{func(c Campos) string { return c.FonteNome }, 120, "Fonte deve ter até 120 caracteres"},
	{func(c Campos) string { return c.Link }, 500, "Link deve ter até 500 caracteres"},
}

// conferir devolve o título do 422 do primeiro campo inválido, ou "" (cenários 11 e 22).
func (c Campos) conferir() string {
	if n := utf8.RuneCountInString(c.Titulo); n < 1 || n > 200 || temNUL(c.Titulo) {
		return "Dê um nome ao conteúdo."
	}
	if !canais[c.Canal] {
		return "Canal inválido"
	}
	if !formatos[c.Formato] {
		return "Formato inválido"
	}
	for _, l := range limites {
		if s := l.campo(c); utf8.RuneCountInString(s) > l.maximo || temNUL(s) {
			return l.titulo
		}
	}
	if c.Link != "" && !strings.HasPrefix(c.Link, "https://") && !strings.HasPrefix(c.Link, "http://") {
		return "Link deve começar com http:// ou https://"
	}
	return ""
}

// aparar tira os espaços das pontas de todo texto.
func (c Campos) aparar() Campos {
	t := strings.TrimSpace
	return Campos{t(c.Titulo), t(c.Tema), c.Canal, c.Formato, t(c.Roteiro), t(c.Link), t(c.FonteNome)}
}

// temNUL acusa o byte 0, que o Postgres recusa em text: vira 422 na borda, não 500.
func temNUL(s string) bool { return strings.IndexByte(s, 0) >= 0 }
