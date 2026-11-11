package tarefa

import (
	"errors"
	"strings"
)

// digitosOrdem estão em ordem ASCII: comparar as chaves como texto (collate "C") dá a ordem manual (spec 055).
const digitosOrdem = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// ErrOrdem é chave fora do formato ou par fora de ordem; erro de programação ou dado corrompido.
var ErrOrdem = errors.New("chave de ordem inválida")

// ChaveEntre devolve uma chave estritamente entre antes e depois sem renumerar ninguém (índice fracionário).
// antes vazio = antes de todas; depois vazio = depois de todas.
func ChaveEntre(antes, depois string) (string, error) {
	if !chaveValida(antes) || !chaveValida(depois) || (antes != "" && depois != "" && antes >= depois) {
		return "", ErrOrdem
	}
	if depois == "" && antes != "" {
		return seguinte(antes), nil
	}
	return meio(antes, depois, depois != ""), nil
}

// seguinte sobe o primeiro dígito que ainda não é o último da base: pôr sempre no fim (o caso comum) cresce a chave
// um caractere a cada 61 itens, não a cada 6 como o ponto médio.
func seguinte(a string) string {
	ultimo := digitosOrdem[len(digitosOrdem)-1]
	for i := range len(a) {
		if a[i] != ultimo {
			return a[:i] + string(digitosOrdem[strings.IndexByte(digitosOrdem, a[i])+1])
		}
	}
	return a + meio("", "", false)
}

// meio é o ponto médio de a e b em base 62; sem teto, b vale +infinito.
func meio(a, b string, temTeto bool) string {
	if temTeto {
		n := 0
		for digito(a, n) == b[n] {
			n++
		}
		if n > 0 {
			return b[:n] + meio(resto(a, n), b[n:], true)
		}
	}
	da := 0
	if a != "" {
		da = strings.IndexByte(digitosOrdem, a[0])
	}
	db := len(digitosOrdem)
	if temTeto {
		db = strings.IndexByte(digitosOrdem, b[0])
	}
	if db-da > 1 {
		return string(digitosOrdem[(da+db+1)/2])
	}
	if temTeto && len(b) > 1 {
		return b[:1]
	}
	return string(digitosOrdem[da]) + meio(resto(a, 1), "", false)
}

// digito lê a posição i de a; além do fim vale o zero.
func digito(a string, i int) byte {
	if i < len(a) {
		return a[i]
	}
	return digitosOrdem[0]
}

func resto(a string, n int) string {
	if n >= len(a) {
		return ""
	}
	return a[n:]
}

// chaveValida aceita vazio ou dígitos da base sem zero no fim (o zero no fim não deixaria espaço antes).
func chaveValida(c string) bool {
	if c == "" {
		return true
	}
	for i := range len(c) {
		if strings.IndexByte(digitosOrdem, c[i]) < 0 {
			return false
		}
	}
	return c[len(c)-1] != digitosOrdem[0]
}
