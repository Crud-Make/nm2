package controladoria

import "strings"

// NormalizarDocumento devolve só os dígitos do CPF (11) ou CNPJ (14) com os verificadores conferidos (spec 031, cenário 44).
func NormalizarDocumento(s string) (string, bool) {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.' || r == '-' || r == '/' || r == ' ':
		default:
			return "", false
		}
	}
	d := b.String()
	if repetido(d) {
		return "", false
	}
	ok := false
	switch len(d) {
	case 11:
		ok = verificadorConfere(d, 9, pesosCPF) && verificadorConfere(d, 10, pesosCPF)
	case 14:
		ok = verificadorConfere(d, 12, pesosCNPJ) && verificadorConfere(d, 13, pesosCNPJ)
	}
	if !ok {
		return "", false
	}
	return d, true
}

var (
	pesosCPF  = []int{11, 10, 9, 8, 7, 6, 5, 4, 3, 2}
	pesosCNPJ = []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
)

// verificadorConfere calcula o dígito da posição pos (módulo 11) com os últimos pos pesos.
func verificadorConfere(d string, pos int, pesos []int) bool {
	pesos = pesos[len(pesos)-pos:]
	soma := 0
	for i := range pos {
		soma += int(d[i]-'0') * pesos[i]
	}
	dv := 11 - soma%11
	if dv >= 10 {
		dv = 0
	}
	return int(d[pos]-'0') == dv
}

// repetido recusa 000.000.000-00 e afins, que passam na conta mas não existem.
func repetido(d string) bool {
	return d != "" && strings.Count(d, d[:1]) == len(d)
}
