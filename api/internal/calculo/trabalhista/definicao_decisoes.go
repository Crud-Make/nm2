package trabalhista

import (
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/jornada"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/liquidacao"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/rescisao"
)

// decisao é um ponto que o advogado decide (trabalhista.md §8): a primeira opção é o padrão.
type decisao struct {
	chave, rotulo string
	condicao      *motor.Condicao
	opcoes        []motor.Opcao
}

// decisoes na ordem do §8; a fase pré-judicial segue a decisão 5 da spec 094 (TRT9, OJ EX SE 06).
var decisoes = []decisao{
	{chave: "prePosLei", rotulo: "Fase anterior ao ajuizamento, depois de 30/08/2024",
		condicao: so("regime", liquidacao.RegimeTST713), opcoes: []motor.Opcao{
			{Valor: liquidacao.PreIPCATR, Rotulo: "IPCA + juros da TR", Fonte: "TRT9, OJ EX SE 06, XVI; Lei 8.177, art. 39"},
			{Valor: liquidacao.PreIPCAETR, Rotulo: "IPCA-E + juros da TR (literal da SBDI-1)",
				Fonte: "TST, E-ED-RR-713-03.2010.5.04.0029"},
			{Valor: liquidacao.PreIPCATaxaLegal, Rotulo: "IPCA + taxa legal", Fonte: "CC, arts. 389 e 406 (Lei 14.905/2024)"},
		}},
	{chave: "avisoPedidoDemissao", rotulo: "Aviso no pedido de demissão", condicao: so("modalidadeRescisao", "pedido_demissao"),
		opcoes: []motor.Opcao{
			{Valor: rescisao.AvisoPedidoFixo30, Rotulo: "30 dias fixos (proporcionalidade só a favor do empregado)",
				Fonte: "Lei 12.506/2011"},
			{Valor: rescisao.AvisoPedidoProporcional, Rotulo: "Proporcional ao tempo de serviço", Fonte: "Lei 12.506/2011, art. 1º"},
		}},
	{chave: "projecao484A", rotulo: "Projeção do aviso no acordo do art. 484-A", condicao: so("modalidadeRescisao", "acordo_484A"),
		opcoes: []motor.Opcao{
			{Valor: rescisao.Projecao484AMetade, Rotulo: "Metade dos dias", Fonte: "CLT, art. 484-A, I, a"},
			{Valor: rescisao.Projecao484AIntegral, Rotulo: "Dias integrais", Fonte: "CLT, art. 487, §1º"},
		}},
	{chave: "baseMulta477", rotulo: "Base da multa do art. 477, §8º", opcoes: []motor.Opcao{
		{Valor: rescisao.BaseMulta477Salario, Rotulo: "Salário contratual", Fonte: "CLT, art. 477, §8º"},
		{Valor: rescisao.BaseMulta477Remuneracao, Rotulo: "Remuneração (com a média das variáveis)", Fonte: "CLT, art. 477, §8º"},
	}},
	{chave: "multa467Inclui40", rotulo: "Multa do art. 467 sobre a multa de 40%", condicao: ligado("pedidoMulta467"),
		opcoes: []motor.Opcao{
			{Valor: "sim", Rotulo: "Inclui a multa de 40%", Fonte: "CLT, art. 467"},
			{Valor: "nao", Rotulo: "Não inclui", Fonte: "CLT, art. 467"},
		}},
	{chave: "reflexoDSR", rotulo: "DSR sobre horas extras reflete nas demais verbas", condicao: ligado("pedidoHorasExtras"),
		opcoes: []motor.Opcao{
			{Valor: jornada.ReflexoDSRDesde2023, Rotulo: "Só das horas a partir de 20/03/2023", Fonte: "OJ 394 SDI-1 (nova redação)"},
			{Valor: jornada.ReflexoDSRNunca, Rotulo: "Nunca", Fonte: "OJ 394 SDI-1 (redação antiga)"},
			{Valor: jornada.ReflexoDSRSempre, Rotulo: "Sempre (se o título disser)", Fonte: "título"},
		}},
	{chave: "baseInsalubridade", rotulo: "Base da insalubridade", condicao: ligado("pedidoInsalubridade"),
		opcoes: []motor.Opcao{
			{Valor: jornada.BaseSalarioMinimo, Rotulo: "Salário mínimo", Fonte: "CLT, art. 192; Súmula Vinculante 4"},
			{Valor: jornada.BaseSalarioBase, Rotulo: "Salário-base (se o título ou a norma disser)", Fonte: "título"},
		}},
	{chave: "inssPatronal", rotulo: "Cota patronal do INSS", opcoes: []motor.Opcao{
		{Valor: liquidacao.PatronalMemoria, Rotulo: "Mostrar em memória separada", Fonte: "Lei 8.212, art. 22"},
		{Valor: liquidacao.PatronalOmitir, Rotulo: "Omitir"},
	}},
	{chave: "irrf", rotulo: "Imposto de renda", opcoes: []motor.Opcao{
		{Valor: liquidacao.IRRFRRA, Rotulo: "RRA (art. 12-A), sem juros na base", Fonte: "Lei 7.713, art. 12-A; OJ 400 SDI-1"},
		{Valor: liquidacao.IRRFSem, Rotulo: "Sem IR (estimativa bruta)"},
	}},
	{chave: "prescricaoBienal", rotulo: "Prescrição bienal", opcoes: []motor.Opcao{
		{Valor: liquidacao.BienalAlerta, Rotulo: "Apenas alertar", Fonte: "CF, art. 7º, XXIX; OJ 83 SDI-1"},
		{Valor: liquidacao.BienalAplicar, Rotulo: "Aplicar", Fonte: "CF, art. 7º, XXIX; CLT, art. 11"},
	}},
	{chave: "proRata", rotulo: "Mês incompleto (SELIC, TR e taxa legal)", opcoes: []motor.Opcao{
		{Valor: liquidacao.ProRataDie, Rotulo: "Pro rata die", Fonte: "Res. CMN 5.171/2024, art. 6º"},
		{Valor: liquidacao.ProRataMesCheio, Rotulo: "Mês cheio"},
	}},
}

// campoDecisao é o campo do formulário da decisão de chave, com o padrão marcado (regra geral 5).
func campoDecisao(chave string) motor.Campo {
	d := decisaoDe(chave)
	return motor.Campo{Chave: d.chave, Rotulo: d.rotulo, Tipo: campoOpcao, Obrigatorio: true, Padrao: d.opcoes[0].Valor,
		Opcoes: d.opcoes, Fonte: d.opcoes[0].Fonte, Condicao: d.condicao}
}

// decisaoDe acha a decisão; chave desconhecida é erro de programação, pego pelo teste do catálogo.
func decisaoDe(chave string) decisao {
	for _, d := range decisoes {
		if d.chave == chave {
			return d
		}
	}
	panic("decisão desconhecida: " + chave)
}
