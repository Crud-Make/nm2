package alimentos

import (
	"fmt"
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
)

// atualizador leva um saldo até uma data (civel.Tabela.Atualizar; nos testes, uma conta de mentira).
type atualizador func(civel.Saldo, time.Time) (civel.Atualizado, error)

// imputar aplica os pagamentos em ordem de data (B.5, passo 3) e devolve o que sobrou sem prestação a abater.
func imputar(p pedido, ps []*prestacao, at atualizador) (*big.Rat, error) {
	sobra := new(big.Rat)
	for _, pg := range p.pagamentos {
		resto := new(big.Rat).Set(pg.valor)
		var err error
		for _, x := range ps {
			if pg.temIndicada && x.competencia == pg.indicada && resto.Sign() > 0 && podeReceber(p, x, pg.data) {
				if resto, err = abater(x, pg, resto, at); err != nil {
					return nil, err
				}
			}
		}
		for x := proxima(p, ps, pg.data); x != nil && resto.Sign() > 0; x = proxima(p, ps, pg.data) {
			if resto, err = abater(x, pg, resto, at); err != nil {
				return nil, err
			}
		}
		sobra.Add(sobra, resto)
	}
	return sobra, nil
}

func podeReceber(p pedido, x *prestacao, d time.Time) bool {
	return x.emAberto() && !prescritaEm(p, x, d)
}

// proxima é a vencida mais antiga em aberto (CC 355); sem vencida, a primeira a vencer.
func proxima(p pedido, ps []*prestacao, d time.Time) *prestacao {
	var futura *prestacao
	for _, x := range ps {
		if !podeReceber(p, x, d) {
			continue
		}
		if !x.vencimento.After(d) {
			return x
		}
		if futura == nil {
			futura = x
		}
	}
	return futura
}

// abater tira o pagamento da prestação: antes do vencimento, sem encargos; depois, atualiza até a data e paga
// primeiro os juros, depois o capital corrigido (CC 354), salvo o lançamento pedir o capital primeiro. O capital que resta passa a correr da data do pagamento.
func abater(x *prestacao, pg pago, resto *big.Rat, at atualizador) (*big.Rat, error) {
	d := pg.data
	if d.Before(x.vencimento) {
		v := minimo(resto, x.capital.Valor)
		x.capital.Valor = menos(x.capital.Valor, v)
		x.nominal = menos(x.nominal, v)
		x.registrar(pg, v)
		return menos(resto, v), nil
	}
	a, err := at(x.capital, d)
	if err != nil {
		return nil, fmt.Errorf("atualizar %s até %s: %w", x.capital.Descricao, formatar(d), err)
	}
	juros := soma(a.Juros, x.jurosPendentes)
	pj, pc := dividir(resto, juros, a.Corrigido, pg.capital)
	x.jurosPendentes = menos(juros, pj)
	novo := menos(a.Corrigido, pc)
	if a.Corrigido.Sign() > 0 {
		x.nominal = new(big.Rat).Quo(new(big.Rat).Mul(x.nominal, novo), a.Corrigido)
	}
	x.capital = civel.Saldo{Descricao: x.capital.Descricao, Valor: novo, InicioCorrecao: d, InicioJuros: d}
	x.registrar(pg, soma(pj, pc))
	return menos(resto, soma(pj, pc)), nil
}

func (x *prestacao) registrar(pg pago, v *big.Rat) {
	if v.Sign() > 0 {
		x.imputacoes = append(x.imputacoes, imputacao{pagamento: pg.ordem, data: pg.data, valor: v})
		x.pago = soma(x.pago, v)
	}
}

// dividir reparte o pagamento entre juros e capital: juros primeiro (CC 354), ou o capital, se o lançamento disser.
func dividir(resto, juros, capital *big.Rat, capitalPrimeiro bool) (pj, pc *big.Rat) {
	if capitalPrimeiro {
		pc = minimo(resto, capital)
		return minimo(menos(resto, pc), juros), pc
	}
	pj = minimo(resto, juros)
	return pj, minimo(menos(resto, pj), capital)
}

func minimo(a, b *big.Rat) *big.Rat {
	if a.Cmp(b) <= 0 {
		return new(big.Rat).Set(a)
	}
	return new(big.Rat).Set(b)
}
