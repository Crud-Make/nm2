package previdenciario

import (
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// acumulado junta, para uma parcela, os fatores de correção de cada fase e as somas simples de SELIC (E) e de juros
// desde set./2025 (F). O Manual trunca o fator de cada fase na 10ª casa antes de multiplicar (B = 1,1420100005 ×
// 1,0417234826 = 1,1896586348 no exemplo de 4.2.1).
type acumulado struct {
	ate2021, selic, desde2025 *big.Rat
	e, f                      *big.Rat
}

func (a acumulado) fase(k int) *big.Rat {
	switch {
	case k <= mNov2021:
		return a.ate2021
	case k <= mAgo2025:
		return a.selic
	}
	return a.desde2025
}

func (c conta) atualizar(t *tabelaSeries, p Parcela, m int) (ParcelaAtualizada, error) {
	d, err := c.jurosAte2021(t, m)
	if err != nil {
		return ParcelaAtualizada{}, err
	}
	return c.montar(p, c.acumular(t, m), d), nil
}

// inicioPos2021 é o mês de referência da primeira SELIC/taxa legal: a competência; com a D7, a citação, se vier depois.
func (c conta) inicioPos2021(m int) int {
	switch {
	case !c.comJuros:
		return semCitacaoMes
	case c.o.SoAposCitacao && c.citacao > m:
		return c.citacao
	}
	return m
}

// acumular percorre os meses de índice M..X−1: mês de SELIC soma em E (R6) e fica fora do coeficiente (R2); os demais
// corrigem pelo índice do regime, inclusive o saldo inteiro desde set./2025 (R8).
func (c conta) acumular(t *tabelaSeries, m int) acumulado {
	a := acumulado{ate2021: new(big.Rat).Set(ratUm), selic: new(big.Rat).Set(ratUm), desde2025: new(big.Rat).Set(ratUm), e: new(big.Rat), f: new(big.Rat)}
	s := c.inicioPos2021(m)
	iniSELIC, fimSELIC := max(s, mDez2021), mAgo2025
	if c.o.PosAgosto2025 == PosAgoSELIC {
		fimSELIC = c.x - 1
	}
	for k := m; k < c.x; k++ {
		switch {
		case k >= iniSELIC && k <= fimSELIC:
			a.e.Add(a.e, t.v(motor.SerieSELIC, k))
		case k >= mSet2025 && c.o.PosAgosto2025 == PosAgoIPCAMais2:
		default:
			f := a.fase(k)
			f.Mul(f, fatorPct(c.indiceDoMes(t, k)))
		}
	}
	switch c.o.PosAgosto2025 {
	case PosAgoManual:
		for r := max(s, mSet2025); r < c.x; r++ {
			a.f.Add(a.f, c.taxaLegal(t, r))
		}
	case PosAgoIPCAMais2:
		c.ipcaMais2(t, m, s, a)
	}
	return a
}

// ipcaMais2 é a D1(c): antes do início dos juros só o IPCA; depois, IPCA + 2% a.a. simples, salvo se passar da SELIC
// somada no mesmo período, que então entra no lugar dos dois (EC 113, art. 3º, §1º, red. EC 136/2025).
func (c conta) ipcaMais2(t *tabelaSeries, m, s int, a acumulado) {
	for k := max(m, mSet2025); k < min(s, c.x); k++ {
		a.desde2025.Mul(a.desde2025, fatorPct(t.v(motor.SerieIPCA, k)))
	}
	prod, selic, juros := new(big.Rat).Set(ratUm), new(big.Rat), new(big.Rat)
	for k := max(s, m, mSet2025); k < c.x; k++ {
		prod.Mul(prod, fatorPct(t.v(motor.SerieIPCA, k)))
		selic.Add(selic, t.v(motor.SerieSELIC, k))
		juros.Add(juros, doisAoAnoMensal)
	}
	ipca := somaRat(multRat(new(big.Rat).Sub(prod, ratUm), ratCem), juros)
	if maiorQue(ipca, selic) {
		a.e.Add(a.e, selic)
		return
	}
	a.desde2025.Mul(a.desde2025, prod)
	a.f.Add(a.f, juros)
}

// montar fecha a linha como o cálculo resumido do Manual: B na 10ª casa, nunca abaixo de 1 (R3, deflação não reduz o
// nominal); D, E e F na 2ª casa; C, G, H e I no centavo; G = C×D, H = (C+G)×E (consolidação de dez./2021), I = C×F.
func (c conta) montar(p Parcela, a acumulado, d *big.Rat) ParcelaAtualizada {
	tr := c.o.Truncar
	b := new(big.Rat).Set(ratUm)
	for _, f := range []*big.Rat{a.ate2021, a.selic, a.desde2025} {
		b = multRat(b, quantizar(f, 10, tr))
	}
	if b = quantizar(b, 10, tr); b.Cmp(ratUm) < 0 {
		b = new(big.Rat).Set(ratUm)
	}
	out := ParcelaAtualizada{Parcela: p, Coeficiente: b, Principal: quantizar(multRat(p.Valor, b), 2, tr)}
	out.JurosAte2021Pct, out.SELICPct, out.TaxaLegalPct = quantizar(d, 2, tr), quantizar(a.e, 2, tr), quantizar(a.f, 2, tr)
	out.JurosAte2021 = quantizar(pctSobre(out.Principal, out.JurosAte2021Pct), 2, tr)
	out.JurosSELIC = quantizar(pctSobre(somaRat(out.Principal, out.JurosAte2021), out.SELICPct), 2, tr)
	out.JurosTaxaLegal = quantizar(pctSobre(out.Principal, out.TaxaLegalPct), 2, tr)
	out.Total = somaRat(somaRat(out.Principal, out.JurosAte2021), somaRat(out.JurosSELIC, out.JurosTaxaLegal))
	return out
}
