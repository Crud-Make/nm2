package trabalhista

import (
	"fmt"
	"math/big"
	"strconv"
	"time"
)

// data lê uma data AAAA-MM-DD; 31/02 e afins são recusados pelo próprio Parse.
func data(campo, s string, obrigatoria bool) (time.Time, error) {
	if s == "" {
		if obrigatoria {
			return time.Time{}, erro(campo, "obrigatório")
		}
		return time.Time{}, nil
	}
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, erro(campo, "data inválida (AAAA-MM-DD)")
	}
	return d, nil
}

// competencia lê AAAA-MM.
func competencia(campo, s string) (string, error) {
	if s == "" {
		return "", erro(campo, "obrigatório")
	}
	if _, err := time.Parse("2006-01", s); err != nil {
		return "", erro(campo, "competência inválida (AAAA-MM)")
	}
	return s, nil
}

// mesDe é a competência AAAA-MM da data.
func mesDe(d time.Time) string { return d.Format("2006-01") }

// meses conta as competências de a até b, as duas inclusive.
func meses(a, b time.Time) int {
	return (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month()) + 1
}

// valor lê um número não negativo; obrigatório vazio é erro, opcional vazio é nil.
func valor(campo string, n numero, obrigatorio bool) (*big.Rat, error) {
	v, ok := n.rat()
	switch {
	case !ok:
		return nil, erro(campo, "número inválido")
	case v == nil && obrigatorio:
		return nil, erro(campo, "obrigatório")
	case v != nil && v.Sign() < 0:
		return nil, erro(campo, "não pode ser negativo")
	}
	return v, nil
}

// positivo lê um valor obrigatório maior que zero.
func positivo(campo string, n numero) (*big.Rat, error) {
	v, err := valor(campo, n, true)
	if err == nil && v.Sign() == 0 {
		return nil, erro(campo, "deve ser maior que zero")
	}
	return v, err
}

// inteiro lê um inteiro não negativo; vazio é 0, ou erro se obrigatório.
func inteiro(campo string, n numero, obrigatorio bool) (int, error) {
	if n == "" {
		if obrigatorio {
			return 0, erro(campo, "obrigatório")
		}
		return 0, nil
	}
	i, err := strconv.Atoi(string(n))
	switch {
	case err != nil:
		return 0, erro(campo, "número inteiro inválido")
	case i < 0:
		return 0, erro(campo, "não pode ser negativo")
	}
	return i, nil
}

// item é a chave de um campo dentro de lista: "lista[i].campo" (motor.ErroDeCampo).
func item(lista string, i int, campo string) string { return fmt.Sprintf("%s[%d].%s", lista, i, campo) }

// verdade lê um booleano com padrão.
func verdade(b *bool, padrao bool) bool {
	if b == nil {
		return padrao
	}
	return *b
}
