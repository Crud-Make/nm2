package financeiro

import "time"

// diasUteis conta segunda a sexta de de até ate, as duas pontas incluídas; feriado conta como dia comum (item 21).
func diasUteis(de, ate time.Time) int64 {
	var n int64
	for d := de; !d.After(ate); d = d.AddDate(0, 0, 1) {
		if w := d.Weekday(); w != time.Saturday && w != time.Sunday {
			n++
		}
	}
	return n
}

// faltaPorDiaUtil divide o que falta pelos dias úteis de hoje (contando hoje) ao fim do período, arredondando para
// cima ao centavo: nunca promete menos do que falta (item 21). Período futuro conta do início; sem dia útil, nulo.
func faltaPorDiaUtil(falta int64, periodo Intervalo, hoje time.Time) *int64 {
	de := hoje
	if de.Before(periodo.Inicio) {
		de = periodo.Inicio
	}
	dias := diasUteis(de, periodo.Fim)
	if dias == 0 {
		return nil
	}
	v := (falta + dias - 1) / dias
	return &v
}
