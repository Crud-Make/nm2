package alimentos

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Descrições das prestações.
const (
	descPensao = "Pensão"
	desc13     = "13º salário"
	descFerias = "1/3 de férias"
)

// imputacao é a parte de um pagamento que caiu numa prestação.
type imputacao struct {
	pagamento int
	data      time.Time
	valor     *big.Rat
}

// prestacao é uma linha do cronograma, com o que a imputação e a atualização acrescentam.
type prestacao struct {
	competencia      mes
	descricao        string
	vencimento       time.Time
	base, percentual *big.Rat
	devido           *big.Rat
	limite           time.Time
	prescrita        bool
	rito             string
	capital          civel.Saldo
	jurosPendentes   *big.Rat
	nominal, pago    *big.Rat
	imputacoes       []imputacao
	final            civel.Atualizado
}

// emAberto diz se ainda resta capital ou juros a pagar.
func (x *prestacao) emAberto() bool { return x.capital.Valor.Sign() > 0 || x.jurosPendentes.Sign() > 0 }

// vencimentos são as datas de vencimento do período: o dia escolhido de cada mês, entre o início e o fim.
func vencimentos(p pedido) []time.Time {
	var out []time.Time
	for m := mesDe(p.inicio); m <= mesDe(p.fim); m++ {
		if v := m.vencimento(p.dia); !v.Before(p.inicio) && !v.After(p.fim) {
			out = append(out, v)
		}
	}
	return out
}

// lerSalarioMinimo lê o salário mínimo dos meses de vencimento; mês sem valor recusa a conta (regra geral 4).
func lerSalarioMinimo(ctx context.Context, l motor.Leitor, vs []time.Time) (map[string]*big.Rat, error) {
	sm, err := l.Serie(ctx, motor.SerieSalarioMinimo, mesDe(vs[0]).String(), mesDe(vs[len(vs)-1]).String())
	if err != nil {
		return nil, fmt.Errorf("ler série %s: %w", motor.SerieSalarioMinimo, err)
	}
	var faltando []string
	for _, v := range vs {
		if _, ok := sm[mesDe(v).String()]; !ok {
			faltando = append(faltando, mesDe(v).String())
		}
	}
	if len(faltando) > 0 {
		return nil, &motor.ErroDeIndices{Faltando: []motor.Faltando{{Serie: motor.SerieSalarioMinimo, Meses: faltando}}}
	}
	return sm, nil
}

// cronograma gera as prestações (B.5, passo 1); sm é o salário mínimo por mês, só em % do SM.
func cronograma(p pedido, vs []time.Time, sm map[string]*big.Rat) ([]*prestacao, error) {
	var out []*prestacao
	for _, v := range vs {
		m := mesDe(v)
		base, err := baseDoMes(p, m, sm)
		if err != nil {
			return nil, err
		}
		out = append(out, nova(p, m, v, descPensao, base))
		if p.incide13 && m.mesDoAno() == time.December {
			out = append(out, nova(p, m, v, desc13, base))
		}
		if p.incideFerias && m.mesDoAno() == p.mesFerias {
			out = append(out, nova(p, m, v, descFerias, new(big.Rat).Quo(base, rat(3))))
		}
	}
	return out, nil
}

// baseDoMes é o salário mínimo ou o rendimento do mês; nil no valor fixo.
func baseDoMes(p pedido, m mes, sm map[string]*big.Rat) (*big.Rat, error) {
	switch p.modalidade {
	case percentualSM:
		return sm[m.String()], nil
	case percentualRendiment:
		r, ok := p.rendimentos[m]
		if !ok {
			return nil, erro("rendimentos", "falta o rendimento de "+m.String())
		}
		return r, nil
	}
	return nil, nil
}

func nova(p pedido, m mes, v time.Time, desc string, base *big.Rat) *prestacao {
	devido := p.valor
	if base != nil {
		devido = porcento(p.percentual, base)
	}
	devido = centavos(devido)
	return &prestacao{competencia: m, descricao: desc, vencimento: v, base: base, percentual: p.percentual,
		devido: devido, nominal: new(big.Rat).Set(devido), pago: new(big.Rat), jurosPendentes: new(big.Rat),
		capital: civel.Saldo{Descricao: desc + " " + m.String(), Valor: new(big.Rat).Set(devido),
			InicioCorrecao: v, InicioJuros: v}}
}
