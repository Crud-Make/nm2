package civelatualizacao

import (
	"fmt"
	"math/big"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
)

// aberto é um saldo em aberto de uma parcela: o principal (com juros) ou os juros não pagos (só correção).
type aberto struct {
	saldo     civel.Saldo
	pendentes bool
}

// trecho é uma linha da tabela: um saldo atualizado até um pagamento ou até a data do cálculo.
type trecho struct {
	parcela *parcela
	a       civel.Atualizado
	abatido *big.Rat
	saldo   *big.Rat // nil quando o saldo segue na linha seguinte
	juros   bool     // linha de juros pendentes
}

// conta guarda o estado das parcelas enquanto os pagamentos são abatidos.
type conta struct {
	tab       *civel.Tabela
	imputacao string
	ordem     []*parcela
	abertos   map[int][]aberto
	linhas    map[int][]trecho
	excedente *big.Rat
	abatidos  []lancamento // o que cada pagamento quitou do débito
}

func novaConta(p pedido, tab *civel.Tabela) *conta {
	c := &conta{tab: tab, imputacao: p.imputacao, abertos: map[int][]aberto{}, linhas: map[int][]trecho{}, excedente: new(big.Rat)}
	for i := range p.parcelas {
		x := &p.parcelas[i]
		c.ordem = append(c.ordem, x)
		c.abertos[x.numero] = []aberto{{saldo: civel.Saldo{Descricao: x.descricao, Valor: x.valor,
			InicioCorrecao: x.inicioCorrecao, InicioJuros: x.inicioJuros}}}
	}
	// imputação sem indicação: na dívida vencida em primeiro lugar (CC art. 355)
	slices.SortStableFunc(c.ordem, func(a, b *parcela) int { return a.dataBase.Compare(b.dataBase) })
	return c
}

// pagar abate o pagamento parcela a parcela, da mais antiga, até acabar o valor.
func (c *conta) pagar(pg lancamento) error {
	resto := new(big.Rat).Set(pg.valor)
	for _, x := range c.ordem {
		if resto.Sign() == 0 {
			break
		}
		if err := c.pagarParcela(x, pg.data, resto); err != nil {
			return fmt.Errorf("pagamento de %s: %w", dataBR(pg.data), err)
		}
	}
	c.excedente.Add(c.excedente, resto)
	c.abatidos = append(c.abatidos, lancamento{data: pg.data, valor: menos(pg.valor, resto)})
	return nil
}

// pagarParcela atualiza os saldos até a data, abate na ordem do CC 354 e reabre o que sobrou com termos na data.
func (c *conta) pagarParcela(x *parcela, data time.Time, resto *big.Rat) error {
	var as []civel.Atualizado
	for _, ab := range c.abertos[x.numero] {
		a, err := c.tab.Atualizar(ab.saldo, data)
		if err != nil {
			return fmt.Errorf("atualizar %s: %w", x.descricao, err)
		}
		as = append(as, a)
	}
	abatido := make([]*big.Rat, len(as))
	for i := range abatido {
		abatido[i] = new(big.Rat)
	}
	jurosRestantes, capitalRestante := new(big.Rat), new(big.Rat)
	for _, comp := range c.componentes(c.abertos[x.numero], as) {
		tirar := new(big.Rat).Set(menor(resto, comp.valor))
		resto.Sub(resto, tirar)
		abatido[comp.indice].Add(abatido[comp.indice], tirar)
		sobra := menos(comp.valor, tirar)
		if comp.capital {
			capitalRestante.Add(capitalRestante, sobra)
		} else {
			jurosRestantes.Add(jurosRestantes, sobra)
		}
	}
	for i, a := range as {
		c.linhas[x.numero] = append(c.linhas[x.numero], trecho{parcela: x, a: a, abatido: abatido[i], juros: c.abertos[x.numero][i].pendentes})
	}
	c.reabrir(x, data, capitalRestante, jurosRestantes)
	return nil
}
