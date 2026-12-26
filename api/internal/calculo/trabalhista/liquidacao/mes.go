package liquidacao

import (
	"fmt"
	"math/big"
	"time"
)

// mes é um mês contado desde o ano zero (ano*12 + mês-1), como no cível.
type mes int

func mesDe(d time.Time) mes { return mes(d.Year()*12 + int(d.Month()) - 1) }

func (m mes) primeiroDia() time.Time {
	return time.Date(int(m)/12, time.Month(int(m)%12+1), 1, 0, 0, 0, 0, time.UTC)
}

func (m mes) dias() int { return dias(m.primeiroDia(), (m + 1).primeiroDia()) }

// String é a chave AAAA-MM das séries.
func (m mes) String() string { return fmt.Sprintf("%04d-%02d", int(m)/12, int(m)%12+1) }

// vigenciaLei é o início dos arts. 389 e 406 do CC na redação da Lei 14.905/2024 (art. 5º); mesIPCA é o primeiro mês
// corrigido pelo IPCA na conta mês cheio (o regime do mês é o do dia 1º).
var (
	vigenciaLei = time.Date(2024, 8, 30, 0, 0, 0, 0, time.UTC)
	mesIPCA     = mesDe(vigenciaLei) + 1
)

// intervalo é um trecho de dias [de, ate), ate exclusivo.
type intervalo struct{ de, ate time.Time }

// meses devolve o primeiro e o último mês tocados; ok falso se vazio.
func (i intervalo) meses() (mes, mes, bool) {
	if !i.de.Before(i.ate) {
		return 0, 0, false
	}
	return mesDe(i.de), mesDe(i.ate.AddDate(0, 0, -1)), true
}

// corte divide o trecho no dia d: [de, d) e [d, ate).
func (i intervalo) corte(d time.Time) (intervalo, intervalo) {
	return intervalo{i.de, antes(i.ate, d)}, intervalo{depois(i.de, d), i.ate}
}

// diasNoMes conta os dias do trecho dentro do mês m.
func (i intervalo) diasNoMes(m mes) int {
	return max(0, dias(depois(i.de, m.primeiroDia()), antes(i.ate, (m+1).primeiroDia())))
}

var (
	ratZero = big.NewRat(0, 1)
	ratUm   = big.NewRat(1, 1)
	ratCem  = big.NewRat(100, 1)
)

// fatorPct transforma a variação em % no fator 1 + v/100.
func fatorPct(pct *big.Rat) *big.Rat {
	f := new(big.Rat).Quo(pct, ratCem)
	return f.Add(f, ratUm)
}

// pct é v × p/100.
func pct(v, p *big.Rat) *big.Rat {
	r := new(big.Rat).Mul(v, p)
	return r.Quo(r, ratCem)
}

// centavos arredonda ao centavo, meio para cima, longe do zero (mesma regra do cível), só no fim da conta.
func centavos(r *big.Rat) *big.Rat {
	num := new(big.Int).Mul(r.Num(), big.NewInt(100))
	q, resto := new(big.Int).QuoRem(num, r.Denom(), new(big.Int))
	dobro := new(big.Int).Mul(new(big.Int).Abs(resto), big.NewInt(2))
	if dobro.Cmp(r.Denom()) >= 0 {
		q.Add(q, big.NewInt(int64(r.Sign())))
	}
	return new(big.Rat).SetFrac(q, big.NewInt(100))
}

func soma(rs ...*big.Rat) *big.Rat {
	t := new(big.Rat)
	for _, r := range rs {
		t.Add(t, r)
	}
	return t
}

func menos(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }

func vezes(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }

// dias conta os dias corridos de a até b, b exclusivo.
func dias(a, b time.Time) int { return int(b.Sub(a).Hours() / 24) }

func antes(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func depois(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
