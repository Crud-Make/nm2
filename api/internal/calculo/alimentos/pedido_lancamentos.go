package alimentos

import (
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"time"
)

func itoa(n int) string { return strconv.Itoa(n) }

// validarExtras resolve 13º e férias: padrão sim em % dos rendimentos (Tema 192), não nas demais.
func validarExtras(p *pedido) error {
	if p.modalidade == valorFixo {
		return nil
	}
	padrao := p.modalidade == percentualRendiment
	p.incide13, p.incideFerias = padrao, padrao
	if p.f.Incide13 != nil {
		p.incide13 = *p.f.Incide13
	}
	if p.f.IncideFerias != nil {
		p.incideFerias = *p.f.IncideFerias
	}
	m, err := inteiro("mesFerias", p.f.MesFerias, 1, 12, p.incideFerias)
	p.mesFerias = time.Month(m)
	return err
}

func validarRendimentos(p *pedido) error {
	if p.modalidade != percentualRendiment {
		return nil
	}
	if len(p.f.Rendimentos) > maxCompetencias {
		return erro("rendimentos", "até 600 competências")
	}
	p.rendimentos = make(map[mes]*big.Rat, len(p.f.Rendimentos))
	for i, r := range p.f.Rendimentos {
		campo := fmt.Sprintf("rendimentos[%d]", i)
		m, ok := lerMes(r.Competencia)
		if !ok {
			return erro(campo+".competencia", "mês inválido (AAAA-MM)")
		}
		if _, repetido := p.rendimentos[m]; repetido {
			return erro(campo+".competencia", "competência repetida")
		}
		v, ok := r.Valor.rat()
		switch {
		case !ok:
			return erro(campo+".valor", "valor inválido")
		case v == nil:
			return erro(campo+".valor", "obrigatório")
		case v.Sign() < 0:
			return erro(campo+".valor", "não pode ser negativo")
		}
		p.rendimentos[m] = v
	}
	return nil
}

// validarPagamentos lê a lista e a põe em ordem de data (B.5, passo 3), mantendo a ordem de quem empatar.
func validarPagamentos(p *pedido) error {
	if len(p.f.Pagamentos) > maxPagamentos {
		return erro("pagamentos", "até 1200 pagamentos")
	}
	for i, x := range p.f.Pagamentos {
		campo := fmt.Sprintf("pagamentos[%d]", i)
		d, err := data(campo+".data", x.Data, true)
		if err != nil {
			return err
		}
		if d.After(p.fim) {
			return erro(campo+".data", "posterior à data final do cálculo")
		}
		v, err := positivo(campo+".valor", x.Valor)
		if err != nil {
			return err
		}
		modo, err := opcao(campo+".imputacao", x.Imputacao, jurosPrimeiro, jurosPrimeiro, capitalPrimeiro)
		if err != nil {
			return err
		}
		pg := pago{ordem: i, data: d, valor: v, capital: modo == capitalPrimeiro}
		if x.PrestacaoIndicada != "" {
			m, ok := lerMes(x.PrestacaoIndicada)
			if !ok {
				return erro(campo+".prestacaoIndicada", "mês inválido (AAAA-MM)")
			}
			if m < mesDe(p.inicio) || m > mesDe(p.fim) {
				return erro(campo+".prestacaoIndicada", "fora do período devido")
			}
			pg.indicada, pg.temIndicada = m, true
		}
		p.pagamentos = append(p.pagamentos, pg)
	}
	slices.SortStableFunc(p.pagamentos, func(a, b pago) int { return a.data.Compare(b.data) })
	return nil
}

func validarExecucao(p *pedido) error {
	var err error
	if p.ajuizamento, err = data("dataAjuizamento", p.f.DataAjuizamento, false); err != nil {
		return err
	}
	if !p.ajuizamento.IsZero() && p.ajuizamento.Before(p.inicio) {
		return erro("dataAjuizamento", "anterior ao início do período devido")
	}
	if p.rito, err = opcao("rito", p.f.Rito, ritoAmbos, ritoAmbos, ritoPrisao, ritoPenhora); err != nil {
		return err
	}
	p.prescricao = p.f.AplicarPrescricao == nil || *p.f.AplicarPrescricao
	p.honorariosPrisao = p.f.HonorariosPrisao && p.rito != ritoPenhora
	p.multaPen = p.f.MultaHonorariosPenhora && p.rito != ritoPrisao
	return nil
}
