package civelatualizacao

import (
	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Naturezas da dívida: definem os termos iniciais padrão (civel-e-alimentos.md, A.1).
const (
	contratualLiquida   = "contratual_liquida"
	contratualIliquida  = "contratual_iliquida"
	extracontratual     = "extracontratual"
	danoMoral           = "dano_moral"
	tituloExtrajudicial = "titulo_extrajudicial"
)

// Valores das demais opções do formulário.
const (
	jurosPrimeiro   = "juros_primeiro"
	capitalPrimeiro = "capital"
	baseCondenacao  = "condenacao"
	baseCausa       = "causa"
	semHonorarios   = "sem_honorarios"
	comHonorarios   = "com_honorarios"
)

// Limites (cenário 42).
const (
	maxParcelas   = 30
	maxPagamentos = 100
	maxCustas     = 50
)

// Tipos de campo do esquema CampoDoCalculo.
const (
	campoTexto      = "texto"
	campoMoeda      = "moeda"
	campoPercentual = "percentual"
	campoData       = "data"
	campoBooleano   = "booleano"
	campoOpcao      = "opcao"
	campoLista      = "lista"
)

// Fontes conferidas em 20/12/2026 (civel-e-alimentos.md, A.1).
const (
	fonte397 = "CC art. 397"
	fonte405 = "CC art. 405"
	fonte43  = "Súmula 43 STJ"
	fonte54  = "Súmula 54 STJ"
	fonte362 = "Súmula 362 STJ"
	fonte354 = "CC art. 354"
	fonte85  = "CPC art. 85, §§1º e 2º"
	fonte523 = "CPC art. 523, §§1º e 2º"
)

func grupoProcesso() motor.Grupo {
	return motor.Grupo{Chave: "processo", Titulo: "Dados do processo", Campos: []motor.Campo{
		{Chave: "numeroProcesso", Rotulo: "Número do processo", Tipo: campoTexto},
		{Chave: "vara", Rotulo: "Vara", Tipo: campoTexto},
		{Chave: "autor", Rotulo: "Exequente", Tipo: campoTexto},
		{Chave: "reu", Rotulo: "Executado", Tipo: campoTexto},
	}}
}

func grupoParametros() motor.Grupo {
	iliquida := &motor.Condicao{Campo: "natureza", Valores: []string{contratualIliquida}}
	return motor.Grupo{Chave: "parametros", Titulo: "Parâmetros", Campos: []motor.Campo{
		{Chave: "natureza", Rotulo: "Natureza da dívida", Tipo: campoOpcao, Obrigatorio: true, Padrao: contratualLiquida,
			Ajuda: "define os termos iniciais padrão da correção e dos juros", Opcoes: []motor.Opcao{
				{Valor: contratualLiquida, Rotulo: "Contratual líquida: correção e juros do vencimento", Fonte: fonte397},
				{Valor: contratualIliquida, Rotulo: "Contratual ilíquida: juros da citação", Fonte: fonte405},
				{Valor: extracontratual, Rotulo: "Extracontratual: correção do prejuízo, juros do evento", Fonte: fonte43 + "; " + fonte54},
				{Valor: danoMoral, Rotulo: "Dano moral: correção do arbitramento, juros do evento", Fonte: fonte362 + "; " + fonte54},
				{Valor: tituloExtrajudicial, Rotulo: "Título extrajudicial: correção e juros do vencimento", Fonte: fonte397},
			}},
		{Chave: "dataCitacao", Rotulo: "Citação", Tipo: campoData, Condicao: iliquida, Fonte: fonte405,
			Ajuda: "obrigatória quando os juros correm da citação"},
		{Chave: "dataFinal", Rotulo: "Data do cálculo", Tipo: campoData, Obrigatorio: true, Minimo: "2003-01-11",
			Ajuda: "normalmente a do protocolo; datas anteriores a 11/01/2003 (CC/1916) ainda não são calculadas"},
		{Chave: "honorariosPercentual", Rotulo: "Honorários sucumbenciais (%)", Tipo: campoPercentual, Fonte: fonte85,
			Minimo: "0", Maximo: "100"},
		{Chave: "honorariosBase", Rotulo: "Base dos honorários", Tipo: campoOpcao, Padrao: baseCondenacao, Fonte: fonte85,
			Opcoes: []motor.Opcao{
				{Valor: baseCondenacao, Rotulo: "Condenação atualizada (subtotal)", Fonte: fonte85},
				{Valor: baseCausa, Rotulo: "Valor atualizado da causa", Fonte: fonte85},
			}},
		{Chave: "valorDaCausa", Rotulo: "Valor da causa", Tipo: campoMoeda, Condicao: soCausa()},
		{Chave: "dataValorDaCausa", Rotulo: "Data do valor da causa", Tipo: campoData, Condicao: soCausa(),
			Ajuda: "corrigido pelo mesmo índice das parcelas"},
		{Chave: "multa523", Rotulo: "Incluir multa e honorários do art. 523 (10% + 10%)", Tipo: campoBooleano, Padrao: false,
			Fonte: fonte523, Ajuda: "só entram com a intimação e o prazo de 15 dias úteis escoado até a data do cálculo"},
		{Chave: "dataIntimacao", Rotulo: "Intimação para pagar (termo inicial)", Tipo: campoData, Fonte: fonte523,
			Condicao: &motor.Condicao{Campo: "multa523", Valores: []string{"true"}}},
	}}
}

func soCausa() *motor.Condicao {
	return &motor.Condicao{Campo: "honorariosBase", Valores: []string{baseCausa}}
}

func grupoObservacoes() motor.Grupo {
	return motor.Grupo{Chave: "observacoes", Titulo: "Observações", Campos: []motor.Campo{
		{Chave: "observacoes", Rotulo: "Observações ao Caco", Tipo: campoTexto, Maximo: "4000",
			Ajuda: "até 4.000 caracteres; o Caco transforma em campos ou leva ao rodapé"},
	}}
}

// regimes do bloco "o título fixou outro critério?" (regra geral 3).
var opcoesRegime = []motor.Opcao{
	{Valor: civel.RegimeLegal, Rotulo: "Não: SELIC até 29/08/2024, depois IPCA + taxa legal",
		Fonte: "CC arts. 389 e 406 (Lei 14.905/2024); STJ, Tema 1.368"},
	{Valor: civel.RegimeTitulo, Rotulo: "Sim: índice e juros do título no período todo", Fonte: "título executivo (coisa julgada)"},
}
