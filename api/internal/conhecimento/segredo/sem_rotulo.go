package segredo

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// comSimbolo e nomeENumero são a senha reconhecível em qualquer lugar: "Abc#12x", "Abc2030@" e "nome@123".
	comSimbolo  = regexp.MustCompile(`^[\pL\d]+[@#$!][\pL\d@#$!]*$`)
	nomeENumero = regexp.MustCompile(`^\pL+@\d{3,}$`)
	// aoLadoDoLogin acha o que vem logo depois do sistema ou do CPF: "Meu INSS: abc2030", "000.000.000-00 / abc2030".
	aoLadoDoLogin = regexp.MustCompile(`(?i)(\b(?:meu[ \t]+inss|gov\.?br)[ \t]*[:=–-][ \t]*|\b\d{3}\.\d{3}\.\d{3}-\d{2}[ \t]*(?:[/|–-]|\n)?[ \t]*)([^\s\[\\"]+)`)
	// sozinha é a linha de um comentário que só tem uma palavra, com letras e três números ou mais ("fulano123").
	sozinha = regexp.MustCompile(`^([ \t>*_-]*)\pL*\p{Ll}\pL*\d{3,}(\.?\s*)$`)
	// blocoDeTexto abre o corpo de cada comentário no export do ClickUp; a cerca sem nome fecha.
	blocoDeTexto = regexp.MustCompile("^\\s*```\\w")
)

// trocarDoLogin troca a senha escrita sem rótulo ao lado do login; "nb1234567" e "RG1234567" são documentos, não senhas.
func trocarDoLogin(texto string) string {
	return aoLadoDoLogin.ReplaceAllStringFunc(texto, func(achado string) string {
		m := aoLadoDoLogin.FindStringSubmatch(achado)
		p := strings.Trim(m[2], pontas)
		if utf8.RuneCountInString(p) < 6 || !strings.ContainsAny(p, digitos) || !strings.ContainsFunc(p, unicode.IsLower) ||
			conhecida(p) || !palavraDeSenha.MatchString(p) || numerado.MatchString(strings.TrimRight(p, digitos)) {
			return achado
		}
		return m[1] + strings.Replace(m[2], p, Marca, 1)
	})
}

// forte reconhece a senha sem rótulo: maiúscula, minúscula, número e um símbolo, ou "nome@123".
func forte(p string) bool {
	if !strings.ContainsAny(p, "@#$!") || conhecida(p) {
		return false
	}
	return nomeENumero.MatchString(p) || utf8.RuneCountInString(p) >= 6 && comSimbolo.MatchString(p) && strings.ContainsAny(p, digitos) &&
		strings.ContainsFunc(p, unicode.IsUpper) && strings.ContainsFunc(p, unicode.IsLower)
}
