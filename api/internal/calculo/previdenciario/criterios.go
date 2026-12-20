package previdenciario

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

// criterio é um ponto de divergência do §6 de previdenciario.md, com o padrão marcado (regra geral 5).
type criterio struct {
	decisao, chave, rotulo, padrao string
	opcoes                         []motor.Opcao
}

var criteriosDoCalculo = []criterio{
	{"D1", "posAgosto2025", "Correção e juros desde set./2025", string(PosAgoManual), []motor.Opcao{
		{Valor: string(PosAgoManual), Rotulo: "INPC + taxa legal com dedução do INPC (Manual CJF 2026)",
			Fonte: "Manual CJF (Res. 990/2026), 4.3.1.1 e 4.3.2; Tema 1.419 STF (embargos)"},
		{Valor: string(PosAgoSELIC), Rotulo: "SELIC mantida após ago./2025",
			Fonte: "EC 113/2021, art. 3º (redação original), por força do título"},
		{Valor: string(PosAgoIPCAMais2), Rotulo: "IPCA + 2% a.a. limitado à SELIC",
			Fonte: "EC 113/2021, art. 3º, na redação da EC 136/2025"},
	}},
	{"D3", "termoInicialJuros", "Termo inicial dos juros", jurosDaCitacao, []motor.Opcao{
		{Valor: jurosDaCitacao, Rotulo: "Citação", Fonte: "Súmula 204 STJ; Manual CJF 4.3.2"},
		{Valor: jurosDoTitulo, Rotulo: "Outra data fixada no título", Fonte: "Coisa julgada (regra geral 3)"},
	}},
	{"D4", "proRataPontas", "Mês da DIB e último mês", proRata, []motor.Opcao{
		{Valor: proRata, Rotulo: "Pro rata dias/30", Fonte: "Lei 8.213/91: benefício devido a partir da DIB"},
		{Valor: integral, Rotulo: "Mês integral", Fonte: "Escolha do advogado"},
	}},
	{"D5", "primeiroReajuste", "Primeiro reajuste após a DIB", proRata, []motor.Opcao{
		{Valor: proRata, Rotulo: "Proporcional, INPC do mês da DIB a dezembro",
			Fonte: "Lei 8.213/91, art. 41-A; Portaria Interministerial MPS/MF anual, Anexo I"},
		{Valor: integral, Rotulo: "INPC cheio do ano anterior", Fonte: "Escolha do advogado"},
	}},
	{"D7", "jurosAntesDaCitacao", "SELIC e taxa legal em parcela anterior à citação", aposCitacao, []motor.Opcao{
		{Valor: aposCitacao, Rotulo: "Só após a citação", Fonte: "Súmula 204 STJ (sem regra expressa no Manual)"},
		{Valor: desdeCompetencia, Rotulo: "Desde a competência", Fonte: "Manual CJF 4.3.1.1, Nota 4"},
	}},
	{"D9", "honorariosMarco", "Base dos honorários", marcoSentenca, []motor.Opcao{
		{Valor: marcoSentenca, Rotulo: "Vencidas até a sentença", Fonte: "Súmula 111 STJ; Manual CJF 4.3.3, Nota 2"},
		{Valor: marcoAcordao, Rotulo: "Vencidas até o acórdão", Fonte: "Manual CJF 4.3.3, Nota 3"},
	}},
	{"D11", "arredondamento", "Arredondamento", truncar, []motor.Opcao{
		{Valor: truncar, Rotulo: "Truncar na 2ª casa em cada linha", Fonte: "Manual CJF 4.2.1, observação aos exemplos"},
		{Valor: arredondar, Rotulo: "Meio para cima", Fonte: "Escolha do advogado"},
	}},
	{"D13", "decimoAnoFinal", "13º no ano final", proporcional, []motor.Opcao{
		{Valor: proporcional, Rotulo: "Proporcional se o benefício cessou",
			Fonte: "Lei 8.213/91, art. 40; Lei 4.090/62, art. 1º, §2º"},
		{Valor: soDezembro, Rotulo: "Só em dezembro", Fonte: "Lei 8.213/91, art. 40, par. único"},
	}},
}

func grupoCriterios() motor.Grupo {
	campos := make([]motor.Campo, 0, len(criteriosDoCalculo)+3)
	for _, c := range criteriosDoCalculo {
		campos = append(campos, motor.Campo{Chave: c.chave, Rotulo: c.decisao + " · " + c.rotulo, Tipo: campoOpcao,
			Obrigatorio: true, Padrao: c.padrao, Opcoes: c.opcoes, Fonte: c.opcoes[0].Fonte})
		campos = append(campos, extrasDoCriterio(c.chave)...)
	}
	return motor.Grupo{Chave: "criterios", Titulo: "Critérios (o título fixou outro?)", Campos: campos}
}

// extrasDoCriterio são os campos que acompanham um critério (D3, D9, D10).
func extrasDoCriterio(chave string) []motor.Campo {
	switch chave {
	case "termoInicialJuros":
		return []motor.Campo{{Chave: "dataInicioJuros", Rotulo: "Início dos juros fixado no título", Tipo: campoData,
			Obrigatorio: true, Condicao: &motor.Condicao{Campo: chave, Valores: []string{jurosDoTitulo}}}}
	case "honorariosMarco":
		return []motor.Campo{
			{Chave: "dataAcordao", Rotulo: "Acórdão", Tipo: campoData, Obrigatorio: true,
				Condicao: &motor.Condicao{Campo: chave, Valores: []string{marcoAcordao}}},
			{Chave: "honorariosPercentual", Rotulo: "D9 · Honorários sucumbenciais (%)", Tipo: campoPercentual,
				Minimo: "0", Maximo: "100", Fonte: "Percentual do título; Súmula 111 STJ", Ajuda: "vazio: sem honorários"},
			{Chave: "renunciaExcedente", Rotulo: "D10 · Renúncia ao excedente da RPV", Tipo: campoBooleano,
				Padrao: false, Fonte: "Lei 10.259/2001, art. 17, §4º"},
		}
	}
	return nil
}

// criteriosAdotados é o quadro "Critérios adotados": um por decisão, com a escolha e a fonte (regra geral 5).
func criteriosAdotados(p pedido) []motor.Criterio {
	out := make([]motor.Criterio, 0, len(criteriosDoCalculo)+4)
	for _, c := range criteriosDoCalculo {
		v := escolhido(p, c)
		for _, o := range c.opcoes {
			if o.Valor == v {
				out = append(out, motor.Criterio{Chave: c.chave, Rotulo: c.decisao + " · " + c.rotulo,
					Escolha: o.Rotulo, Fonte: o.Fonte, Padrao: v == c.padrao,
					PorForcaDoTitulo: v == jurosDoTitulo || v == string(PosAgoSELIC)})
			}
		}
	}
	return append(out, criteriosFixos(p)...)
}
