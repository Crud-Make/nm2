package contato

import "strings"

// ComNonoDigito devolve o celular brasileiro (55 + DDD + número) sempre com o 9; fixo e número de fora voltam iguais.
func ComNonoDigito(d string) string {
	if !strings.HasPrefix(d, "55") || len(d) != 12 {
		return d
	}
	ddd, local := d[2:4], d[4:]
	if ddd[0] < '1' || ddd[0] > '9' || local[0] < '6' || local[0] > '9' {
		return d
	}
	return "55" + ddd + "9" + local
}

// outraForma é o mesmo celular brasileiro sem o 9, ou com ele. Vazio quando não há: fixo, número de fora e celular que
// já nasceu com nove dígitos (sem o 9, "9 3234-5678" seria o fixo de outra pessoa).
func outraForma(d string) string {
	if com := ComNonoDigito(d); com != d {
		return com
	}
	if len(d) != 13 {
		return ""
	}
	if sem := d[:4] + d[5:]; ComNonoDigito(sem) == d {
		return sem
	}
	return ""
}
