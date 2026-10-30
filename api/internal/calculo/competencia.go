package calculo

import (
	"fmt"
	"math"
	"time"
)

// competencia é um mês contado desde o ano zero (ano*12 + mês-1): soma e compara como inteiro.
type competencia int

func competenciaDe(d time.Time) competencia { return competencia(d.Year()*12 + int(d.Month()) - 1) }

func (c competencia) ano() int { return int(c) / 12 }

func (c competencia) mesDoAno() time.Month { return time.Month(int(c)%12 + 1) }

func (c competencia) primeiroDia() time.Time {
	return time.Date(c.ano(), c.mesDoAno(), 1, 0, 0, 0, 0, time.UTC)
}

// String é a chave AAAA-MM do índice e da parcela.
func (c competencia) String() string { return fmt.Sprintf("%04d-%02d", c.ano(), c.mesDoAno()) }

// centavos arredonda ao centavo, meio para cima (spec 035, item 7); o 1e-6 absorve o erro do float em x,5.
func centavos(x float64) int64 {
	return int64(math.Floor(x + 0.5 + 1e-6))
}
