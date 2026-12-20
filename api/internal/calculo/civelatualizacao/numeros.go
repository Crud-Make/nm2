package civelatualizacao

import (
	"math/big"
	"strings"
	"time"
)

var (
	ratZero = big.NewRat(0, 1)
	ratDez  = big.NewRat(10, 1)
	ratCem  = big.NewRat(100, 1)
)

// casas arredonda meio para cima, longe do zero, em n casas: o mesmo critério da peça comum.
func casas(r *big.Rat, n int) *big.Rat {
	escala := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	num := new(big.Int).Mul(r.Num(), escala)
	q, resto := new(big.Int).QuoRem(num, r.Denom(), new(big.Int))
	if dobro := new(big.Int).Mul(new(big.Int).Abs(resto), big.NewInt(2)); dobro.Cmp(r.Denom()) >= 0 {
		q.Add(q, big.NewInt(int64(r.Sign())))
	}
	return new(big.Rat).SetFrac(q, escala)
}

// pct aplica a taxa em % sobre o valor, já no centavo.
func pct(valor, taxa *big.Rat) *big.Rat {
	r := new(big.Rat).Mul(valor, taxa)
	return casas(r.Quo(r, ratCem), 2)
}

func soma(xs ...*big.Rat) *big.Rat {
	t := new(big.Rat)
	for _, x := range xs {
		t.Add(t, x)
	}
	return t
}

func menos(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }

func menor(a, b *big.Rat) *big.Rat {
	if a.Cmp(b) < 0 {
		return a
	}
	return b
}

// moeda escreve o valor com 2 casas e ponto decimal.
func moeda(r *big.Rat) string { return casas(r, 2).FloatString(2) }

// fator escreve o fator com 8 casas (a planilha pede 6 ou mais).
func fator(r *big.Rat) string { return casas(r, 8).FloatString(8) }

// percentual escreve a taxa acumulada com 6 casas, sem zeros à direita além da 2ª.
func percentual(r *big.Rat) string {
	s := casas(r, 6).FloatString(6)
	for strings.HasSuffix(s, "0") && len(s)-strings.Index(s, ".") > 3 {
		s = s[:len(s)-1]
	}
	return s
}

func dataISO(d time.Time) string { return d.Format(time.DateOnly) }

func dataBR(d time.Time) string { return d.Format("02/01/2006") }
