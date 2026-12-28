package civelatualizacao

import (
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// avisoFixo é a regra geral 7 da spec 094.
const avisoFixo = "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar"

var fundamentos = []string{
	"CC arts. 389, par. ún., e 406, na redação da Lei 14.905/2024",
	"Resolução CMN 5.171/2024 (taxa legal)",
	"STJ, Tema Repetitivo 1.368 (SELIC nas dívidas civis até 29/08/2024)",
	"CC arts. 354, 355, 397 e 405; Súmulas 43, 54 e 362 do STJ",
	"CPC arts. 85 e 523",
}

// planilha junta o que foi calculado para montar o Resultado.
type planilha struct {
	p        pedido
	c        *conta
	e        encargos
	subtotal *big.Rat
	tab      *civel.Tabela
}

func (pl planilha) resultado() motor.Resultado {
	tabelas := []motor.Tabela{pl.tabelaParcelas()}
	if len(pl.e.custas) > 0 {
		tabelas = append(tabelas, pl.tabelaCustas())
	}
	return motor.Resultado{Tipo: tipoCalculo, VersaoRegras: versaoRegras, Titulo: "Atualização de débito judicial cível",
		DataBase: dataISO(pl.p.final), Situacao: "pronto", Resumo: pl.resumo(), Tabelas: tabelas,
		Criterios: pl.criterios(), Indices: pl.tab.Indices(), Avisos: pl.avisos(), Fundamentos: slices.Clone(fundamentos)}
}

func (pl planilha) resumo() []motor.Item {
	e := pl.e
	hon := "Honorários sucumbenciais"
	if pl.p.honorarios != nil {
		hon += " (" + strings.Replace(percentual(pl.p.honorarios), ".", ",", 1) + "%)"
	}
	item := func(chave, rotulo string, v *big.Rat) motor.Item {
		return motor.Item{Chave: chave, Rotulo: rotulo, Valor: moeda(v), Tipo: motor.ValorMoeda}
	}
	itens := []motor.Item{
		item("subtotal", "Subtotal (parcelas corrigidas + juros)", pl.subtotal),
		item("honorarios", hon, e.honorarios),
		item("multa523", "Multa do art. 523 (10%)", e.multa),
		item("honorarios523", "Honorários do art. 523 (10%)", e.hon523),
		item("custas", "Custas corrigidas", e.totalCustas),
	}
	total := item("total", "TOTAL", e.total(pl.subtotal))
	total.Destaque = true
	itens = append(itens, total, item("pagamentosAbatidos", "Pagamentos abatidos", pl.abatido()))
	if pl.c.excedente.Sign() > 0 {
		itens = append(itens, item("pagamentoExcedente", "Pagamento acima do débito (não abatido)", pl.c.excedente))
	}
	return itens
}

func (pl planilha) abatido() *big.Rat {
	t := new(big.Rat)
	for _, pg := range pl.p.pagamentos {
		t.Add(t, pg.valor)
	}
	return t.Sub(t, pl.c.excedente)
}

func (pl planilha) avisos() []string {
	out := []string{avisoFixo}
	if pl.p.multa523 && !pl.e.aplica523 {
		out = append(out, "Multa e honorários do art. 523 não incluídos: o prazo de 15 dias úteis vence em "+
			dataBR(pl.e.vencimento)+", e a data do cálculo não passou dele.")
	}
	if pl.e.foraDoPrazo.Sign() > 0 {
		out = append(out, "Pagamento depois do prazo do art. 523 ("+dataBR(pl.e.vencimento)+") não reduziu a base da multa e dos "+
			"honorários (CPC art. 523, §2º); a parte paga fora do prazo entra na base só com correção, sem juros.")
	}
	if pl.c.excedente.Sign() > 0 {
		out = append(out, "Os pagamentos passam do débito em R$ "+moeda(pl.c.excedente)+"; o excesso não foi abatido.")
	}
	for _, a := range pl.e.avisos {
		if !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out
}

func dataTexto(d time.Time) *string {
	if d.IsZero() {
		return nil
	}
	return motor.Texto(dataISO(d))
}
