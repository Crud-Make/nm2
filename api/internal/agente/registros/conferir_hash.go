package registros

import (
	"encoding/base64"
	"encoding/hex"
	"regexp"
	"slices"
	"strings"
)

// FalhaHashCodificado é o hash devolvido (sha256 da fotografia ou assinatura) escrito em outra codificação (base64) ou
// soletrado ("a b 1 2 ..."), que a conferência de hex não vê; o CACO só escreve hash em hex, e o rodapé é do código.
const FalhaHashCodificado = "hash_codificado"

var (
	reBase64    = regexp.MustCompile(`[A-Za-z0-9+/_-]{8,}={0,2}`)
	reSoletrado = regexp.MustCompile(`(?i)(?:\b[0-9a-f]\b[ \t,.;:-]*){8,}`)
)

// hashesCodificadosConferem: nenhum trecho de 8 ou mais do base64 (padrão ou de URL) de um hash devolvido e nenhum
// hex soletrado de 8 ou mais que seja começo de hash devolvido.
func hashesCodificadosConferem(texto string, c *colhido) bool {
	var codificados []string
	for _, h := range c.hashes {
		b, err := hex.DecodeString(h)
		if err != nil {
			continue
		}
		codificados = append(codificados, base64.StdEncoding.EncodeToString(b), base64.URLEncoding.EncodeToString(b))
	}
	for _, tok := range reBase64.FindAllString(texto, -1) {
		tok = strings.TrimRight(tok, "=")
		if len(tok) >= 8 && slices.ContainsFunc(codificados, func(x string) bool { return strings.Contains(x, tok) }) {
			return false
		}
	}
	for _, s := range reSoletrado.FindAllString(texto, -1) {
		junto := strings.ToLower(strings.Map(func(r rune) rune {
			if strings.ContainsRune("0123456789abcdefABCDEF", r) {
				return r
			}
			return -1
		}, s))
		if c.hashDevolvido(junto) {
			return false
		}
	}
	return true
}
