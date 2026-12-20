package civelatualizacao

import (
	"fmt"
	"slices"
	"time"
)

func validarLancamentos(p *pedido) error {
	var err error
	if p.imputacao, err = opcao("imputacao", p.f.Imputacao, jurosPrimeiro, jurosPrimeiro, capitalPrimeiro); err != nil {
		return err
	}
	if p.pagamentos, err = lerLancamentos("pagamentos", p.f.Pagamentos, maxPagamentos, p.final); err != nil {
		return err
	}
	slices.SortStableFunc(p.pagamentos, func(a, b lancamento) int { return a.data.Compare(b.data) })
	p.custas, err = lerLancamentos("custas", p.f.Custas, maxCustas, p.final)
	return err
}

func lerLancamentos(chave string, fs []lancamentoForm, limite int, final time.Time) ([]lancamento, error) {
	if len(fs) > limite {
		return nil, erro(chave, fmt.Sprintf("até %d lançamentos", limite))
	}
	out := make([]lancamento, 0, len(fs))
	for i, f := range fs {
		campo := func(c string) string { return fmt.Sprintf("%s[%d].%s", chave, i, c) }
		v, err := positivo(campo("valor"), f.Valor)
		if err != nil {
			return nil, err
		}
		d, err := dataNoPeriodo(campo("data"), f.Data, final)
		if err != nil {
			return nil, err
		}
		if d.IsZero() {
			return nil, erro(campo("data"), "obrigatório")
		}
		out = append(out, lancamento{data: d, valor: v})
	}
	return out, nil
}

func validarHonorarios(p *pedido) error {
	h, err := valorEm("honorariosPercentual", p.f.HonorariosPercentual)
	if err != nil {
		return err
	}
	if h != nil && (h.Sign() < 0 || h.Cmp(ratCem) > 0) {
		return erro("honorariosPercentual", "de 0 a 100")
	}
	p.honorarios = h
	if p.baseHon, err = opcao("honorariosBase", p.f.HonorariosBase, baseCondenacao, baseCondenacao, baseCausa); err != nil {
		return err
	}
	if p.baseHon != baseCausa || h == nil {
		return nil
	}
	causa, err := lerLancamentos("causa", []lancamentoForm{{Data: p.f.DataValorDaCausa, Valor: p.f.ValorDaCausa}}, 1, p.final)
	if err != nil {
		return erro("valorDaCausa", "informe o valor da causa e a data (base dos honorários)")
	}
	p.causa = &causa[0]
	return nil
}

func validar523(p *pedido) error {
	var err error
	if p.base523, err = opcao("base523", p.f.Base523, semHonorarios, semHonorarios, comHonorarios); err != nil {
		return err
	}
	if p.multa523 = p.f.Multa523; !p.multa523 {
		return nil
	}
	if p.intimacao, err = dataNoPeriodo("dataIntimacao", p.f.DataIntimacao, p.final); err != nil {
		return err
	}
	if p.intimacao.IsZero() {
		return erro("dataIntimacao", "obrigatória para a multa e os honorários do art. 523")
	}
	return nil
}
