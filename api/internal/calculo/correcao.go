package calculo

import (
	"maps"
	"slices"
	"time"
)

// conta guarda a entrada, as séries e os meses que faltaram ao longo do cálculo.
type conta struct {
	e        EntradaAtrasados
	s        Series
	faltando map[string]map[competencia]bool
}

// indice devolve o valor do mês; o que falta é anotado e vira 422 no fim, nunca 0% calado (spec 035, item 5).
func (c *conta) indice(serie string, m competencia) float64 {
	v, ok := c.s[serie][m]
	if !ok {
		if c.faltando[serie] == nil {
			c.faltando[serie] = map[competencia]bool{}
		}
		c.faltando[serie][m] = true
	}
	return v
}

// fator é o produto de (1 + v/100) do mês seguinte a apos até ate, inclusive (A9).
func (c *conta) fator(serie string, apos, ate competencia) float64 {
	f := 1.0
	for m := apos + 1; m <= ate; m++ {
		f *= 1 + c.indice(serie, m)/100
	}
	return f
}

// erroDeIndices junta os meses faltantes por série, em ordem; nil quando nada faltou.
func (c *conta) erroDeIndices() error {
	if len(c.faltando) == 0 {
		return nil
	}
	erro := &ErroDeIndices{}
	for _, serie := range slices.Sorted(maps.Keys(c.faltando)) {
		f := Faltando{Indice: serie}
		for _, m := range slices.Sorted(maps.Keys(c.faltando[serie])) {
			f.Meses = append(f.Meses, m.String())
		}
		erro.Faltando = append(erro.Faltando, f)
	}
	return erro
}

// corrigir devolve correção e juros da parcela em centavos (A10-A13).
func (c *conta) corrigir(valor int64, venc time.Time) (correcao, juros int64) {
	v, fim := float64(valor), competenciaDe(c.e.DataFinal)
	if !venc.Before(inicioSelicUnica) {
		return centavos(v*c.fator(indiceSELIC, competenciaDe(venc), fim)) - valor, 0 // SELIC já embute os juros
	}
	fatorINPC := c.fator(indiceINPC, competenciaDe(venc), min(fim, fimDoINPC))
	corrigido := v * fatorINPC
	if !c.e.DataFinal.Before(inicioSelicUnica) {
		corrigido *= c.fator(indiceSELIC, fimDoINPC, fim)
	}
	return centavos(corrigido) - valor, c.juros(baseDosJuros(v, fatorINPC), venc)
}

// base dos juros: proposta da spec 035, a confirmar com o advogado
// baseDosJuros é o valor corrigido só pelo INPC até 30/11/2021: a SELIC de depois já embute juros (spec 035, item 8).
func baseDosJuros(valor, fatorINPC float64) float64 {
	return valor * fatorINPC
}

// juros simples da citação (Súmula 204) até a virada da EC 113/2021, mês da citação inteiro (A12, A13, item 9).
func (c *conta) juros(base float64, venc time.Time) int64 {
	if c.e.DataCitacao == nil {
		return 0
	}
	inicio, fim := maxData(*c.e.DataCitacao, venc), minData(c.e.DataFinal, inicioSelicUnica)
	if !inicio.Before(fim) {
		return 0
	}
	taxa := 0.0
	for m := competenciaDe(inicio); m <= competenciaDe(fim); m++ {
		taxa += c.taxaDeJuros(m)
	}
	return centavos(base * taxa / 100)
}

// taxaDeJuros do mês: 1% antes da Lei 11.960/2009, 0,5% até a poupança variável, depois a série da poupança.
func (c *conta) taxaDeJuros(m competencia) float64 {
	switch dia := m.primeiroDia(); {
	case dia.Before(inicioPoupanca):
		return 1
	case dia.Before(poupancaVariavelDesde):
		return 0.5
	default:
		return c.indice(indicePoupanca, m)
	}
}

func maxData(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minData(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
