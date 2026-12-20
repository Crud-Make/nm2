package alimentos

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

var colunasPrestacoes = []motor.Coluna{
	{Chave: "competencia", Rotulo: "Competência", Tipo: motor.ValorMes},
	{Chave: "descricao", Rotulo: "Prestação", Tipo: motor.ValorTexto},
	{Chave: "vencimento", Rotulo: "Vencimento", Tipo: motor.ValorData},
	{Chave: "base", Rotulo: "Base (SM ou rendimento)", Tipo: motor.ValorMoeda},
	{Chave: "percentual", Rotulo: "%", Tipo: motor.ValorPercentual},
	{Chave: "devido", Rotulo: "Valor devido", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "pago", Rotulo: "Valor pago", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "dataPagamento", Rotulo: "Data pgto", Tipo: motor.ValorTexto},
	{Chave: "imputadoEm", Rotulo: "Imputado em", Tipo: motor.ValorTexto},
	{Chave: "saldoNominal", Rotulo: "Saldo nominal", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "fator", Rotulo: "Fator correção", Tipo: motor.ValorFator},
	{Chave: "saldoCorrigido", Rotulo: "Saldo corrigido", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "jurosPct", Rotulo: "Juros %", Tipo: motor.ValorPercentual},
	{Chave: "juros", Rotulo: "Juros R$", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "saldoAtualizado", Rotulo: "Saldo atualizado", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "situacao", Rotulo: "Situação", Tipo: motor.ValorTexto},
	{Chave: "rito", Rotulo: "Rito", Tipo: motor.ValorTexto},
}

var rotuloRito = map[string]string{ritoPrisao: "prisão", ritoPenhora: "penhora", "": "fora do pedido"}

// tabelaPrestacoes: as prestações não prescritas, com os totais das colunas de soma (B.6).
func (c conta) tabelaPrestacoes() motor.Tabela {
	var linhas []map[string]*string
	for _, x := range c.ps {
		if !x.prescrita {
			linhas = append(linhas, c.valores(x))
		}
	}
	return montar("prestacoes", "Prestações", colunasPrestacoes, linhas, motor.MarcaNormal)
}

// tabelaPrescritas: as prescritas à parte, fora do total (cenário 19).
func (c conta) tabelaPrescritas() motor.Tabela {
	colunas := []motor.Coluna{colunasPrestacoes[0], colunasPrestacoes[1], colunasPrestacoes[2], colunasPrestacoes[5],
		colunasPrestacoes[6], colunasPrestacoes[9], {Chave: "limite", Rotulo: "Prescreveu em", Tipo: motor.ValorData}}
	var linhas []map[string]*string
	for _, x := range c.ps {
		if x.prescrita {
			v := c.valores(x)
			v["limite"] = motor.Texto(formatar(x.limite))
			linhas = append(linhas, v)
		}
	}
	return montar("prescritas", "Prestações prescritas (fora do total)", colunas, linhas, motor.MarcaPrescrita)
}

func (c conta) valores(x *prestacao) map[string]*string {
	v := map[string]*string{"competencia": motor.Texto(x.competencia.String()), "descricao": motor.Texto(x.descricao),
		"vencimento": motor.Texto(formatar(x.vencimento)), "devido": motor.Texto(moeda(x.devido)),
		"pago": motor.Texto(moeda(x.pago)), "saldoNominal": motor.Texto(moeda(x.nominal)),
		"situacao": motor.Texto(situacao(x)), "rito": motor.Texto(rotuloRito[x.rito]),
		"saldoCorrigido": motor.Texto("0.00"), "juros": motor.Texto(moeda(x.jurosPendentes)),
		"saldoAtualizado": motor.Texto(moeda(atualizado(x)))}
	if x.base != nil {
		v["base"], v["percentual"] = motor.Texto(moeda(x.base)), motor.Texto(texto(x.percentual, 4))
	}
	var datas, onde []string
	for _, i := range x.imputacoes {
		datas = append(datas, formatar(i.data))
		onde = append(onde, fmt.Sprintf("%s em %s (pagamento %d)", moeda(i.valor), formatar(i.data), i.pagamento+1))
	}
	v["dataPagamento"], v["imputadoEm"] = texto0(strings.Join(datas, "; ")), texto0(strings.Join(onde, "; "))
	if x.final.Fator != nil && !x.prescrita && x.emAberto() {
		v["fator"], v["jurosPct"] = motor.Texto(texto(x.final.Fator, 6)), motor.Texto(texto(x.final.JurosPercentual, 4))
		v["saldoCorrigido"] = motor.Texto(moeda(x.final.Corrigido))
		v["juros"] = motor.Texto(moeda(soma(x.final.Juros, x.jurosPendentes)))
	}
	return v
}

func texto0(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func situacao(x *prestacao) string {
	switch {
	case x.prescrita:
		return "prescrita"
	case !x.emAberto():
		return "paga"
	case x.pago.Sign() > 0:
		return "parcial"
	}
	return "em aberto"
}

// montar junta as linhas e soma, sobre os valores já escritos no centavo, as colunas de soma.
func montar(chave, titulo string, colunas []motor.Coluna, linhas []map[string]*string, marca string) motor.Tabela {
	t := motor.Tabela{Chave: chave, Titulo: titulo, Colunas: colunas, Totais: map[string]*string{}}
	for _, col := range colunas {
		if !col.Somar {
			continue
		}
		tot := new(big.Rat)
		for _, l := range linhas {
			if s := l[col.Chave]; s != nil {
				r, _ := new(big.Rat).SetString(*s)
				tot.Add(tot, r)
			}
		}
		t.Totais[col.Chave] = motor.Texto(moeda(tot))
	}
	for _, l := range linhas {
		t.Linhas = append(t.Linhas, motor.Linha{Valores: l, Marca: marca})
	}
	return t
}
