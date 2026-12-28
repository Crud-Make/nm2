package previdenciario

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

// Valores das opções do formulário.
const (
	naturezaPrevidenciaria = "previdenciario"
	naturezaAssistencial   = "assistencial"
	proRata                = "pro_rata"
	integral               = "integral"
	jurosDaCitacao         = "citacao"
	jurosDoTitulo          = "titulo"
	aposCitacao            = "apos_citacao"
	desdeCompetencia       = "desde_competencia"
	marcoSentenca          = "sentenca"
	marcoAcordao           = "acordao"
	truncar                = "truncar"
	arredondar             = "arredondar"
	proporcional           = "proporcional"
	soDezembro             = "dezembro"
)

// Fontes do piso do salário mínimo e de quem não tem piso (planalto.gov.br, conferidas em 28/12/2026).
const (
	fontePiso    = "CF, art. 201, §2º; Lei 8.213/91, art. 33"
	fonteSemPiso = "Lei 8.213/91, art. 86; Decreto 3.048/99, art. 42, par. único"
)

// reuPadrao é o réu das ações previdenciárias.
const reuPadrao = "Instituto Nacional do Seguro Social — INSS"

// Tipos de campo do esquema CampoDoCalculo.
const (
	campoTexto      = "texto"
	campoMoeda      = "moeda"
	campoPercentual = "percentual"
	campoData       = "data"
	campoMes        = "mes"
	campoBooleano   = "booleano"
	campoOpcao      = "opcao"
	campoInteiro    = "inteiro"
	campoLista      = "lista"
)

func grupoProcesso() motor.Grupo {
	return motor.Grupo{Chave: "processo", Titulo: "Dados do processo", Campos: []motor.Campo{
		{Chave: "numeroProcesso", Rotulo: "Número do processo", Tipo: campoTexto},
		{Chave: "vara", Rotulo: "Vara", Tipo: campoTexto},
		{Chave: "autor", Rotulo: "Segurado", Tipo: campoTexto},
		{Chave: "reu", Rotulo: "Réu", Tipo: campoTexto, Padrao: reuPadrao},
	}}
}

// soPrev mostra o campo só no benefício previdenciário: o assistencial vale 1 salário mínimo e não tem 13º.
func soPrev() *motor.Condicao {
	return &motor.Condicao{Campo: "natureza", Valores: []string{naturezaPrevidenciaria}}
}

func grupoParametros() motor.Grupo {
	return motor.Grupo{Chave: "parametros", Titulo: "Parâmetros", Campos: []motor.Campo{
		{Chave: "natureza", Rotulo: "Natureza do benefício", Tipo: campoOpcao, Obrigatorio: true,
			Padrao: naturezaPrevidenciaria, Fonte: "Manual CJF (Res. 990/2026), 4.3.1.1, Nota 3", Opcoes: []motor.Opcao{
				{Valor: naturezaPrevidenciaria, Rotulo: "Previdenciário (INPC)", Fonte: "Lei 8.213/91, art. 41-A"},
				{Valor: naturezaAssistencial, Rotulo: "Assistencial (BPC/LOAS): 1 salário mínimo, sem 13º",
					Fonte: "Lei 8.742/93, art. 20; Manual CJF 4.3.1.1, Nota 3"},
			}},
		{Chave: "dib", Rotulo: "DIB (data de início do benefício)", Tipo: campoData, Obrigatorio: true,
			Minimo: "2006-09-01", Ajuda: "DIB anterior a set./2006 ainda não é calculada"},
		{Chave: "rmi", Rotulo: "RMI (renda mensal inicial)", Tipo: campoMoeda, Obrigatorio: true, Condicao: soPrev()},
		{Chave: "podeSerMenorQueOMinimo", Rotulo: "Pode ser menor que o salário mínimo", Tipo: campoBooleano, Padrao: false,
			Condicao: soPrev(), Fonte: fonteSemPiso, Ajuda: "marque no auxílio-acidente, que é indenização; nos benefícios " +
				"que substituem o salário, deixe desmarcado"},
		{Chave: "dataFinal", Rotulo: "Último dia devido (DIP − 1 ou cessação)", Tipo: campoData, Obrigatorio: true},
		{Chave: "cessou", Rotulo: "O benefício cessou nessa data", Tipo: campoBooleano, Padrao: false,
			Ajuda: "com cessação, o 13º do ano final sai proporcional (D13)"},
		{Chave: "dataConta", Rotulo: "Mês da conta", Tipo: campoMes, Ajuda: "vazio: mês anterior ao de hoje"},
		{Chave: "dataAjuizamento", Rotulo: "Ajuizamento", Tipo: campoData, Obrigatorio: true,
			Fonte: "Súmula 85 STJ"},
		{Chave: "dataCitacao", Rotulo: "Citação", Tipo: campoData, Fonte: "Súmula 204 STJ",
			Ajuda: "obrigatória quando os juros correm da citação"},
		{Chave: "dataSentenca", Rotulo: "Sentença", Tipo: campoData, Fonte: "Súmula 111 STJ"},
		{Chave: "der", Rotulo: "DER (requerimento administrativo)", Tipo: campoData,
			Fonte: "Decreto 20.910/32, art. 4º", Ajuda: "com a decisão, suspende a prescrição (D6)"},
		{Chave: "decisaoAdministrativa", Rotulo: "Decisão administrativa", Tipo: campoData,
			Fonte: "Decreto 20.910/32, art. 4º"},
		{Chave: "incapaz", Rotulo: "Segurado incapaz (a prescrição não corre)", Tipo: campoBooleano, Padrao: false,
			Fonte: "Lei 8.213/91, art. 103, par. único"},
	}}
}

func grupoLancamentos() motor.Grupo {
	return motor.Grupo{Chave: "lancamentos", Titulo: "Valores já recebidos", Campos: []motor.Campo{
		{Chave: "recebidos", Rotulo: "Recebidos por competência", Tipo: campoLista, MaxItens: maxCompetencias,
			Fonte: "Tema 1.207 STJ; Manual CJF 4.3.1.1, Nota 6", Ajuda: "descontados mês a mês, nunca abaixo de zero; o 13º vai na lista seguinte",
			Itens: []motor.Campo{
				{Chave: "competencia", Rotulo: "Competência", Tipo: campoMes, Obrigatorio: true},
				{Chave: "valor", Rotulo: "Valor recebido", Tipo: campoMoeda, Obrigatorio: true},
			}},
		{Chave: "decimosRecebidos", Rotulo: "13º já recebido", Tipo: campoLista, MaxItens: maxAnos, Condicao: soPrev(),
			Fonte: "Tema 1.207 STJ; Lei 8.213/91, art. 40", Ajuda: "uma linha por ano, com as parcelas somadas; descontado do 13º " +
				"do mesmo ano, nunca abaixo de zero", Itens: []motor.Campo{
				{Chave: "ano", Rotulo: "Ano", Tipo: campoInteiro, Obrigatorio: true},
				{Chave: "valor", Rotulo: "Valor recebido", Tipo: campoMoeda, Obrigatorio: true},
			}},
	}}
}

func grupoObservacoes() motor.Grupo {
	return motor.Grupo{Chave: "observacoes", Titulo: "Observações", Campos: []motor.Campo{
		{Chave: "observacoes", Rotulo: "Observações ao Caco", Tipo: campoTexto, Maximo: "4000",
			Ajuda: "até 4.000 caracteres; o Caco transforma em campos ou leva ao rodapé"},
	}}
}
