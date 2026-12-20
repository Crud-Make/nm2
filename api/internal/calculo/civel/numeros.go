package civel

import (
	"math/big"
	"time"
)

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

// proRata é taxa × dias/diasDoMes (Res. CMN 5.171, art. 6º, par. único).
func proRata(taxa *big.Rat, dias, diasDoMes int) *big.Rat {
	r := new(big.Rat).Mul(taxa, big.NewRat(int64(dias), 1))
	return r.Quo(r, big.NewRat(int64(diasDoMes), 1))
}

// centavos arredonda ao centavo, meio para cima, longe do zero: é o único arredondamento da conta, feito no fim.
func centavos(r *big.Rat) *big.Rat {
	num := new(big.Int).Mul(r.Num(), big.NewInt(100))
	q, resto := new(big.Int).QuoRem(num, r.Denom(), new(big.Int))
	dobro := new(big.Int).Mul(new(big.Int).Abs(resto), big.NewInt(2))
	if dobro.Cmp(r.Denom()) >= 0 {
		q.Add(q, big.NewInt(int64(r.Sign())))
	}
	return new(big.Rat).SetFrac(q, big.NewInt(100))
}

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
