package execucao

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

func grupoLancamentos() motor.Grupo {
	return motor.Grupo{Chave: "lancamentos", Titulo: "Detração, remição, faltas e fugas", Campos: []motor.Campo{
		{Chave: "detracoes", Rotulo: "Prisão provisória ou internação (detração)", Tipo: campoLista,
			MaxItens: maxLancamentos, Fonte: "CP art. 42; CPP art. 387, §2º", Ajuda: "períodos sobrepostos contam uma vez",
			Itens: []motor.Campo{
				{Chave: "de", Rotulo: "De", Tipo: campoData, Obrigatorio: true},
				{Chave: "ate", Rotulo: "Até", Tipo: campoData, Obrigatorio: true},
				bool0("outroProcesso", "Em outro processo", "", "só conta se algum fato desta execução é anterior à prisão"),
			}},
		campoRemicoes(),
		{Chave: "faltasGraves", Rotulo: "Faltas graves", Tipo: campoLista, MaxItens: maxLancamentos,
			Fonte: "LEP arts. 112, §6º, e 127; Súmulas 441 e 534 STJ", Itens: []motor.Campo{
				{Chave: "data", Rotulo: "Data da falta", Tipo: campoData, Obrigatorio: true},
				{Chave: "perdaRemicao", Rotulo: "Perda da remição", Tipo: campoOpcao, Padrao: perdaUmTerco,
					Fonte: "LEP art. 127", Opcoes: []motor.Opcao{
						{Valor: perdaUmTerco, Rotulo: "1/3 do tempo remido até a falta"},
						{Valor: perdaNenhuma, Rotulo: "Nenhuma"},
						{Valor: perdaInformada, Rotulo: "Dias fixados na decisão"},
					}},
				{Chave: "diasPerdidos", Rotulo: "Dias perdidos", Tipo: campoInteiro, Minimo: "0",
					Condicao: so("perdaRemicao", perdaInformada)},
			}},
		{Chave: "fugas", Rotulo: "Fugas e interrupções", Tipo: campoLista, MaxItens: maxLancamentos,
			Ajuda: "não contam como pena cumprida; lance a fuga também como falta grave, se reconhecida",
			Itens: []motor.Campo{
				{Chave: "evasao", Rotulo: "Evasão", Tipo: campoData, Obrigatorio: true},
				{Chave: "recaptura", Rotulo: "Recaptura", Tipo: campoData, Obrigatorio: true},
			}},
		{Chave: "progressoes", Rotulo: "Progressões já obtidas", Tipo: campoLista, MaxItens: 2,
			Fonte: "Súmula 491 STJ", Itens: []motor.Campo{
				{Chave: "data", Rotulo: "Data da decisão", Tipo: campoData, Obrigatorio: true},
			}},
	}}
}

func grupoCriterios() motor.Grupo {
	return motor.Grupo{Chave: "criterios", Titulo: "Critérios", Campos: []motor.Campo{
		{Chave: "modoDeContagem", Rotulo: "Contagem dos prazos", Tipo: campoOpcao, Padrao: modoCalendario,
			Opcoes: []motor.Opcao{
				{Valor: modoCalendario, Rotulo: "Calendário (meses e dias)", Fonte: "CP arts. 10 e 11; calculadora penal do CNJ"},
				{Valor: modoDias, Rotulo: "Dias corridos (ano 365, mês 30), não conferido no SEEU"},
			}, Ajuda: "o outro modo sai junto, como conferência"},
		{Chave: "baseProgressoes", Rotulo: "Data-base das progressões seguintes", Tipo: campoOpcao, Padrao: baseRequisito,
			Opcoes: []motor.Opcao{
				{Valor: baseRequisito, Rotulo: "Data em que o requisito foi cumprido"},
				{Valor: baseDecisao, Rotulo: "Data da decisão que deferiu (progressões já obtidas)"},
			}},
	}}
}

func grupoObservacoes() motor.Grupo {
	return motor.Grupo{Chave: "observacoes", Titulo: "Observações", Campos: []motor.Campo{
		{Chave: "observacoes", Rotulo: "Observações ao Caco", Tipo: campoTexto, Maximo: "4000",
			Ajuda: "até 4.000 caracteres; o Caco transforma em campos ou leva ao rodapé"},
	}}
}

func campoRemicoes() motor.Campo {
	return motor.Campo{Chave: "remicoes", Rotulo: "Remição", Tipo: campoLista, MaxItens: maxLancamentos,
		Fonte: "LEP arts. 126 a 128; Res. CNJ 391/2021", Itens: []motor.Campo{
			{Chave: "tipo", Rotulo: "Tipo", Tipo: campoOpcao, Padrao: remicaoDias, Opcoes: []motor.Opcao{
				{Valor: remicaoDias, Rotulo: "Dias já reconhecidos", Fonte: "LEP art. 126"},
				{Valor: remicaoTrabalho, Rotulo: "Dias de trabalho (1 a cada 3)", Fonte: "LEP art. 126, §1º, II"},
				{Valor: remicaoEstudo, Rotulo: "Horas de estudo (1 dia a cada 12 h)", Fonte: "LEP art. 126, §1º, I"},
				{Valor: remicaoLeitura, Rotulo: "Obras lidas (4 dias cada, até 12 por ano)", Fonte: "Res. CNJ 391/2021"},
			}},
			{Chave: "quantidade", Rotulo: "Quantidade", Tipo: campoInteiro, Obrigatorio: true, Minimo: "1"},
			{Chave: "data", Rotulo: "Data da remição", Tipo: campoData, Fonte: "LEP arts. 127 e 128",
				Ajuda: "vazio: anterior a qualquer falta grave; com falta grave, use a data do trabalho ou estudo, não a da decisão"},
		}}
}
