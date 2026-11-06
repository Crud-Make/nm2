package minutas

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// cp1252 são os bytes 0x80–0x9F do Windows-1252 (aspas curvas, travessão, reticências); o resto é igual ao Latin-1.
var cp1252 = [32]rune{
	'€', 0x81, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0x8D, 'Ž', 0x8F,
	0x90, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0x9D, 'ž', 'Ÿ',
}

// paraUTF8: página que não é UTF-8 válido é lida como Windows-1252, comum nos sites brasileiros antigos.
func paraUTF8(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	var s strings.Builder
	for _, c := range b {
		if c >= 0x80 && c <= 0x9F {
			s.WriteRune(cp1252[c-0x80])
			continue
		}
		s.WriteRune(rune(c))
	}
	return s.String()
}

// arrumarTexto junta os espaços de cada linha, troca caractere de controle por espaço e tira as linhas vazias.
func arrumarTexto(texto string) string {
	var linhas []string
	for linha := range strings.SplitSeq(texto, "\n") {
		linha = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, linha)
		if l := strings.Join(strings.Fields(linha), " "); l != "" {
			linhas = append(linhas, l)
		}
	}
	return strings.Join(linhas, "\n")
}

// minusculasASCII mantém o tamanho em bytes (o strings.ToLower pode mudar o de runas fora do ASCII).
func minusculasASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// temControle: título com NUL ou caractere de controle não é aceito (o Postgres nem guarda o NUL).
func temControle(s string) bool {
	return strings.ContainsFunc(s, unicode.IsControl)
}
