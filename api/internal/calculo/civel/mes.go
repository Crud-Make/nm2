package civel

import (
	"fmt"
	"time"
)

// mes é um mês contado desde o ano zero (ano*12 + mês-1): soma e compara como inteiro.
type mes int

func mesDe(d time.Time) mes { return mes(d.Year()*12 + int(d.Month()) - 1) }

func (m mes) primeiroDia() time.Time {
	return time.Date(int(m)/12, time.Month(int(m)%12+1), 1, 0, 0, 0, 0, time.UTC)
}

func (m mes) dias() int { return dias(m.primeiroDia(), (m + 1).primeiroDia()) }

// String é a chave AAAA-MM das séries.
func (m mes) String() string { return fmt.Sprintf("%04d-%02d", int(m)/12, int(m)%12+1) }

// Marcos da lei (Lei 14.905/2024, art. 5º; CC/2002 em vigor em 11/01/2003).
var (
	vigenciaLei = time.Date(2024, 8, 30, 0, 0, 0, 0, time.UTC)
	vigenciaCC  = time.Date(2003, 1, 11, 0, 0, 0, 0, time.UTC)
	// mesIPCA é o primeiro mês de correção pelo IPCA: o regime do mês, na correção mês cheio, é o do dia 1º.
	mesIPCA = mesDe(vigenciaLei) + 1
)

// intervalo é um trecho de dias [de, ate), ate exclusivo.
type intervalo struct{ de, ate time.Time }

func (i intervalo) vazio() bool { return !i.de.Before(i.ate) }

// meses devolve o primeiro e o último mês tocados pelo trecho; ok falso se vazio.
func (i intervalo) meses() (mes, mes, bool) {
	if i.vazio() {
		return 0, 0, false
	}
	return mesDe(i.de), mesDe(i.ate.AddDate(0, 0, -1)), true
}

// recorte devolve a parte do trecho dentro do mês m.
func (i intervalo) recorte(m mes) intervalo {
	return intervalo{depois(i.de, m.primeiroDia()), antes(i.ate, (m + 1).primeiroDia())}
}

// corte divide o trecho no dia d: [de, d) e [d, ate).
func (i intervalo) corte(d time.Time) (intervalo, intervalo) {
	return intervalo{i.de, antes(i.ate, d)}, intervalo{depois(i.de, d), i.ate}
}
