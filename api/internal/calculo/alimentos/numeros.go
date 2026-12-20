package alimentos

import (
	"math/big"
	"strings"
)

// rat é o inteiro como racional exato.
func rat(n int64) *big.Rat { return new(big.Rat).SetInt64(n) }

// casas arredonda x em n casas decimais, meio para cima (longe do zero).
func casas(x *big.Rat, n int) *big.Rat {
	escala := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	num := new(big.Int).Mul(x.Num(), escala)
	num.Mul(num, big.NewInt(2))
	den := new(big.Int).Mul(x.Denom(), big.NewInt(2))
	if num.Sign() >= 0 {
		num.Add(num, x.Denom())
	} else {
		num.Sub(num, x.Denom())
	}
	return new(big.Rat).SetFrac(num.Quo(num, den), escala)
}

// centavos arredonda ao centavo.
func centavos(x *big.Rat) *big.Rat { return casas(x, 2) }

// texto escreve x com n casas e ponto decimal; nil é zero.
func texto(x *big.Rat, n int) string {
	if x == nil {
		x = new(big.Rat)
	}
	s := casas(x, n).FloatString(n)
	if strings.Trim(s, "-0.") == "" {
		return strings.TrimPrefix(s, "-")
	}
	return s
}

// moeda é o texto com 2 casas.
func moeda(x *big.Rat) string { return texto(x, 2) }

// porcento é p% de x, sem arredondar.
func porcento(p, x *big.Rat) *big.Rat {
	v := new(big.Rat).Mul(p, x)
	return v.Quo(v, rat(100))
}

// soma devolve a soma dos racionais, ignorando nil.
func soma(xs ...*big.Rat) *big.Rat {
	t := new(big.Rat)
	for _, x := range xs {
		if x != nil {
			t.Add(t, x)
		}
	}
	return t
}

// menos é a−b sem mexer nos dois.
func menos(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }
