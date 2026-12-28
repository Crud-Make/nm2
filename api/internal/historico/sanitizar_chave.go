package historico

import (
	"strconv"
	"strings"
)

// nomesSensiveis: chave cujo nome contém um destes tem o valor inteiro trocado (spec 094, Fase 2, revisão de segurança).
var nomesSensiveis = []string{"senha", "password", "pass", "pw", "pin", "token", "secret", "segredo", "api_key", "api-key",
	"apikey", "chave", "key", "credencia", "credential", "2fa", "otp", "auth"}

// chaveSensivel diz se o nome da chave é de credencial; prefere errar para mascarar, o admin libera na revisão.
func chaveSensivel(k string) bool {
	k = strings.ToLower(k)
	for _, n := range nomesSensiveis {
		if strings.Contains(k, n) {
			return true
		}
	}
	return false
}

// nomeSuspeito diz se o próprio nome pode carregar um segredo: mascarável, de alta entropia ou sensível e com mais que
// letras ("senha=Xyz789", "senhaXyz789"). Esse nome não sai cru na cópia, no relatório nem no inventário.
func nomeSuspeito(k string) bool {
	limpo, entropia := mascarar(k)
	return limpo != k || entropia || chaveSensivel(k) && !nomeSimples.MatchString(k)
}

// nomeSeguro é o nome que pode aparecer no relatório.
func nomeSeguro(k string) string {
	if nomeSuspeito(k) {
		return removida
	}
	return k
}

// livre devolve o nome, ou o nome com #n, que ainda não existe no objeto.
func livre(m map[string]any, nome string) string {
	c := nome
	for i := 2; ; i++ {
		if _, ok := m[c]; !ok {
			return c
		}
		c = nome + "#" + strconv.Itoa(i)
	}
}

// idSuspeito: um ID do ClickUp nunca tem espaço nem símbolo; com eles, ou com cara de chave, a linha é recusada.
func idSuspeito(id string) bool {
	limpo, entropia := mascararPadroes(id)
	return !idSeguro.MatchString(id) || entropia || strings.Contains(limpo, removida)
}
