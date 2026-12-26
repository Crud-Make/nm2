package rescisao

import (
	"fmt"
	"strconv"
)

const fonteAviso = "Lei 12.506/2011 art. 1º e parágrafo único"

// aviso lança o aviso prévio (ou o desconto do pedido) e fixa a data projetada do contrato (trabalhista.md §2.2 A).
func (k *calculo) aviso() {
	k.projetada = dia(k.c.Dispensa)
	dias := DiasDeAviso(k.c.Admissao, k.c.Dispensa)
	switch {
	case k.c.Modalidade == PedidoDemissao:
		k.avisoDoPedido(dias)
	case k.r.avisoDoEmpregador && (k.c.Aviso == AvisoIndenizado || k.c.Aviso == AvisoDispensado):
		k.avisoIndenizado(dias)
	case k.r.avisoDoEmpregador:
		k.criterio("aviso_previo", "Aviso prévio", "trabalhado: pago com os salários, sem projeção", fonteAviso, true, true)
	default:
		k.criterio("aviso_previo", "Aviso prévio", "não devido nesta modalidade", k.r.fundamento, true, false)
	}
}

// avisoDoPedido: o empregado deve o aviso; se não cumpriu, o empregador desconta (CLT art. 487 §2º).
func (k *calculo) avisoDoPedido(proporcional int) {
	dias, escolha := diasDoAvisoDoPedido, "30 dias fixos"
	if k.e.AvisoPedidoDemissao == AvisoPedidoProporcional {
		dias, escolha = proporcional, fmt.Sprintf("proporcional: %d dias", proporcional)
	}
	k.criterio("aviso_pedido_demissao", "Aviso prévio no pedido de demissão", escolha,
		"trabalhista.md §8 #4; CLT art. 487 §2º", k.e.AvisoPedidoDemissao != AvisoPedidoProporcional, false)
	if k.c.Aviso != AvisoNaoCumprido {
		return
	}
	desconto := porDia(k.salario, dias)
	k.rescisoria(RubricaDescontoAviso, "Desconto do aviso prévio não cumprido pelo empregado",
		strconv.Itoa(dias)+" dias", desconto.Neg(desconto), indenizatoria, "CLT art. 487 §2º")
}

// avisoIndenizado lança o aviso e projeta o contrato (CLT art. 487 §1º; OJ 82 e 83 SDI-1).
func (k *calculo) avisoIndenizado(dias int) {
	qtd, projecao := strconv.Itoa(dias)+" dias", dias
	if k.r.fator.Cmp(rat(1)) != 0 {
		qtd = fmt.Sprintf("%s dias (metade de %d)", meioDia(dias), dias)
		projecao = dias / 2
		if k.c.Modalidade == Acordo484A && k.e.Projecao484A == Projecao484AIntegral {
			projecao = dias
		}
		k.criterioDaMetade(projecao)
	}
	k.criterio("dias_aviso", "Dias de aviso prévio", fmt.Sprintf("%d dias (30 + 3 por ano completo, até 90)", dias),
		fonteAviso, true, true)
	k.rescisoria(RubricaAvisoPrevio, "Aviso prévio indenizado", qtd, vezes(porDia(k.salario, dias), k.r.fator), soFGTS,
		fonteAviso+"; "+k.r.fundamento)
	k.projetada = k.projetada.AddDate(0, 0, projecao)
	k.criterio("projecao_aviso", "Projeção do aviso indenizado",
		fmt.Sprintf("%d dias: contrato até %s", projecao, k.projetada.Format("02/01/2006")),
		"CLT art. 487 §1º; OJ 82 e 83 SDI-1", true, false)
}

// criterioDaMetade registra quantos dias projetam no acordo (§8 #5) ou na culpa recíproca (Súmula 14).
func (k *calculo) criterioDaMetade(projecao int) {
	if k.c.Modalidade != Acordo484A {
		k.criterio("projecao_metade", "Projeção na culpa recíproca", fmt.Sprintf("metade dos dias (%d, sem fração)",
			projecao), "Súmula 14 TST", true, false)
		return
	}
	escolha := fmt.Sprintf("metade dos dias (%d, sem fração)", projecao)
	if k.e.Projecao484A == Projecao484AIntegral {
		escolha = fmt.Sprintf("dias integrais (%d)", projecao)
	}
	k.criterio("projecao_484A", "Projeção do aviso no acordo 484-A", escolha, "trabalhista.md §8 #5; CLT art. 484-A I a",
		k.e.Projecao484A != Projecao484AIntegral, false)
}

// meioDia escreve n/2 com vírgula quando sobra meio dia.
func meioDia(n int) string {
	if n%2 == 0 {
		return strconv.Itoa(n / 2)
	}
	return strconv.Itoa(n/2) + ",5"
}
