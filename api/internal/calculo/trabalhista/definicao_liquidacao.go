package trabalhista

import (
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/liquidacao"
)

var opcoesRegime = []motor.Opcao{
	{Valor: liquidacao.RegimeTST713, Rotulo: "ADC 58 e SBDI-1: IPCA-E e TR antes do ajuizamento; SELIC até 29/08/2024; depois IPCA + taxa legal",
		Fonte: "STF, ADC 58/59; TST, E-ED-RR-713-03.2010.5.04.0029; Lei 14.905/2024"},
	{Valor: liquidacao.RegimeTitulo, Rotulo: "Índice e juros fixados no título", Fonte: "coisa julgada (regra geral 3)"},
}

var opcoesCorrecaoTitulo = []motor.Opcao{
	{Valor: liquidacao.IndiceIPCAE, Rotulo: "IPCA-E", Fonte: "Banco Central, SGS 10764"},
	{Valor: liquidacao.IndiceIPCA, Rotulo: "IPCA", Fonte: "Banco Central, SGS 433"},
	{Valor: liquidacao.IndiceINPC, Rotulo: "INPC", Fonte: "Banco Central, SGS 188"},
	{Valor: liquidacao.IndiceTR, Rotulo: "TR", Fonte: "Banco Central, SGS 7811"},
	{Valor: liquidacao.IndiceNenhum, Rotulo: "Sem correção"},
}

var opcoesJurosTitulo = []motor.Opcao{
	{Valor: liquidacao.JurosSELIC, Rotulo: "SELIC", Fonte: "Banco Central, SGS 4390"},
	{Valor: liquidacao.JurosLegal, Rotulo: "SELIC até 29/08/2024, depois taxa legal", Fonte: "CC, art. 406"},
	{Valor: liquidacao.JurosUm, Rotulo: "1% ao mês", Fonte: "CLT, art. 883"},
	{Valor: liquidacao.JurosMensal, Rotulo: "Outra taxa mensal"},
}

func grupoLiquidacao() motor.Grupo {
	titulo, rra := so("regime", liquidacao.RegimeTitulo), so("irrf", liquidacao.IRRFRRA)
	return motor.Grupo{Chave: "liquidacao", Titulo: "Parâmetros de liquidação", Campos: []motor.Campo{
		{Chave: "regime", Rotulo: "O título fixou índice e juros?", Tipo: campoOpcao, Obrigatorio: true,
			Padrao: liquidacao.RegimeTST713, Opcoes: opcoesRegime, Fonte: opcoesRegime[0].Fonte},
		campoDecisao("prePosLei"),
		{Chave: "correcaoTitulo", Rotulo: "Índice do título", Tipo: campoOpcao, Obrigatorio: true,
			Opcoes: opcoesCorrecaoTitulo, Condicao: titulo},
		{Chave: "jurosTitulo", Rotulo: "Juros do título", Tipo: campoOpcao, Obrigatorio: true, Opcoes: opcoesJurosTitulo,
			Condicao: titulo},
		{Chave: "jurosMensal", Rotulo: "Taxa mensal do título (%)", Tipo: campoPercentual, Obrigatorio: true, Minimo: "0",
			Condicao: so("jurosTitulo", liquidacao.JurosMensal)},
		{Chave: "prescricaoQuinquenal", Rotulo: "Aplicar a prescrição quinquenal", Tipo: campoBooleano, Padrao: true,
			Fonte: "CF, art. 7º, XXIX; Súmula 308, I, TST", Ajuda: "parcelas vencidas 5 anos antes do ajuizamento saem"},
		campoDecisao("prescricaoBienal"),
		{Chave: "deduzirINSS", Rotulo: "Deduzir o INSS do empregado", Tipo: campoBooleano, Padrao: true,
			Fonte: "Súmula 368 TST; Lei 8.212, art. 43"},
		campoDecisao("inssPatronal"),
		campoDecisao("irrf"),
		{Chave: "dependentes", Rotulo: "Dependentes para o IR", Tipo: campoInteiro, Minimo: "0", Condicao: rra},
		{Chave: "honorariosContratuais", Rotulo: "Honorários contratuais pagos pelo reclamante", Tipo: campoMoeda,
			Condicao: rra, Fonte: "Lei 7.713, art. 12-A, §2º", Ajuda: "dedução proporcional na base do RRA"},
		{Chave: "honorariosPercentual", Rotulo: "Honorários de sucumbência (%)", Tipo: campoPercentual, Obrigatorio: true,
			Padrao: "10", Minimo: "5", Maximo: "15", Fonte: "CLT, art. 791-A; OJ 348 SDI-1",
			Ajuda: "sobre o crédito apurado, sem deduzir INSS e IR"},
		campoDecisao("proRata"),
	}}
}
