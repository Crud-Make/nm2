package alimentos

import (
	"math/big"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// avisoFixo é a regra geral 7 da spec 094.
const avisoFixo = "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar"

// situacaoDoTipo: sem exemplo oficial para alimentos (civel-e-alimentos.md B.7), o tipo sai em conferência.
const situacaoDoTipo = "em_conferencia"

// percentualEncargo é a multa e os honorários de 10% (CPC 523 §1º; REsp 2.256.184/DF no rito da prisão).
var percentualEncargo = rat(10)

var fundamentos = []string{
	"CC, arts. 197, II, 198, I, 206, §2º, 352 a 355, 389, 397 e 406 (Lei 14.905/2024)",
	"CPC, arts. 523, §1º, e 528, §§3º, 7º e 8º",
	"Súmula 309 STJ; Tema 192 STJ; STJ, REsp 2.256.184/DF",
	"Res. CMN 5.171/2024; Tema 1.368 STJ",
}

// somas são os totais da conta, com cada linha já arredondada no centavo; devido e pago contam também as prescritas.
type somas struct {
	devido, pago, prisao, penhora, prescrito *big.Rat
	abertas, prescritas                      int
}

func (c conta) somar() somas {
	so := somas{devido: new(big.Rat), pago: new(big.Rat), prisao: new(big.Rat), penhora: new(big.Rat),
		prescrito: new(big.Rat)}
	for _, x := range c.ps {
		so.devido.Add(so.devido, x.devido)
		so.pago.Add(so.pago, centavos(x.pago))
		if x.prescrita {
			so.prescritas++
			so.prescrito.Add(so.prescrito, centavos(x.nominal))
			continue
		}
		if x.emAberto() {
			so.abertas++
		}
		switch x.rito {
		case ritoPrisao:
			so.prisao.Add(so.prisao, centavos(atualizado(x)))
		case ritoPenhora:
			so.penhora.Add(so.penhora, centavos(atualizado(x)))
		}
	}
	return so
}

// atualizado é o saldo na data final: capital corrigido com juros, mais juros de pagamento parcial não pagos.
func atualizado(x *prestacao) *big.Rat {
	if !x.emAberto() {
		return new(big.Rat)
	}
	return soma(x.final.Total, x.jurosPendentes)
}

func (c conta) resultado(indices []motor.Indice, sm map[string]*big.Rat) motor.Resultado {
	return motor.Resultado{Tipo: tipoCalculo, VersaoRegras: versaoRegras, Titulo: "Pensão alimentícia em atraso",
		DataBase: formatar(c.p.fim), Situacao: situacaoDoTipo, Resumo: c.resumo(c.somar()),
		Tabelas:   []motor.Tabela{c.tabelaPrestacoes(), c.tabelaPrescritas(), c.tabelaPagamentos()},
		Criterios: c.criterios(), Indices: c.indices(indices, sm), Avisos: c.avisos(),
		Fundamentos: slices.Clone(fundamentos)}
}

// encargos são os honorários e a multa de cada bloco (B.5, passo 6).
func (c conta) encargos(so somas) (honPrisao, honPenhora, multa *big.Rat) {
	honPrisao, honPenhora, multa = new(big.Rat), new(big.Rat), new(big.Rat)
	if c.p.honorariosPrisao {
		honPrisao = centavos(porcento(percentualEncargo, so.prisao))
	}
	if c.p.multaPen {
		honPenhora = centavos(porcento(percentualEncargo, so.penhora))
		multa = centavos(porcento(percentualEncargo, so.penhora))
	}
	return honPrisao, honPenhora, multa
}

func (c conta) resumo(so somas) []motor.Item {
	honPrisao, honPenhora, multa := c.encargos(so)
	adimplido := new(big.Rat)
	if so.devido.Sign() > 0 {
		adimplido = new(big.Rat).Quo(new(big.Rat).Mul(so.pago, rat(100)), so.devido)
	}
	item := func(chave, rotulo string, v *big.Rat) motor.Item {
		return motor.Item{Chave: chave, Rotulo: rotulo, Valor: moeda(v), Tipo: motor.ValorMoeda}
	}
	itens := []motor.Item{
		item("totalDevido", "Total devido (nominal)", so.devido), item("totalPago", "Total pago", so.pago),
		{Chave: "percentualAdimplido", Rotulo: "Adimplido", Valor: texto(adimplido, 2), Tipo: motor.ValorPercentual},
		{Chave: "prestacoesEmAberto", Rotulo: "Prestações em aberto", Valor: itoa(so.abertas), Tipo: motor.ValorInteiro},
		item("saldoPrisao", "Saldo atualizado PRISÃO", so.prisao),
		item("saldoPenhora", "Saldo atualizado PENHORA", so.penhora),
		item("honorariosPrisao", "Honorários PRISÃO (10%)", honPrisao),
		item("honorariosPenhora", "Honorários PENHORA (10%)", honPenhora),
		item("honorarios", "Honorários", soma(honPrisao, honPenhora)), item("multa", "Multa PENHORA (10%)", multa),
		{Chave: "totalExecutar", Rotulo: "Total a executar", Tipo: motor.ValorMoeda, Destaque: true,
			Valor: moeda(soma(so.prisao, so.penhora, honPrisao, honPenhora, multa))},
		{Chave: "prestacoesPrescritas", Rotulo: "Prestações prescritas", Valor: itoa(so.prescritas), Tipo: motor.ValorInteiro},
		item("valorPrescrito", "Saldo prescrito (nominal, fora do total)", so.prescrito),
	}
	if c.sobra.Sign() > 0 {
		itens = append(itens, item("pagamentoNaoImputado", "Pago a mais, sem prestação a abater", c.sobra))
	}
	return itens
}

func (c conta) avisos() []string {
	out := []string{avisoFixo}
	if c.p.rito == ritoPrisao {
		out = append(out, "Só o rito da prisão foi pedido: as prestações anteriores às 3 últimas ficam fora do total.")
	}
	if c.sobra.Sign() > 0 {
		out = append(out, "Há pagamento maior que o devido; a sobra não foi abatida de nenhuma prestação.")
	}
	if !c.p.prescricao {
		out = append(out, "A prescrição não foi aplicada, por escolha do advogado.")
	}
	return out
}
