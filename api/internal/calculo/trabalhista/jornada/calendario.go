package jornada

import (
	"fmt"
	"time"
)

// mes é a competência como número de meses desde o ano zero.
type mes int

func mesDe(t time.Time) mes { return mes(t.Year()*12 + int(t.Month()) - 1) }

func (m mes) ano() int { return int(m) / 12 }

func (m mes) inicio() time.Time {
	return time.Date(m.ano(), time.Month(int(m)%12+1), 1, 0, 0, 0, 0, time.UTC)
}

func (m mes) fim() time.Time { return m.inicio().AddDate(0, 1, -1) }

func (m mes) String() string { return fmt.Sprintf("%04d-%02d", m.ano(), int(m)%12+1) }

// lerMes lê "aaaa-mm".
func lerMes(s string) (mes, bool) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return 0, false
	}
	return mesDe(t), true
}

// dia trunca para a data em UTC.
func dia(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }

// feriadosNacionais do ano: Leis 662/49, 6.802/80, 10.607/2002 e 14.759/2023 (20/11 desde 2024).
func feriadosNacionais(ano int) []time.Time {
	dias := [][2]int{{1, 1}, {4, 21}, {5, 1}, {9, 7}, {10, 12}, {11, 2}, {11, 15}, {12, 25}}
	if ano >= 2024 {
		dias = append(dias, [2]int{11, 20})
	}
	out := make([]time.Time, 0, len(dias))
	for _, d := range dias {
		out = append(out, time.Date(ano, time.Month(d[0]), d[1], 0, 0, 0, 0, time.UTC))
	}
	return out
}

// calendario sabe quais dias são feriado.
type calendario struct{ feriados map[time.Time]bool }

func novoCalendario(locais []time.Time, de, ate mes) calendario {
	c := calendario{feriados: map[time.Time]bool{}}
	for a := de.ano(); a <= ate.ano(); a++ {
		for _, f := range feriadosNacionais(a) {
			c.feriados[f] = true
		}
	}
	for _, f := range locais {
		c.feriados[dia(f)] = true
	}
	return c
}

// repouso diz se o dia é domingo ou feriado (Lei 605/49).
func (c calendario) repouso(d time.Time) bool { return d.Weekday() == time.Sunday || c.feriados[d] }

// contar devolve os dias úteis (segunda a sábado não feriados) e os repousos entre de e ate, inclusive.
func (c calendario) contar(de, ate time.Time) (uteis, repousos int) {
	for d := de; !d.After(ate); d = d.AddDate(0, 0, 1) {
		if c.repouso(d) {
			repousos++
		} else {
			uteis++
		}
	}
	return uteis, repousos
}

// trabalhados conta os dias úteis entre de e ate cujo dia da semana está entre os n primeiros (segunda em diante).
func (c calendario) trabalhados(de, ate time.Time, n int) int {
	t := 0
	for d := de; !d.After(ate); d = d.AddDate(0, 0, 1) {
		if !c.repouso(d) && int(d.Weekday()) <= n {
			t++
		}
	}
	return t
}
