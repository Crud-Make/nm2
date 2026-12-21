package jornada

import (
	"math/big"
	"time"
)

// marco394 é 20/03/2023: o DSR das horas extras a partir daí reflete nas demais verbas (OJ 394 nova).
var marco394 = time.Date(2023, 3, 20, 0, 0, 0, 0, time.UTC)

// reflexas são as quantidades de um mês que refletem: horas (fictas no noturno) e fração do mês dos adicionais.
type reflexas struct{ q50, q100, qHN, qNot, fInsal, fPeric *big.Rat }

func novasReflexas() reflexas {
	return reflexas{new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat)}
}

func (r reflexas) somar(o reflexas) {
	r.q50.Add(r.q50, o.q50)
	r.q100.Add(r.q100, o.q100)
	r.qHN.Add(r.qHN, o.qHN)
	r.qNot.Add(r.qNot, o.qNot)
	r.fInsal.Add(r.fInsal, o.fInsal)
	r.fPeric.Add(r.fPeric, o.fPeric)
}

// fracaoDSR é a parte do DSR das horas extras do mês que reflete (março/2023 pelos dias a partir do 20).
func (p *pedido) fracaoDSR(ma mesApurado) *big.Rat {
	switch {
	case p.reflexoDSR == ReflexoDSRSempre:
		return rat(1)
	case p.reflexoDSR == ReflexoDSRNunca || ma.ate.Before(marco394):
		return new(big.Rat)
	case !ma.de.Before(marco394):
		return rat(1)
	}
	total := int64(ma.ate.Sub(ma.de).Hours()/24) + 1
	depois := int64(ma.ate.Sub(marco394).Hours()/24) + 1
	return fracao(depois, total)
}

// doMes são as quantidades reflexas do mês, com o DSR das horas extras quando ele reflete.
func (p *pedido) doMes(ma mesApurado) reflexas {
	k := rat(1)
	if ma.uteis > 0 {
		k = soma(k, mul(p.fracaoDSR(ma), fracao(int64(ma.repousos), int64(ma.uteis))))
	}
	r := reflexas{mul(ma.q50, k), mul(ma.q100, k), mul(p.fictas(ma.qHENot), k), p.fictas(ma.qNot), new(big.Rat), new(big.Rat)}
	if p.insal != nil {
		r.fInsal = fracaoDoMes(ma.m, p.insal.de, p.insal.ate)
	}
	if p.peric != nil {
		r.fPeric = fracaoDoMes(ma.m, p.peric.de, p.peric.ate)
	}
	return r
}

// somaDe soma as quantidades reflexas dos meses que o filtro escolhe e conta os meses.
func (p *pedido) somaDe(escolhe func(mesApurado) bool) (reflexas, int) {
	t, n := novasReflexas(), 0
	for _, ma := range p.meses {
		if escolhe(ma) {
			t.somar(p.doMes(ma))
			n++
		}
	}
	return t, n
}

// valorar é a média física dos n meses valorada no mês de pagamento, vezes f (avos ou dias de aviso), em centavos.
func (p *pedido) valorar(t reflexas, n int, pago mes, f *big.Rat) *big.Rat {
	h := p.hora(pago)
	f50 := fator(p.p50)
	horasV := soma(mul(f50, t.q50), mul(fator(p.p100), t.q100), mul(fator(p.noturno.pct), f50, t.qHN),
		mul(p.noturno.pct, fracao(1, 100), t.qNot))
	v := soma(mul(h, horasV), mul(p.adicionalPago(p.insal, pago), t.fInsal), mul(p.adicionalPago(p.peric, pago), t.fPeric))
	return centavos(div(mul(v, f), rat(int64(n))))
}

// adicionalPago é o adicional mensal no mês de pagamento, ou no último mês dele se já tinha acabado.
func (p *pedido) adicionalPago(a *adicional, pago mes) *big.Rat {
	if a == nil {
		return new(big.Rat)
	}
	return p.valorAdicional(a, min(max(pago, mesDe(a.de)), mesDe(a.ate)))
}

// mediaHoras é a média física das horas extras para mostrar.
func mediaHoras(t reflexas, n int) string {
	return "média " + horas(div(soma(t.q50, t.q100, t.qHN), rat(int64(n)))) + " extras/mês"
}

// avos conta os meses de [de, ate] a partir de de, com a fração de 15 dias ou mais (CLT 146 p.ú.), até 12.
func avos(de, ate time.Time) int {
	n := 0
	for n < 12 && !de.AddDate(0, n+1, -1).After(ate) {
		n++
	}
	if n < 12 && !ate.Before(de.AddDate(0, n, 14)) {
		n++
	}
	return n
}

// avosDoAno conta os meses do ano com 15 dias ou mais em [de, ate] (Lei 4.090 art. 1º §2º).
func avosDoAno(ano int, de, ate time.Time) int {
	n := 0
	for m := mes(ano * 12); m < mes(ano*12+12); m++ {
		a, b := maxData(m.inicio(), de), minData(m.fim(), ate)
		if !b.Before(a.AddDate(0, 0, 14)) {
			n++
		}
	}
	return n
}
