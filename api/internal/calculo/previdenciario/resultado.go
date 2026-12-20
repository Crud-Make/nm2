package previdenciario

import (
	"math/big"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// avisoFixo é a regra geral 7 da spec 094.
const avisoFixo = "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar"

var fundamentos = []string{
	"Manual de Orientação de Procedimentos para os Cálculos na Justiça Federal (Res. CJF 990/2026)",
	"EC 113/2021, art. 3º, e EC 136/2025",
	"Tema 1.419 STF (ARE 1.557.312)",
	"Lei 8.213/91, arts. 40 e 41-A",
	"Súmulas 85, 111 e 204 do STJ",
	"Tema 1.207 STJ",
	"Lei 10.259/2001, art. 17",
}

// planilha junta o que foi calculado para montar o Resultado.
type planilha struct {
	p           pedido
	s           *series
	rendas      []rendaDoMes
	linhas      []linha
	atualizadas map[string]ParcelaAtualizada
}

// somas são os totais das parcelas não prescritas, com cada linha já cortada no centavo (D11).
type somas struct {
	principal, juros, total, prescrito *big.Rat
	prescritas                         int
	totais                             map[string]*big.Rat
}

func (c planilha) moeda(x *big.Rat) *big.Rat {
	if x == nil {
		return new(big.Rat)
	}
	return casas(x, 2, c.p.truncar)
}

func (c planilha) somar() somas {
	so := somas{principal: new(big.Rat), juros: new(big.Rat), total: new(big.Rat), prescrito: new(big.Rat),
		totais: map[string]*big.Rat{}}
	for _, l := range c.linhas {
		if l.prescrita {
			so.prescritas++
			so.prescrito.Add(so.prescrito, l.diferenca)
			continue
		}
		a := c.atualizadas[l.competencia]
		so.principal.Add(so.principal, c.moeda(a.Principal))
		so.juros.Add(so.juros, soma(c.moeda(a.JurosAte2021), c.moeda(a.JurosSELIC), c.moeda(a.JurosTaxaLegal)))
		t := c.moeda(a.Total)
		so.total.Add(so.total, t)
		so.totais[l.competencia] = t
	}
	return so
}

func (c planilha) resultado(salarioMinimo *big.Rat, indices []motor.Indice, avisos []string) motor.Resultado {
	so := c.somar()
	h := calcularHonorarios(c.p, c.linhas, so.totais)
	r := enquadrar(so.total, salarioMinimo, c.p.f.RenunciaExcedente)
	return motor.Resultado{Tipo: tipoCalculo, VersaoRegras: versaoRegras, Titulo: "Atrasados previdenciários",
		DataBase: c.p.conta.ultimoDia().Format(time.DateOnly), Situacao: "pronto",
		Resumo: c.resumo(so, h, r), Tabelas: []motor.Tabela{c.tabelaParcelas(), c.tabelaRenda()},
		Criterios: criteriosAdotados(c.p), Indices: c.indices(indices), Avisos: c.avisos(avisos),
		Fundamentos: slices.Clone(fundamentos)}
}

func (c planilha) resumo(so somas, h *honorarios, r rpv) []motor.Item {
	m := func(x *big.Rat) string { return texto(x, 2, c.p.truncar) }
	itens := []motor.Item{
		{Chave: "totalDevido", Rotulo: "Total devido", Valor: m(so.total), Tipo: motor.ValorMoeda, Destaque: true},
		{Chave: "principalCorrigido", Rotulo: "Principal corrigido", Valor: m(so.principal), Tipo: motor.ValorMoeda},
		{Chave: "juros", Rotulo: "Juros", Valor: m(so.juros), Tipo: motor.ValorMoeda},
		{Chave: "parcelasPrescritas", Rotulo: "Parcelas prescritas", Valor: itoa(so.prescritas), Tipo: motor.ValorInteiro},
		{Chave: "valorPrescrito", Rotulo: "Diferenças prescritas (nominal)", Valor: m(so.prescrito), Tipo: motor.ValorMoeda},
	}
	if h != nil {
		itens = append(itens,
			motor.Item{Chave: "baseHonorarios", Rotulo: "Base dos honorários (Súmula 111)", Valor: m(h.base), Tipo: motor.ValorMoeda},
			motor.Item{Chave: "honorarios", Rotulo: "Honorários sucumbenciais", Valor: m(h.valor), Tipo: motor.ValorMoeda})
	}
	itens = append(itens,
		motor.Item{Chave: "tetoRPV", Rotulo: "Teto da RPV (60 salários mínimos)", Valor: m(r.teto), Tipo: motor.ValorMoeda},
		motor.Item{Chave: "enquadramento", Rotulo: "Enquadramento", Valor: r.enquadramento, Tipo: motor.ValorTexto})
	if r.excedente.Sign() > 0 {
		itens = append(itens,
			motor.Item{Chave: "valorRequisitado", Rotulo: "Valor da RPV", Valor: m(r.requisitado), Tipo: motor.ValorMoeda},
			motor.Item{Chave: "excedenteRenunciado", Rotulo: "Excedente renunciado", Valor: m(r.excedente), Tipo: motor.ValorMoeda})
	}
	return itens
}

func (c planilha) avisos(doCalculo []string) []string {
	out := []string{avisoFixo}
	if c.p.soAposCitacao {
		out = append(out, "SELIC e taxa legal das parcelas anteriores à citação contam só após a citação (D7); "+
			"o Manual não tem regra expressa.")
	}
	for _, a := range doCalculo {
		if !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out
}
