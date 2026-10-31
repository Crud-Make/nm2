package calculo

import (
	"maps"
	"math/big"
	"slices"
	"time"
)

// conta guarda a entrada, as séries, os meses que faltaram e os fatores já calculados.
type conta struct {
	e        EntradaAtrasados
	s        Series
	faltando map[string]map[competencia]bool
	fatores  map[fimDoFator]map[competencia]*big.Rat
}

// fimDoFator: as parcelas de uma planilha dividem o fim do fator, então o produto acumula de trás para frente uma vez.
type fimDoFator struct {
	serie string
	ate   competencia
}

func novaConta(e EntradaAtrasados, s Series) *conta {
	return &conta{e: e, s: s, faltando: map[string]map[competencia]bool{}, fatores: map[fimDoFator]map[competencia]*big.Rat{}}
}

// indice devolve o valor do mês; o que falta é anotado e vira 422 no fim, nunca 0% calado (spec 035, item 5).
func (c *conta) indice(serie string, m competencia) *big.Rat {
	if v, ok := c.s[serie][m]; ok {
		return v
	}
	if c.faltando[serie] == nil {
		c.faltando[serie] = map[competencia]bool{}
	}
	c.faltando[serie][m] = true
	return new(big.Rat)
}

// fator é o produto exato de (1 + v/100) do mês seguinte a apos até ate, inclusive (A9).
func (c *conta) fator(serie string, apos, ate competencia) *big.Rat {
	if apos >= ate {
		return rat(1)
	}
	chave := fimDoFator{serie, ate}
	ja := c.fatores[chave]
	if ja == nil {
		ja = map[competencia]*big.Rat{ate: rat(1)}
		c.fatores[chave] = ja
	}
	m := apos
	for ja[m] == nil {
		m++
	}
	for ; m > apos; m-- {
		ja[m-1] = produto(ja[m], umMais(c.indice(serie, m)))
	}
	return ja[apos]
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

// corrigir devolve correção e juros da parcela em centavos (A10-A13); só a linha arredonda.
func (c *conta) corrigir(valor int64, venc time.Time) (correcao, juros int64) {
	v, fim := rat(valor), competenciaDe(c.e.DataFinal)
	if !venc.Before(inicioSelicUnica) {
		return centavos(produto(v, c.fator(indiceSELIC, competenciaDe(venc), fim))) - valor, 0 // SELIC já embute os juros
	}
	fatorINPC := c.fator(indiceINPC, competenciaDe(venc), min(fim, fimDoINPC))
	corrigido := produto(v, fatorINPC)
	if !c.e.DataFinal.Before(inicioSelicUnica) {
		corrigido = produto(corrigido, c.fator(indiceSELIC, fimDoINPC, fim))
	}
	return centavos(corrigido) - valor, c.juros(baseDosJuros(v, fatorINPC), venc)
}

// base dos juros: proposta da spec 035, a confirmar com o advogado
// baseDosJuros é o valor corrigido só pelo INPC até 30/11/2021: a SELIC de depois já embute juros (spec 035, item 8).
func baseDosJuros(valor, fatorINPC *big.Rat) *big.Rat {
	return produto(valor, fatorINPC)
}

// juros simples da citação (Súmula 204) até a virada da EC 113/2021, mês da citação inteiro (A12, A13, item 9).
func (c *conta) juros(base *big.Rat, venc time.Time) int64 {
	if c.e.DataCitacao == nil {
		return 0
	}
	inicio, fim := maxData(*c.e.DataCitacao, venc), minData(c.e.DataFinal, inicioSelicUnica)
	if !inicio.Before(fim) {
		return 0
	}
	taxa := new(big.Rat)
	for m := competenciaDe(inicio); m <= competenciaDe(fim); m++ {
		taxa.Add(taxa, c.taxaDeJuros(m))
	}
	return centavos(produto(base, taxa.Quo(taxa, rat(100))))
}

// taxaDeJuros do mês: 1% antes da Lei 11.960/2009, 0,5% até a poupança variável, depois a série da poupança.
func (c *conta) taxaDeJuros(m competencia) *big.Rat {
	switch dia := m.primeiroDia(); {
	case dia.Before(inicioPoupanca):
		return rat(1)
	case dia.Before(poupancaVariavelDesde):
		return big.NewRat(1, 2)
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
