package previdenciario

import (
	"fmt"
	"time"
)

// mes é um mês contado desde o ano zero (ano*12 + mês-1): soma e compara como inteiro.
type mes int

func mesDe(d time.Time) mes { return mes(d.Year()*12 + int(d.Month()) - 1) }

func (m mes) ano() int { return int(m) / 12 }

func (m mes) mesDoAno() time.Month { return time.Month(int(m)%12 + 1) }

func (m mes) primeiroDia() time.Time {
	return time.Date(m.ano(), m.mesDoAno(), 1, 0, 0, 0, 0, time.UTC)
}

func (m mes) ultimoDia() time.Time { return (m + 1).primeiroDia().AddDate(0, 0, -1) }

func (m mes) dias() int { return m.ultimoDia().Day() }

// String é a chave AAAA-MM das séries e das parcelas.
func (m mes) String() string { return fmt.Sprintf("%04d-%02d", m.ano(), m.mesDoAno()) }

// decimoDe é a competência do 13º do ano: "AAAA-13".
func decimoDe(ano int) string { return fmt.Sprintf("%04d-13", ano) }

// lerMes lê "AAAA-MM".
func lerMes(s string) (mes, bool) {
	d, err := time.Parse("2006-01", s)
	if err != nil {
		return 0, false
	}
	return mesDe(d), true
}

// lerData lê "AAAA-MM-DD".
func lerData(s string) (time.Time, bool) {
	d, err := time.Parse(time.DateOnly, s)
	return d, err == nil
}
