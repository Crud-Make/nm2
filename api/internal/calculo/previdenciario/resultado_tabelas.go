package previdenciario

import (
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func itoa(n int) string { return strconv.Itoa(n) }

var colunasParcelas = []motor.Coluna{
	{Chave: "competencia", Rotulo: "Competência", Tipo: motor.ValorMes},
	{Chave: "descricao", Rotulo: "Descrição", Tipo: motor.ValorTexto},
	{Chave: "devido", Rotulo: "Devido", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "recebido", Rotulo: "Recebido", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "diferenca", Rotulo: "Diferença", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "coeficiente", Rotulo: "Coeficiente de correção", Tipo: motor.ValorFator},
	{Chave: "principal", Rotulo: "Principal corrigido", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "jurosAte2021Pct", Rotulo: "Juros até 12/2021 (%)", Tipo: motor.ValorPercentual},
	{Chave: "selicPct", Rotulo: "SELIC (%)", Tipo: motor.ValorPercentual},
	{Chave: "taxaLegalPct", Rotulo: "Taxa legal (%)", Tipo: motor.ValorPercentual},
	{Chave: "jurosAte2021", Rotulo: "Juros até 12/2021", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "jurosSelic", Rotulo: "Juros SELIC", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "jurosTaxaLegal", Rotulo: "Juros taxa legal", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "total", Rotulo: "Total", Tipo: motor.ValorMoeda, Somar: true},
}

// tabelaParcelas: uma linha por competência; as prescritas saem marcadas, sem atualização e fora dos totais.
func (c planilha) tabelaParcelas() motor.Tabela {
	t := motor.Tabela{Chave: "parcelas", Titulo: "Parcelas", Colunas: colunasParcelas}
	totais := map[string]*big.Rat{}
	for _, col := range colunasParcelas {
		if col.Somar {
			totais[col.Chave] = new(big.Rat)
		}
	}
	for _, l := range c.linhas {
		v := c.valoresDaLinha(l)
		marca := motor.MarcaNormal
		if l.prescrita {
			marca = motor.MarcaPrescrita
		} else {
			for chave, tot := range totais {
				r, _ := new(big.Rat).SetString(*v[chave])
				tot.Add(tot, r)
			}
		}
		t.Linhas = append(t.Linhas, motor.Linha{Valores: v, Marca: marca})
	}
	t.Totais = map[string]*string{}
	for chave, tot := range totais {
		t.Totais[chave] = motor.Texto(texto(tot, 2, c.p.truncar))
	}
	return t
}

func (c planilha) valoresDaLinha(l linha) map[string]*string {
	m := func(x *big.Rat) *string { return motor.Texto(texto(c.moeda(x), 2, c.p.truncar)) }
	v := map[string]*string{"competencia": motor.Texto(l.competencia), "descricao": motor.Texto(l.descricao),
		"devido": m(l.devido), "recebido": m(l.recebido), "diferenca": m(l.diferenca)}
	if l.prescrita {
		for _, col := range colunasParcelas[5:] {
			v[col.Chave] = nil
		}
		return v
	}
	a := c.atualizadas[l.competencia]
	pct := func(x *big.Rat) *string { return motor.Texto(texto(zero(x), 2, c.p.truncar)) }
	v["coeficiente"] = motor.Texto(texto(zero(a.Coeficiente), 10, c.p.truncar))
	v["principal"], v["jurosAte2021"], v["jurosSelic"] = m(a.Principal), m(a.JurosAte2021), m(a.JurosSELIC)
	v["jurosTaxaLegal"], v["total"] = m(a.JurosTaxaLegal), m(a.Total)
	v["jurosAte2021Pct"], v["selicPct"], v["taxaLegalPct"] = pct(a.JurosAte2021Pct), pct(a.SELICPct), pct(a.TaxaLegalPct)
	return v
}

func zero(x *big.Rat) *big.Rat {
	if x == nil {
		return new(big.Rat)
	}
	return x
}

// tabelaRenda mostra a renda mês a mês: o reajuste de janeiro, a renda devida e o piso ou teto aplicado.
func (c planilha) tabelaRenda() motor.Tabela {
	t := motor.Tabela{Chave: "renda", Titulo: "Renda mensal devida", Colunas: []motor.Coluna{
		{Chave: "competencia", Rotulo: "Competência", Tipo: motor.ValorMes},
		{Chave: "reajuste", Rotulo: "Reajuste (%)", Tipo: motor.ValorPercentual},
		{Chave: "renda", Rotulo: "Renda devida", Tipo: motor.ValorMoeda},
		{Chave: "ajuste", Rotulo: "Piso/teto aplicado", Tipo: motor.ValorTexto},
	}}
	for _, r := range c.rendas {
		v := map[string]*string{"competencia": motor.Texto(r.m.String()), "reajuste": nil,
			"renda": motor.Texto(texto(r.mensal, 2, false)), "ajuste": nil}
		if r.reajuste != nil {
			v["reajuste"] = motor.Texto(texto(r.reajuste, 2, false))
		}
		if r.ajuste != "" {
			v["ajuste"] = motor.Texto(r.ajuste)
		}
		t.Linhas = append(t.Linhas, motor.Linha{Valores: v, Marca: motor.MarcaNormal})
	}
	return t
}

// indices junta as séries da atualização com o INPC do reajuste e o salário mínimo do piso e da RPV.
func (c planilha) indices(daAtualizacao []motor.Indice) []motor.Indice {
	out := append([]motor.Indice{}, daAtualizacao...)
	ini := mesDe(c.p.dib)
	proprios := []struct{ nome, rotulo, codigo string }{
		{motor.SerieINPC, "INPC (IBGE)", "188"}, {motor.SerieSalarioMinimo, "Salário mínimo", "1619"}}
	for _, q := range proprios {
		ind, ok := c.s.usados(q.nome, q.rotulo, q.codigo, ini, c.p.conta)
		if !ok {
			continue
		}
		out = juntarIndice(out, ind)
	}
	return out
}

// juntarIndice acrescenta os meses que faltam a uma série já listada, ou a série inteira.
func juntarIndice(lista []motor.Indice, ind motor.Indice) []motor.Indice {
	for i := range lista {
		if lista[i].Serie != ind.Serie {
			continue
		}
		ja := map[string]bool{}
		for _, v := range lista[i].Valores {
			ja[v.Mes] = true
		}
		for _, v := range ind.Valores {
			if !ja[v.Mes] {
				lista[i].Valores = append(lista[i].Valores, v)
			}
		}
		slices.SortFunc(lista[i].Valores, func(a, b motor.ValorDoMes) int { return strings.Compare(a.Mes, b.Mes) })
		return lista
	}
	return append(lista, ind)
}
