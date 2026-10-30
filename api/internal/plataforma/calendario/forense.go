package calendario

import "time"

// Opcoes liga os forenses e a suspensão e traz os feriados locais, que sobrepõem o resto.
type Opcoes struct {
	Forenses  bool
	Suspensao bool
	Locais    map[time.Time]string // data (00:00 UTC) → nome
}

// SemExpediente diz se o dia não tem expediente forense e por quê; fim de semana volta sem feriado.
func (o Opcoes) SemExpediente(d time.Time) (Feriado, bool) {
	d = Data(d)
	if nome, ok := o.Locais[d]; ok {
		return Feriado{Nome: nome, Origem: Local}, true
	}
	if f, ok := Do(d); ok && (f.Origem == Nacional || o.Forenses) {
		return f, true
	}
	if o.Suspensao && suspenso(d) {
		return Feriado{Nome: "Suspensão de fim de ano (CPC art. 220)", Origem: Suspensao}, true
	}
	return Feriado{}, FimDeSemana(d)
}

// DiaUtil diz se o dia conta no prazo.
func (o Opcoes) DiaUtil(d time.Time) bool {
	_, sem := o.SemExpediente(d)
	return !sem
}

// ProximoUtil devolve o próprio dia, se útil, ou o próximo útil.
func (o Opcoes) ProximoUtil(d time.Time) time.Time {
	d = Data(d)
	for !o.DiaUtil(d) {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

// suspenso: CPC art. 220, de 20/12 a 20/01, inclusive.
func suspenso(d time.Time) bool {
	return (d.Month() == time.December && d.Day() >= 20) || (d.Month() == time.January && d.Day() <= 20)
}
