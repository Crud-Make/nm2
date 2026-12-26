package trabalhista

import (
	"slices"
	"strconv"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// tabelaINSS é a memória do INSS do empregado por competência (Súmula 368, III).
func (c conta) tabelaINSS() motor.Tabela {
	colunas := []motor.Coluna{{Chave: "competencia", Rotulo: "Competência", Tipo: motor.ValorTexto},
		{Chave: "deferido", Rotulo: "Deferido", Tipo: motor.ValorMoeda, Somar: true},
		{Chave: "jaPago", Rotulo: "Já pago no mês", Tipo: motor.ValorMoeda},
		{Chave: "base", Rotulo: "Base (até o teto)", Tipo: motor.ValorMoeda},
		{Chave: "devido", Rotulo: "INSS devido", Tipo: motor.ValorMoeda},
		{Chave: "jaRetido", Rotulo: "Já retido", Tipo: motor.ValorMoeda},
		{Chave: "desconto", Rotulo: "Desconto", Tipo: motor.ValorMoeda, Somar: true},
		{Chave: "atualizado", Rotulo: "Atualizado", Tipo: motor.ValorMoeda, Somar: true},
		{Chave: "tabela", Rotulo: "Tabela", Tipo: motor.ValorTexto}}
	var linhas []map[string]*string
	for _, x := range c.liq.INSS {
		linhas = append(linhas, map[string]*string{"competencia": motor.Texto(x.Competencia),
			"deferido": motor.Texto(moeda(x.Deferido)), "jaPago": motor.Texto(moeda(x.JaPago)),
			"base": motor.Texto(moeda(x.Base)), "devido": motor.Texto(moeda(x.Devido)),
			"jaRetido": motor.Texto(moeda(x.JaRetido)), "desconto": motor.Texto(moeda(x.Desconto)),
			"atualizado": motor.Texto(moeda(x.Atualizado)), "tabela": vazioNulo(x.Tabela)})
	}
	return montar("inss", "INSS do empregado por competência", colunas, linhas, motor.MarcaNormal)
}

// tabelaIRRF é a memória do RRA (art. 12-A): a conta normal e a do 13º.
func (c conta) tabelaIRRF() motor.Tabela {
	colunas := []motor.Coluna{{Chave: "conta", Rotulo: "Conta", Tipo: motor.ValorTexto},
		{Chave: "meses", Rotulo: "Meses", Tipo: motor.ValorInteiro},
		{Chave: "tributavel", Rotulo: "Tributável (sem juros)", Tipo: motor.ValorMoeda},
		{Chave: "inss", Rotulo: "INSS", Tipo: motor.ValorMoeda},
		{Chave: "honorarios", Rotulo: "Honorários", Tipo: motor.ValorMoeda},
		{Chave: "dependentes", Rotulo: "Dependentes", Tipo: motor.ValorMoeda},
		{Chave: "base", Rotulo: "Base", Tipo: motor.ValorMoeda},
		{Chave: "reducao", Rotulo: "Redução (Lei 15.270/2025)", Tipo: motor.ValorMoeda},
		{Chave: "imposto", Rotulo: "IRRF", Tipo: motor.ValorMoeda, Somar: true},
		{Chave: "tabela", Rotulo: "Tabela", Tipo: motor.ValorTexto}}
	var linhas []map[string]*string
	for _, x := range c.liq.IRRF {
		linhas = append(linhas, map[string]*string{"conta": motor.Texto(x.Rotulo),
			"meses": motor.Texto(strconv.Itoa(x.Meses)), "tributavel": motor.Texto(moeda(x.Tributavel)),
			"inss": motor.Texto(moeda(x.INSS)), "honorarios": motor.Texto(moeda(x.Honorarios)),
			"dependentes": motor.Texto(moeda(x.Dependentes)), "base": motor.Texto(moeda(x.Base)),
			"reducao": motor.Texto(moeda(x.Reducao)), "imposto": motor.Texto(moeda(x.Imposto)), "tabela": vazioNulo(x.Tabela)})
	}
	return montar("irrf", "IRRF pelo RRA (art. 12-A)", colunas, linhas, motor.MarcaNormal)
}

// todosOsCriterios junta os critérios das peças (sem repetir chave) e põe os do §8 que nenhuma peça registrou,
// para todo ponto de divergência aparecer no quadro (regra geral 5).
func (c conta) todosOsCriterios() []motor.Criterio {
	var out []motor.Criterio
	for _, cr := range slices.Concat(c.criterios, c.liq.Criterios, []motor.Criterio{criterioINSSDaRescisao}) {
		if !slices.ContainsFunc(out, func(x motor.Criterio) bool { return x.Chave == cr.Chave }) {
			out = append(out, cr)
		}
	}
	for _, d := range decisoes {
		registrada := func(x motor.Criterio) bool { return x.Chave == d.chave || x.Chave == naPeca[d.chave] }
		if !c.vale(d.condicao) || slices.ContainsFunc(out, registrada) {
			continue
		}
		out = append(out, c.criterioDe(d))
	}
	return out
}

// criterioINSSDaRescisao: o saldo de salário já é parcela deferida, então o mês da dispensa não soma salário pago.
var criterioINSSDaRescisao = motor.Criterio{Chave: "inss_mes_rescisao", Rotulo: "INSS do mês da rescisão",
	Escolha: "base só com as parcelas deferidas", Fonte: "Súmula 368, III, TST; Lei 8.212, art. 28", Padrao: true}

// naPeca é a chave com que a peça registra a mesma decisão no quadro.
var naPeca = map[string]string{"prePosLei": "pre_pos_lei", "baseMulta477": "multa_477", "reflexoDSR": "jornada.reflexoDSR",
	"prescricaoBienal": "prescricao_bienal", "irrf": "irrf", "avisoPedidoDemissao": "aviso_pedido_demissao",
	"projecao484A": "projecao_metade", "multa467Inclui40": "multa_467", "baseInsalubridade": "jornada.insalubridade"}

// criterioDe é a linha do quadro para a escolha feita no formulário (vazio é o padrão).
func (c conta) criterioDe(d decisao) motor.Criterio {
	escolhido := c.escolhido(d.chave)
	op := d.opcoes[0]
	for _, o := range d.opcoes {
		if o.Valor == escolhido {
			op = o
		}
	}
	return motor.Criterio{Chave: d.chave, Rotulo: d.rotulo, Escolha: op.Rotulo, Fonte: op.Fonte,
		Padrao: op.Valor == d.opcoes[0].Valor}
}

// escolhido é o valor da decisão no formulário.
func (c conta) escolhido(chave string) string {
	f := c.p.f
	return map[string]string{"prePosLei": f.PrePosLei, "avisoPedidoDemissao": f.AvisoPedidoDemissao,
		"projecao484A": f.Projecao484A, "baseMulta477": f.BaseMulta477, "multa467Inclui40": f.Multa467Inclui40,
		"reflexoDSR": f.ReflexoDSR, "baseInsalubridade": f.BaseInsalubridade, "inssPatronal": f.InssPatronal,
		"irrf": f.IRRF, "prescricaoBienal": f.PrescricaoBienal, "proRata": f.ProRata}[chave]
}

// vale diz se a condição da decisão é verdadeira no pedido (decisão fora de bloco ligado não vai ao quadro).
func (c conta) vale(cond *motor.Condicao) bool {
	if cond == nil {
		return true
	}
	f := c.p.f
	atual := map[string]string{"regime": c.p.opcoes.Regime, "modalidadeRescisao": c.p.contrato.Modalidade,
		"pedidoMulta467": strconv.FormatBool(f.PedidoMulta467), "pedidoHorasExtras": strconv.FormatBool(f.PedidoHorasExtras),
		"pedidoInsalubridade": strconv.FormatBool(f.PedidoInsalubridade)}[cond.Campo]
	return slices.Contains(cond.Valores, atual)
}
