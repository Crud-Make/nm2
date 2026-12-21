package trabalhista

import (
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/liquidacao"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/rescisao"
)

// rubricasRescisorias são as rubricas da peça rescisão (aba "Rescisórias", §9.3).
var rubricasRescisorias = map[string]bool{
	rescisao.RubricaSaldoSalario: true, rescisao.RubricaAvisoPrevio: true, rescisao.RubricaDescontoAviso: true,
	rescisao.RubricaDecimoTerceiro: true, rescisao.RubricaFeriasVencidas: true, rescisao.RubricaFeriasProporcionais: true,
	rescisao.RubricaTercoFerias: true, rescisao.RubricaIndenizacao479: true, rescisao.RubricaFGTSRescisorio: true,
	rescisao.RubricaDiferencasFGTS: true, rescisao.RubricaMultaFGTS: true, rescisao.RubricaMulta477: true,
	rescisao.RubricaMulta467: true, rescisao.RubricaDanoMoral: true,
}

var colunasRescisorias = []motor.Coluna{
	{Chave: "rubrica", Rotulo: "Rubrica", Tipo: motor.ValorTexto},
	{Chave: "quantidade", Rotulo: "Avos/dias", Tipo: motor.ValorTexto},
	{Chave: "fundamento", Rotulo: "Fundamento", Tipo: motor.ValorTexto},
	{Chave: "valor", Rotulo: "Valor", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "pago", Rotulo: "Pago TRCT", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "diferenca", Rotulo: "Diferença", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "vencimento", Rotulo: "Vencimento", Tipo: motor.ValorData},
	{Chave: "atualizado", Rotulo: "Atualizado", Tipo: motor.ValorMoeda, Somar: true},
}

// linhaRescisoria junta a verba e a linha negativa do TRCT da mesma rubrica.
type linhaRescisoria struct {
	rubrica, descricao, quantidade, fundamento, vencimento string
	valor, pago, atualizado                                *big.Rat
}

// tabelaRescisorias: uma linha por verba, na ordem da rescisão; o pago no TRCT (linha negativa) vai na primeira
// verba da mesma rubrica (§9.3).
func (c conta) tabelaRescisorias() motor.Tabela {
	var ordem []*linhaRescisoria
	primeira := map[string]*linhaRescisoria{}
	for i, x := range c.ps {
		if !rubricasRescisorias[x.Rubrica] || x.Valor.Sign() < 0 {
			continue
		}
		l := &linhaRescisoria{rubrica: x.Rubrica, descricao: x.Descricao, quantidade: x.Quantidade,
			fundamento: x.Fundamento, vencimento: formatar(x.Vencimento), valor: x.Valor, pago: new(big.Rat),
			atualizado: new(big.Rat)}
		if q, ok := c.liquidada(i); ok && !q.Prescrita {
			l.atualizado = q.Total
		}
		if primeira[x.Rubrica] == nil {
			primeira[x.Rubrica] = l
		}
		ordem = append(ordem, l)
	}
	for i, x := range c.ps {
		l := primeira[x.Rubrica]
		if x.Valor.Sign() >= 0 || l == nil {
			continue
		}
		l.pago = menos(l.pago, x.Valor)
		if q, ok := c.liquidada(i); ok && !q.Prescrita {
			l.atualizado = soma(l.atualizado, q.Total)
		}
	}
	linhas := make([]map[string]*string, 0, len(ordem))
	for _, l := range ordem {
		linhas = append(linhas, l.valores())
	}
	return montar("rescisorias", "Verbas rescisórias", colunasRescisorias, linhas, motor.MarcaNormal)
}

func (l *linhaRescisoria) valores() map[string]*string {
	if l.descricao == "" {
		l.descricao = l.rubrica
	}
	return map[string]*string{"rubrica": motor.Texto(l.descricao), "quantidade": vazioNulo(l.quantidade),
		"fundamento": vazioNulo(l.fundamento), "valor": motor.Texto(moeda(l.valor)), "pago": motor.Texto(moeda(l.pago)),
		"diferenca": motor.Texto(moeda(menos(l.valor, l.pago))), "vencimento": vazioNulo(l.vencimento),
		"atualizado": motor.Texto(moeda(l.atualizado))}
}

var colunasLiquidacao = []motor.Coluna{
	{Chave: "competencia", Rotulo: "Competência", Tipo: motor.ValorTexto},
	{Chave: "verba", Rotulo: "Verba", Tipo: motor.ValorTexto},
	{Chave: "vencimento", Rotulo: "Vencimento", Tipo: motor.ValorData},
	{Chave: "nominal", Rotulo: "Valor histórico", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "fator", Rotulo: "Fator de correção", Tipo: motor.ValorFator},
	{Chave: "correcao", Rotulo: "Correção", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "juros", Rotulo: "Juros", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "total", Rotulo: "Total atualizado", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "inss", Rotulo: "INSS empregado", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "irrf", Rotulo: "IRRF", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "fundamento", Rotulo: "Fundamento", Tipo: motor.ValorTexto},
}

// tabelaLiquidacao: cada parcela não prescrita, com correção, juros e descontos (§9.1).
func (c conta) tabelaLiquidacao() motor.Tabela {
	var linhas []map[string]*string
	for _, q := range c.liq.Parcelas {
		if q.Prescrita {
			continue
		}
		x := c.ps[q.Parcela]
		linhas = append(linhas, map[string]*string{"competencia": motor.Texto(x.Competencia),
			"verba": motor.Texto(x.Descricao), "vencimento": motor.Texto(formatar(x.Vencimento)),
			"nominal": motor.Texto(moeda(q.Nominal)), "fator": motor.Texto(texto(q.Fator, 9)),
			"correcao": motor.Texto(moeda(q.Correcao)), "juros": motor.Texto(moeda(q.Juros)),
			"total": motor.Texto(moeda(q.Total)), "inss": motor.Texto(moeda(q.INSS)), "irrf": motor.Texto(moeda(q.IRRF)),
			"fundamento": vazioNulo(x.Fundamento)})
	}
	return montar("liquidacao", "Liquidação por parcela", colunasLiquidacao, linhas, motor.MarcaNormal)
}

// tabelaPrescritas: as prescritas à parte, fora do total (cenário 27).
func (c conta) tabelaPrescritas() motor.Tabela {
	colunas := []motor.Coluna{colunasLiquidacao[0], colunasLiquidacao[1], colunasLiquidacao[2], colunasLiquidacao[3],
		{Chave: "motivo", Rotulo: "Prescrição", Tipo: motor.ValorTexto}}
	var linhas []map[string]*string
	for _, q := range c.liq.Parcelas {
		if !q.Prescrita {
			continue
		}
		x := c.ps[q.Parcela]
		linhas = append(linhas, map[string]*string{"competencia": motor.Texto(x.Competencia),
			"verba": motor.Texto(x.Descricao), "vencimento": motor.Texto(formatar(x.Vencimento)),
			"nominal": motor.Texto(moeda(x.Valor)), "motivo": motor.Texto(q.Motivo)})
	}
	return montar("prescritas", "Parcelas prescritas (fora do total)", colunas, linhas, motor.MarcaPrescrita)
}

// liquidada acha a parcela i na liquidação.
func (c conta) liquidada(i int) (liquidacao.Liquidada, bool) {
	for _, q := range c.liq.Parcelas {
		if q.Parcela == i {
			return q, true
		}
	}
	return liquidacao.Liquidada{}, false
}
