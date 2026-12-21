package alimentos

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

// Valores das opções do formulário.
const (
	valorFixo           = "valor_fixo"
	percentualSM        = "percentual_salario_minimo"
	percentualRendiment = "percentual_rendimentos"
	ritoPrisao          = "prisao"
	ritoPenhora         = "penhora"
	ritoAmbos           = "ambos"
	jurosPrimeiro       = "juros_primeiro"
	capitalPrimeiro     = "capital"
)

// Tipos de campo do esquema CampoDoCalculo.
const (
	campoTexto      = "texto"
	campoInteiro    = "inteiro"
	campoMoeda      = "moeda"
	campoPercentual = "percentual"
	campoData       = "data"
	campoMes        = "mes"
	campoBooleano   = "booleano"
	campoOpcao      = "opcao"
	campoLista      = "lista"
)

func so(campo string, valores ...string) *motor.Condicao {
	return &motor.Condicao{Campo: campo, Valores: valores}
}

func grupoProcesso() motor.Grupo {
	return motor.Grupo{Chave: "processo", Titulo: "Dados do processo", Campos: []motor.Campo{
		{Chave: "numeroProcesso", Rotulo: "Número do processo", Tipo: campoTexto},
		{Chave: "vara", Rotulo: "Vara", Tipo: campoTexto},
		{Chave: "autor", Rotulo: "Alimentando (exequente)", Tipo: campoTexto},
		{Chave: "reu", Rotulo: "Alimentante (executado)", Tipo: campoTexto},
		{Chave: "dataNascimentoAlimentando", Rotulo: "Nascimento do alimentando", Tipo: campoData,
			Fonte: "CC, arts. 197, II, e 198, I", Ajuda: "com a data, a prescrição só corre a partir dos 18 anos"},
		{Chave: "vinculoAlimentante", Rotulo: "Alimentante é", Tipo: campoOpcao, Obrigatorio: true,
			Padrao: vinculoPoderFamiliar, Opcoes: []motor.Opcao{
				{Valor: vinculoPoderFamiliar, Rotulo: "Pai ou mãe com poder familiar: prazo dos 18 anos ou da emancipação",
					Fonte: "CC, arts. 197, II, 1.630 e 1.635"},
				{Valor: vinculoOutro, Rotulo: "Outro (avô, parente, pai destituído): prazo dos 16 anos",
					Fonte: "CC, art. 198, I, c/c art. 3º"},
			}},
		{Chave: "dataEmancipacao", Rotulo: "Emancipação ou outra extinção do poder familiar", Tipo: campoData,
			Condicao: so("vinculoAlimentante", vinculoPoderFamiliar), Fonte: "CC, art. 1.635"},
		{Chave: "tituloData", Rotulo: "Data do título (sentença, acordo ou decisão)", Tipo: campoData, Obrigatorio: true},
	}}
}

func grupoParametros() motor.Grupo {
	percentuais := []string{percentualSM, percentualRendiment}
	return motor.Grupo{Chave: "parametros", Titulo: "Parâmetros", Campos: []motor.Campo{
		{Chave: "modalidade", Rotulo: "Modalidade", Tipo: campoOpcao, Obrigatorio: true, Opcoes: []motor.Opcao{
			{Valor: valorFixo, Rotulo: "Valor fixo em reais"},
			{Valor: percentualSM, Rotulo: "Percentual do salário mínimo", Fonte: "Banco Central, SGS 1619"},
			{Valor: percentualRendiment, Rotulo: "Percentual dos rendimentos do alimentante"},
		}},
		{Chave: "valor", Rotulo: "Valor da prestação", Tipo: campoMoeda, Obrigatorio: true, Condicao: so("modalidade", valorFixo)},
		{Chave: "percentual", Rotulo: "Percentual fixado", Tipo: campoPercentual, Obrigatorio: true, Minimo: "0",
			Maximo: "100", Condicao: so("modalidade", percentuais...)},
		{Chave: "diaVencimento", Rotulo: "Dia do vencimento", Tipo: campoInteiro, Obrigatorio: true, Minimo: "1",
			Maximo: "31", Fonte: "CC, art. 397", Ajuda: "mês sem o dia: vence no último dia do mês"},
		{Chave: "inicio", Rotulo: "Início do período devido", Tipo: campoData, Obrigatorio: true, Minimo: "2003-01-11",
			Ajuda: "a primeira prestação é o primeiro vencimento a partir desta data"},
		{Chave: "fim", Rotulo: "Data final do cálculo", Tipo: campoData, Obrigatorio: true,
			Ajuda: "último vencimento cobrado e data até a qual os saldos são atualizados"},
		{Chave: "incide13", Rotulo: "Incide sobre o 13º salário", Tipo: campoBooleano, Condicao: so("modalidade", percentuais...),
			Fonte: "Tema 192 STJ", Ajuda: "vazio: sim em % dos rendimentos, não em % do salário mínimo; vence em dezembro"},
		{Chave: "incideFerias", Rotulo: "Incide sobre o 1/3 de férias", Tipo: campoBooleano,
			Condicao: so("modalidade", percentuais...), Fonte: "Tema 192 STJ",
			Ajuda: "vazio: sim em % dos rendimentos, não em % do salário mínimo"},
		{Chave: "mesFerias", Rotulo: "Mês das férias (1 a 12)", Tipo: campoInteiro, Minimo: "1", Maximo: "12",
			Condicao: so("modalidade", percentuais...), Ajuda: "obrigatório quando incide sobre as férias"},
	}}
}

func grupoLancamentos() motor.Grupo {
	return motor.Grupo{Chave: "lancamentos", Titulo: "Rendimentos e pagamentos", Campos: []motor.Campo{
		{Chave: "rendimentos", Rotulo: "Rendimentos mês a mês", Tipo: campoLista, MaxItens: maxCompetencias,
			Obrigatorio: true, Condicao: so("modalidade", percentualRendiment),
			Ajuda: "rendimento mensal sem 13º e férias: o 13º sai sobre o de dezembro e o terço sobre o do mês das férias",
			Itens: []motor.Campo{
				{Chave: "competencia", Rotulo: "Competência", Tipo: campoMes, Obrigatorio: true},
				{Chave: "valor", Rotulo: "Rendimento (base do título)", Tipo: campoMoeda, Obrigatorio: true},
			}},
		{Chave: "pagamentos", Rotulo: "Pagamentos feitos", Tipo: campoLista, MaxItens: maxPagamentos,
			Fonte: "CC, arts. 352 a 355", Ajuda: "sem indicação, vão na vencida mais antiga, juros antes do capital",
			Itens: []motor.Campo{
				{Chave: "data", Rotulo: "Data", Tipo: campoData, Obrigatorio: true},
				{Chave: "valor", Rotulo: "Valor pago", Tipo: campoMoeda, Obrigatorio: true},
				{Chave: "prestacaoIndicada", Rotulo: "Prestação indicada pelo alimentante", Tipo: campoMes,
					Fonte: "CC, art. 352"},
				{Chave: "imputacao", Rotulo: "Imputação neste pagamento", Tipo: campoOpcao, Padrao: jurosPrimeiro,
					Fonte: "CC, art. 354", Opcoes: []motor.Opcao{
						{Valor: jurosPrimeiro, Rotulo: "Juros primeiro, depois o capital", Fonte: "CC, art. 354"},
						{Valor: capitalPrimeiro, Rotulo: "Capital primeiro (estipulação ou quitação por conta do capital)",
							Fonte: "CC, art. 354, parte final"},
					}},
			}},
	}}
}

func grupoExecucao() motor.Grupo {
	return motor.Grupo{Chave: "execucao", Titulo: "Cumprimento de sentença", Campos: []motor.Campo{
		{Chave: "dataAjuizamento", Rotulo: "Ajuizamento do cumprimento (ou previsto)", Tipo: campoData,
			Fonte: "CPC, art. 528, §7º; Súmula 309 STJ", Ajuda: "vazio: a data final do cálculo"},
		{Chave: "rito", Rotulo: "Rito", Tipo: campoOpcao, Obrigatorio: true, Padrao: ritoAmbos, Opcoes: []motor.Opcao{
			{Valor: ritoAmbos, Rotulo: "Prisão (3 últimas e vincendas) e penhora (anteriores)", Fonte: "CPC, art. 528, §§7º e 8º"},
			{Valor: ritoPrisao, Rotulo: "Só prisão", Fonte: "CPC, art. 528, §7º; Súmula 309 STJ"},
			{Valor: ritoPenhora, Rotulo: "Só penhora", Fonte: "CPC, art. 528, §8º"},
		}},
		{Chave: "aplicarPrescricao", Rotulo: "Aplicar a prescrição", Tipo: campoBooleano, Padrao: true,
			Fonte: "CC, art. 206, §2º"},
		{Chave: "honorariosPrisao", Rotulo: "Honorários de 10% no rito da prisão", Tipo: campoBooleano, Padrao: false,
			Condicao: so("rito", ritoPrisao, ritoAmbos), Fonte: "STJ, REsp 2.256.184/DF",
			Ajuda: "só se não pagou em 3 dias; sem multa"},
		{Chave: "multaHonorariosPenhora", Rotulo: "Multa de 10% e honorários de 10% no rito da penhora",
			Tipo: campoBooleano, Padrao: false, Condicao: so("rito", ritoPenhora, ritoAmbos),
			Fonte: "CPC, art. 523, §1º, c/c art. 528, §8º", Ajuda: "só se escoado o prazo de 15 dias úteis"},
	}}
}

func grupoObservacoes() motor.Grupo {
	return motor.Grupo{Chave: "observacoes", Titulo: "Observações", Campos: []motor.Campo{
		{Chave: "observacoes", Rotulo: "Observações ao Caco", Tipo: campoTexto, Maximo: "4000",
			Ajuda: "até 4.000 caracteres; o Caco transforma em campos ou leva ao rodapé"},
	}}
}
