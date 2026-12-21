package previdenciario

import (
	"math/big"
)

// Precisão da raiz 12ª da poupança: sobra para a 4ª casa publicada.
const bitsDaRaiz = 200

var (
	ratZero = big.NewRat(0, 1)
	ratUm   = big.NewRat(1, 1)
	ratCem  = big.NewRat(100, 1)
)

func somaRat(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }

func multRat(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }

// fatorPct transforma a variação em % no fator 1 + v/100.
func fatorPct(pct *big.Rat) *big.Rat { return somaRat(ratUm, new(big.Rat).Quo(pct, ratCem)) }

// pctSobre aplica a taxa em % sobre o valor.
func pctSobre(valor, pct *big.Rat) *big.Rat { return new(big.Rat).Quo(multRat(valor, pct), ratCem) }

func maiorQue(a, b *big.Rat) bool { return a.Cmp(b) > 0 }

// quantizar corta (truncar) ou arredonda meio para cima, longe do zero, em casas decimais.
func quantizar(r *big.Rat, casas int, truncar bool) *big.Rat {
	escala := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(casas)), nil)
	num := new(big.Int).Mul(r.Num(), escala)
	q, resto := new(big.Int).QuoRem(num, r.Denom(), new(big.Int))
	if !truncar {
		dobro := new(big.Int).Mul(new(big.Int).Abs(resto), big.NewInt(2))
		if dobro.Cmp(r.Denom()) >= 0 {
			q.Add(q, big.NewInt(int64(r.Sign())))
		}
	}
	return new(big.Rat).SetFrac(q, escala)
}

// raiz12 resolve x^12 = a por Newton em big.Float; a raiz não é racional, então sai aproximada a 200 bits.
func raiz12(a *big.Rat) *big.Rat {
	alvo := new(big.Float).SetPrec(bitsDaRaiz).SetRat(a)
	x := new(big.Float).SetPrec(bitsDaRaiz).SetInt64(1)
	doze := new(big.Float).SetPrec(bitsDaRaiz).SetInt64(12)
	for range 40 {
		x11 := new(big.Float).SetPrec(bitsDaRaiz).SetInt64(1)
		for range 11 {
			x11.Mul(x11, x)
		}
		x12 := new(big.Float).SetPrec(bitsDaRaiz).Mul(x11, x)
		passo := new(big.Float).SetPrec(bitsDaRaiz).Sub(x12, alvo)
		passo.Quo(passo, new(big.Float).SetPrec(bitsDaRaiz).Mul(doze, x11))
		x.Sub(x, passo)
	}
	r, _ := x.Rat(nil)
	return r
}

// textoExato escreve o racional em decimal exato quando ele cabe em até 12 casas.
func textoExato(r *big.Rat) string {
	for casas := 0; casas < 12; casas++ {
		if quantizar(r, casas, true).Cmp(r) == 0 {
			return r.FloatString(casas)
		}
	}
	return r.FloatString(12)
}
