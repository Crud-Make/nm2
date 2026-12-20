package alimentos

import (
	"fmt"
	"time"
)

// mes é um mês contado desde o ano zero (ano*12 + mês-1): soma e compara como inteiro.
type mes int

func mesDe(d time.Time) mes { return mes(d.Year()*12 + int(d.Month()) - 1) }

func (m mes) ano() int { return int(m) / 12 }

func (m mes) mesDoAno() time.Month { return time.Month(int(m)%12 + 1) }

// String é a chave AAAA-MM das séries.
func (m mes) String() string { return fmt.Sprintf("%04d-%02d", m.ano(), m.mesDoAno()) }

// vencimento é o dia escolhido no mês; sem o dia no mês (31 em fevereiro), o último dia.
func (m mes) vencimento(dia int) time.Time {
	ultimo := time.Date(m.ano(), m.mesDoAno()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(m.ano(), m.mesDoAno(), min(dia, ultimo), 0, 0, 0, 0, time.UTC)
}

// lerMes lê "AAAA-MM".
func lerMes(s string) (mes, bool) {
	d, err := time.Parse("2006-01", s)
	if err != nil {
		return 0, false
	}
	return mesDe(d), true
}

// lerData lê "AAAA-MM-DD"; 31/02 e afins são recusados pelo próprio Parse.
func lerData(s string) (time.Time, bool) {
	d, err := time.Parse(time.DateOnly, s)
	return d, err == nil
}

// data lê uma data do formulário; obrigatória vazia é erro.
func data(campo, s string, obrigatoria bool) (time.Time, error) {
	if s == "" {
		if obrigatoria {
			return time.Time{}, erro(campo, "obrigatório")
		}
		return time.Time{}, nil
	}
	d, ok := lerData(s)
	if !ok {
		return time.Time{}, erro(campo, "data inválida (AAAA-MM-DD)")
	}
	return d, nil
}

func formatar(d time.Time) string { return d.Format(time.DateOnly) }
