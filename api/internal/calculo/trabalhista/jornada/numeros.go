package jornada

import (
	"math/big"
	"strings"
)

// rat é o inteiro como racional exato.
func rat(n int64) *big.Rat { return new(big.Rat).SetInt64(n) }

// fracao é a/b exato.
func fracao(a, b int64) *big.Rat { return big.NewRat(a, b) }

// centavos arredonda ao centavo, meio para cima (longe do zero).
func centavos(x *big.Rat) *big.Rat {
	num := new(big.Int).Mul(x.Num(), big.NewInt(200))
	den := new(big.Int).Mul(x.Denom(), big.NewInt(2))
	if num.Sign() >= 0 {
		num.Add(num, x.Denom())
	} else {
		num.Sub(num, x.Denom())
	}
	return new(big.Rat).SetFrac(num.Quo(num, den), big.NewInt(100))
}

// mul é o produto dos fatores, sem mexer neles.
func mul(xs ...*big.Rat) *big.Rat {
	t := rat(1)
	for _, x := range xs {
		t.Mul(t, x)
	}
	return t
}

// soma é a soma dos racionais, ignorando nil.
func soma(xs ...*big.Rat) *big.Rat {
	t := new(big.Rat)
	for _, x := range xs {
		if x != nil {
			t.Add(t, x)
		}
	}
	return t
}

// div é a/b; b não pode ser zero.
func div(a, b *big.Rat) *big.Rat { return new(big.Rat).Quo(a, b) }

// fator é 1 + p/100.
func fator(p *big.Rat) *big.Rat { return soma(rat(1), div(p, rat(100))) }

// zero diz se x é nil ou 0.
func zero(x *big.Rat) bool { return x == nil || x.Sign() == 0 }

// horas escreve a quantidade com duas casas e vírgula, ex.: "12,50 h".
func horas(x *big.Rat) string { return strings.Replace(centavos(x).FloatString(2), ".", ",", 1) + " h" }
