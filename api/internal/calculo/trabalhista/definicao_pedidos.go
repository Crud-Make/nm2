package trabalhista

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

// Formas de informar as horas extras.
const (
	porCompetencia = "por_competencia"
	porJornadaTipo = "jornada_tipo"
)

var opcoesFormaHE = []motor.Opcao{
	{Valor: porCompetencia, Rotulo: "Quantidade por competência"},
	{Valor: porJornadaTipo, Rotulo: "Jornada-tipo (o sistema apura mês a mês)"},
}

func grupoPedidos() motor.Grupo {
	campos := []motor.Campo{{Chave: "pedidoHorasExtras", Rotulo: "Horas extras", Tipo: campoBooleano, Padrao: false,
		Fonte: "CF, art. 7º, XVI; CLT, art. 59"}}
	campos = append(campos, camposHorasExtras()...)
	campos = append(campos,
		motor.Campo{Chave: "pedidoIntervalo", Rotulo: "Intervalo intrajornada suprimido", Tipo: campoBooleano, Padrao: false,
			Fonte: "CLT, art. 71, §4º (Lei 13.467/2017)", Ajuda: "só o tempo suprimido, +50%, natureza indenizatória"},
		motor.Campo{Chave: "intervaloMinutos", Rotulo: "Minutos suprimidos por dia", Tipo: campoInteiro, Obrigatorio: true,
			Minimo: "1", Condicao: ligado("pedidoIntervalo")},
		motor.Campo{Chave: "pedidoAdicionalNoturno", Rotulo: "Adicional noturno", Tipo: campoBooleano, Padrao: false,
			Fonte: "CLT, art. 73"},
		motor.Campo{Chave: "noturno", Rotulo: "Trabalho noturno", Tipo: campoOpcao, Obrigatorio: true,
			Padrao: opcoesNoturno[0].Valor, Opcoes: opcoesNoturno, Condicao: ligado("pedidoAdicionalNoturno")},
		motor.Campo{Chave: "horasNoturnas", Rotulo: "Horas noturnas na jornada normal", Tipo: campoLista,
			MaxItens: maxCompetencias, Condicao: ligado("pedidoAdicionalNoturno"),
			Ajuda: "horas-relógio no horário noturno por mês; com a jornada-tipo, saem dela", Itens: []motor.Campo{
				{Chave: "competencia", Rotulo: "Competência", Tipo: campoMes, Obrigatorio: true},
				{Chave: "horas", Rotulo: "Horas (relógio)", Tipo: campoDecimal, Obrigatorio: true, Minimo: "0"},
			}},
	)
	campos = append(campos, camposAdicionais()...)
	return motor.Grupo{Chave: "pedidos", Titulo: "Pedidos", Campos: append(campos, camposMultas()...)}
}

func camposHorasExtras() []motor.Campo {
	he, tipo := ligado("pedidoHorasExtras"), so("formaHorasExtras", porJornadaTipo)
	return []motor.Campo{
		{Chave: "formaHorasExtras", Rotulo: "Como informar as horas", Tipo: campoOpcao, Obrigatorio: true,
			Padrao: porCompetencia, Condicao: he, Opcoes: opcoesFormaHE},
		{Chave: "horasExtras", Rotulo: "Horas extras por competência", Tipo: campoLista, MaxItens: maxCompetencias,
			Obrigatorio: true, Condicao: so("formaHorasExtras", porCompetencia),
			Ajuda: "HE 100%: domingos e feriados não compensados (Súmula 146 TST)", Itens: []motor.Campo{
				{Chave: "competencia", Rotulo: "Competência", Tipo: campoMes, Obrigatorio: true},
				{Chave: "he50", Rotulo: "HE 50% (horas)", Tipo: campoDecimal, Minimo: "0"},
				{Chave: "he100", Rotulo: "HE 100% (horas)", Tipo: campoDecimal, Minimo: "0"},
				{Chave: "heNoturnas", Rotulo: "HE noturnas (horas)", Tipo: campoDecimal, Minimo: "0",
					Condicao: ligado("pedidoAdicionalNoturno"), Ajuda: "horas extras no horário noturno (OJ 97 SDI-1)"},
			}},
		{Chave: "jornadaEntrada", Rotulo: "Entrada (hh:mm)", Tipo: campoTexto, Obrigatorio: true, Condicao: tipo},
		{Chave: "jornadaSaida", Rotulo: "Saída (hh:mm)", Tipo: campoTexto, Obrigatorio: true, Condicao: tipo},
		{Chave: "jornadaIntervalo", Rotulo: "Intervalo gozado (minutos)", Tipo: campoInteiro, Minimo: "0", Condicao: tipo},
		{Chave: "jornadaDiasPorSemana", Rotulo: "Dias trabalhados por semana", Tipo: campoInteiro, Obrigatorio: true,
			Minimo: "1", Maximo: "6", Condicao: tipo},
		{Chave: "percentualHE50", Rotulo: "Adicional das horas extras (%)", Tipo: campoPercentual, Padrao: "50",
			Minimo: "50", Condicao: he, Fonte: "CF, art. 7º, XVI", Ajuda: "norma coletiva pode fixar mais"},
		{Chave: "percentualHE100", Rotulo: "Adicional em domingos e feriados (%)", Tipo: campoPercentual, Padrao: "100",
			Minimo: "50", Condicao: he, Fonte: "Lei 605/1949, art. 9º; Súmula 146 TST"},
		{Chave: "divisor", Rotulo: "Divisor da hora", Tipo: campoInteiro, Minimo: "1", Condicao: he,
			Fonte: "Súmulas 124 e 431 TST", Ajuda: "vazio: pela jornada (220, 200, 180 ou 150)"},
		campoDecisao("reflexoDSR"),
		{Chave: "feriadosMunicipais", Rotulo: "Feriados municipais e estaduais", Tipo: campoLista, MaxItens: maxFeriados,
			Condicao: he, Ajuda: "vazio: só os feriados nacionais", Itens: []motor.Campo{
				{Chave: "data", Rotulo: "Data", Tipo: campoData, Obrigatorio: true},
				{Chave: "descricao", Rotulo: "Feriado", Tipo: campoTexto},
			}},
	}
}

func camposAdicionais() []motor.Campo {
	ins, per := ligado("pedidoInsalubridade"), ligado("pedidoPericulosidade")
	return []motor.Campo{
		{Chave: "pedidoInsalubridade", Rotulo: "Adicional de insalubridade", Tipo: campoBooleano, Padrao: false,
			Fonte: "CLT, art. 192"},
		{Chave: "grauInsalubridade", Rotulo: "Grau", Tipo: campoOpcao, Obrigatorio: true, Opcoes: opcoesGrau, Condicao: ins},
		{Chave: "inicioInsalubridade", Rotulo: "Início", Tipo: campoData, Condicao: ins, Ajuda: "vazio: a admissão"},
		{Chave: "fimInsalubridade", Rotulo: "Fim", Tipo: campoData, Condicao: ins, Ajuda: "vazio: a dispensa"},
		campoDecisao("baseInsalubridade"),
		{Chave: "pedidoPericulosidade", Rotulo: "Adicional de periculosidade (30% do salário-base)", Tipo: campoBooleano,
			Padrao: false, Fonte: "CLT, art. 193, §1º; Súmula 191 TST",
			Ajuda: "não cumula com a insalubridade no mesmo período (CLT, art. 193, §2º)"},
		{Chave: "inicioPericulosidade", Rotulo: "Início", Tipo: campoData, Condicao: per, Ajuda: "vazio: a admissão"},
		{Chave: "fimPericulosidade", Rotulo: "Fim", Tipo: campoData, Condicao: per, Ajuda: "vazio: a dispensa"},
	}
}

func camposMultas() []motor.Campo {
	dano := ligado("pedidoDanoMoral")
	return []motor.Campo{
		campoDecisao("baseMulta477"),
		{Chave: "mediaVariaveis", Rotulo: "Média mensal das parcelas variáveis", Tipo: campoMoeda, Obrigatorio: true,
			Condicao: so("baseMulta477", "remuneracao"), Ajuda: "só para a base da multa do art. 477"},
		{Chave: "pedidoMulta467", Rotulo: "Multa do art. 467", Tipo: campoBooleano, Padrao: false, Fonte: "CLT, art. 467",
			Ajuda: "rescisórias incontroversas não pagas na primeira audiência"},
		campoDecisao("multa467Inclui40"),
		{Chave: "pedidoDiferencasFGTS", Rotulo: "Diferenças de FGTS do contrato e multa", Tipo: campoBooleano,
			Padrao: false, Fonte: "Lei 8.036/1990, arts. 15 e 18"},
		{Chave: "pedidoDanoMoral", Rotulo: "Danos morais", Tipo: campoBooleano, Padrao: false},
		{Chave: "valorDanoMoral", Rotulo: "Valor arbitrado", Tipo: campoMoeda, Obrigatorio: true, Condicao: dano},
		{Chave: "dataArbitramento", Rotulo: "Data do arbitramento", Tipo: campoData, Obrigatorio: true, Condicao: dano,
			Ajuda: "atualizado desde o ajuizamento (ADC 58); a data marca o valor arbitrado"},
	}
}
