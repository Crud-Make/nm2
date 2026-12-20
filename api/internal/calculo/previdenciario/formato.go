package previdenciario

import (
	"math/big"
	"strings"
)

// rat é o inteiro como racional exato.
func rat(n int64) *big.Rat { return new(big.Rat).SetInt64(n) }

// umMais é 1 + v/100, o fator de um índice em porcentagem.
func umMais(v *big.Rat) *big.Rat {
	f := new(big.Rat).Quo(v, rat(100))
	return f.Add(f, rat(1))
}

// casas corta x em n casas decimais: truncando (Manual 4.2.1, observação) ou meio para cima.
func casas(x *big.Rat, n int, truncar bool) *big.Rat {
	escala := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	num := new(big.Int).Mul(x.Num(), escala)
	den := x.Denom()
	if !truncar {
		num.Mul(num, big.NewInt(2))
		if num.Sign() >= 0 {
			num.Add(num, den)
		} else {
			num.Sub(num, den)
		}
		den = new(big.Int).Mul(den, big.NewInt(2))
	}
	return new(big.Rat).SetFrac(num.Quo(num, den), escala)
}

// texto escreve x com n casas e ponto decimal, cortando como casas.
func texto(x *big.Rat, n int, truncar bool) string {
	s := casas(x, n, truncar).FloatString(n)
	if strings.Trim(s, "-0.") == "" {
		return strings.TrimPrefix(s, "-")
	}
	return s
}

// centavos arredonda ao centavo, meio para cima: a renda do INSS é paga em centavos.
func centavos(x *big.Rat) *big.Rat { return casas(x, 2, false) }

// soma devolve a soma dos racionais.
func soma(xs ...*big.Rat) *big.Rat {
	t := new(big.Rat)
	for _, x := range xs {
		if x != nil {
			t.Add(t, x)
		}
	}
	return t
}

// vezes devolve a·b sem mexer nos dois.
func vezes(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }
