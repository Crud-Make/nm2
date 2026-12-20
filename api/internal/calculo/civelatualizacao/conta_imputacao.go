package civelatualizacao

import (
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
)

// componente é uma parte do saldo que o pagamento pode quitar.
type componente struct {
	indice  int // posição do saldo aberto
	valor   *big.Rat
	capital bool
}

// componentes põe juros e capital na ordem da imputação: juros vencidos primeiro (CC 354) ou o capital primeiro.
func (c *conta) componentes(abs []aberto, as []civel.Atualizado) []componente {
	var juros, capital []componente
	for i, a := range as {
		if abs[i].pendentes {
			juros = append(juros, componente{indice: i, valor: a.Total})
			continue
		}
		juros = append(juros, componente{indice: i, valor: a.Juros})
		capital = append(capital, componente{indice: i, valor: a.Corrigido, capital: true})
	}
	if c.imputacao == capitalPrimeiro {
		return append(capital, juros...)
	}
	return append(juros, capital...)
}

// reabrir: o capital que sobrou segue com correção e juros desde o pagamento; os juros não pagos seguem só corrigidos,
// sem juros sobre juros.
func (c *conta) reabrir(x *parcela, data time.Time, capital, juros *big.Rat) {
	var novos []aberto
	if capital.Sign() > 0 {
		novos = append(novos, aberto{saldo: civel.Saldo{Descricao: x.descricao, Valor: capital,
			InicioCorrecao: depois(x.inicioCorrecao, data), InicioJuros: depois(x.inicioJuros, data)}})
	}
	if juros.Sign() > 0 {
		novos = append(novos, aberto{pendentes: true, saldo: civel.Saldo{Descricao: x.descricao + " — juros não pagos",
			Valor: juros, InicioCorrecao: depois(x.inicioCorrecao, data)}})
	}
	c.abertos[x.numero] = novos
}

// fechar leva cada saldo aberto até a data do cálculo: são as linhas que somam no subtotal.
func (c *conta) fechar(final time.Time) (*big.Rat, error) {
	subtotal := new(big.Rat)
	for _, x := range c.ordem {
		if ls := c.linhas[x.numero]; len(c.abertos[x.numero]) == 0 && len(ls) > 0 {
			ls[len(ls)-1].saldo = new(big.Rat) // parcela quitada
		}
		for _, ab := range c.abertos[x.numero] {
			a, err := c.tab.Atualizar(ab.saldo, final)
			if err != nil {
				return nil, err
			}
			c.linhas[x.numero] = append(c.linhas[x.numero], trecho{parcela: x, a: a, abatido: new(big.Rat), saldo: a.Total,
				juros: ab.pendentes})
			subtotal.Add(subtotal, a.Total)
		}
	}
	return subtotal, nil
}

func depois(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
