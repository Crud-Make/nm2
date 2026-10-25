package automacao

import "time"

// Mensagem de automação só sai das 8h às 20h no fuso do escritório (item 10).
const (
	abreAs  = 8
	fechaAs = 20
)

func (m *Modulo) dentroDoHorario(t time.Time) bool {
	h := t.In(m.fuso).Hour()
	return h >= abreAs && h < fechaAs
}

// proximaAbertura é o próximo 8h no fuso do escritório.
func (m *Modulo) proximaAbertura(t time.Time) time.Time {
	l := t.In(m.fuso)
	abre := time.Date(l.Year(), l.Month(), l.Day(), abreAs, 0, 0, 0, m.fuso)
	if !l.Before(abre) {
		abre = abre.AddDate(0, 0, 1)
	}
	return abre
}
