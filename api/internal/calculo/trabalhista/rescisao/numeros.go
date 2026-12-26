package rescisao

import "math/big"

// rat é o inteiro como racional exato.
func rat(n int64) *big.Rat { return new(big.Rat).SetInt64(n) }

// fracao é a/b exato.
func fracao(a, b int64) *big.Rat { return big.NewRat(a, b) }

// vezes é o produto dos racionais, sem mexer em nenhum.
func vezes(xs ...*big.Rat) *big.Rat {
	p := rat(1)
	for _, x := range xs {
		p.Mul(p, x)
	}
	return p
}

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

// porDia é o valor de n dias de um mensal, mês comercial de 30 dias.
func porDia(mensal *big.Rat, n int) *big.Rat { return vezes(mensal, fracao(int64(n), 30)) }
