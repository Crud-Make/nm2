package previdenciario

import (
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

var (
	metaLimitePoupanca = big.NewRat(85, 10) // 8,5% a.a. (Lei 8.177/91, art. 12, II, red. Lei 12.703/2012)
	setentaPorCento    = big.NewRat(7, 10)  // 70% da meta
	meioPorCento       = big.NewRat(5, 10)  // 0,5% a.m.
	doisAoAnoMensal    = big.NewRat(2, 12)  // 2% a.a. simples, em % ao mês (EC 136/2025)
)

// jurosAte2021 é a coluna D: soma das taxas dos meses depois do início (max(citação, competência)) até dez./2021 ou o
// mês da conta, o que vier antes (Manual 4.1.3, Notas 4 e 5).
func (c conta) jurosAte2021(t *tabelaSeries, m int) (*big.Rat, error) {
	soma := new(big.Rat)
	if !c.comJuros {
		return soma, nil
	}
	for k := max(c.citacao, m) + 1; k <= min(c.x, mDez2021); k++ {
		taxa, err := c.taxaDeJuros(t, k)
		if err != nil {
			return nil, err
		}
		soma.Add(soma, taxa)
	}
	return soma, nil
}

// taxaDeJuros é a taxa do mês k (Manual 4.3.2 e 4.2.2, devedor Fazenda Pública).
func (c conta) taxaDeJuros(t *tabelaSeries, k int) (*big.Rat, error) {
	switch {
	case k <= mJun2009 && c.o.Regime == RegimeCondenatoriasGerais:
		return nil, &motor.ErroDeCampo{Campo: "citacao", Motivo: "juros antes de jul./2009 nas condenações gerais são pela SELIC (Manual 4.2.2), fora da v1"}
	case k <= mJun2009:
		return ratUm, nil
	case k <= mAbr2012:
		return meioPorCento, nil
	}
	return jurosPoupanca(t, k), nil
}

// jurosPoupanca do mês k usa a meta do dia 1º de k−1: é o rendimento da poupança aberta em k−1 e creditado em k
// (SGS 196; o Manual dá 0,4412% para dez./2021, a poupança de 01/11/2021). Arredonda na 4ª casa, como o BCB publica.
func jurosPoupanca(t *tabelaSeries, k int) *big.Rat {
	meta := t.v(motor.SerieMetaSELIC, k-1)
	taxa := meioPorCento
	if !maiorQue(meta, metaLimitePoupanca) {
		raiz := raiz12(fatorPct(multRat(setentaPorCento, meta)))
		taxa = quantizar(multRat(new(big.Rat).Sub(raiz, ratUm), ratCem), 4, false)
	}
	t.anotar(serieJurosPoupanca, k, taxa)
	return taxa
}

// taxaLegal de referência r, que se aplica em r+1 (Manual 4.2.2, Nota 7).
func (c conta) taxaLegal(t *tabelaSeries, r int) *big.Rat {
	if c.o.Regime == RegimeCondenatoriasGerais {
		return t.v(motor.SerieTaxaLegal, r)
	}
	return taxaLegalINPC(t, r)
}

// taxaLegalINPC: trunc6(max(0, (fator SELIC de r ÷ (1 + INPC de r−1) − 1) × 100)); Manual 4.3.2, Nota 3, e Res. CMN
// 5.171/2024, que zera a taxa negativa.
func taxaLegalINPC(t *tabelaSeries, r int) *big.Rat {
	q := new(big.Rat).Quo(t.v(motor.SerieFatorSELICTL, r), fatorPct(t.v(motor.SerieINPC, r-1)))
	tl := multRat(new(big.Rat).Sub(q, ratUm), ratCem)
	if tl.Sign() < 0 {
		tl = new(big.Rat)
	}
	tl = quantizar(tl, 6, true)
	t.anotar(serieTaxaLegalINPC, r, tl)
	return tl
}

// indiceDoMes é a correção do mês k no regime: INPC; nas condenações gerais, IPCA-E até ago./2025 e IPCA-15 depois.
func (c conta) indiceDoMes(t *tabelaSeries, k int) *big.Rat {
	switch {
	case c.o.Regime == RegimePrevidenciario:
		return t.v(motor.SerieINPC, k)
	case k <= mAgo2025:
		return t.v(motor.SerieIPCAE, k)
	}
	return t.v(motor.SerieIPCA15, k)
}
