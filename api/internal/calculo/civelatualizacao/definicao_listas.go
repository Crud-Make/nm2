package civelatualizacao

import (
	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func grupoLancamentos() motor.Grupo {
	return motor.Grupo{Chave: "lancamentos", Titulo: "Parcelas, pagamentos e custas", Campos: []motor.Campo{
		{Chave: "parcelas", Rotulo: "Parcelas da condenação", Tipo: campoLista, Obrigatorio: true, MaxItens: maxParcelas,
			Ajuda: "cada verba (dano material, moral, lucros cessantes…); termos vazios seguem a natureza", Itens: []motor.Campo{
				{Chave: "descricao", Rotulo: "Descrição", Tipo: campoTexto},
				{Chave: "valor", Rotulo: "Valor original", Tipo: campoMoeda, Obrigatorio: true},
				{Chave: "dataBase", Rotulo: "Data-base (vencimento, evento ou prejuízo)", Tipo: campoData, Obrigatorio: true},
				{Chave: "dataArbitramento", Rotulo: "Arbitramento (sentença ou acórdão que fixou)", Tipo: campoData,
					Fonte: fonte362, Condicao: &motor.Condicao{Campo: "natureza", Valores: []string{danoMoral}}},
				{Chave: "inicioCorrecao", Rotulo: "Início da correção fixado no título", Tipo: campoData,
					Ajuda: "vazio: padrão da natureza"},
				{Chave: "inicioJuros", Rotulo: "Início dos juros fixado no título", Tipo: campoData, Ajuda: "vazio: padrão da natureza"},
			}},
		{Chave: "pagamentos", Rotulo: "Pagamentos e depósitos parciais", Tipo: campoLista, MaxItens: maxPagamentos,
			Fonte: fonte354 + " e 355", Ajuda: "abatidos na data, na parcela mais antiga", Itens: []motor.Campo{
				{Chave: "data", Rotulo: "Data", Tipo: campoData, Obrigatorio: true},
				{Chave: "valor", Rotulo: "Valor", Tipo: campoMoeda, Obrigatorio: true},
			}},
		{Chave: "imputacao", Rotulo: "Imputação dos pagamentos", Tipo: campoOpcao, Padrao: jurosPrimeiro, Fonte: fonte354,
			Opcoes: []motor.Opcao{
				{Valor: jurosPrimeiro, Rotulo: "Primeiro nos juros vencidos, depois no capital", Fonte: fonte354},
				{Valor: capitalPrimeiro, Rotulo: "No capital (estipulação em contrário ou quitação por conta do capital)",
					Fonte: fonte354 + ", parte final"},
			}},
		{Chave: "custas", Rotulo: "Custas e despesas a ressarcir", Tipo: campoLista, MaxItens: maxCustas,
			Ajuda: "corrigidas desde o desembolso, sem juros", Itens: []motor.Campo{
				{Chave: "data", Rotulo: "Data do desembolso", Tipo: campoData, Obrigatorio: true},
				{Chave: "valor", Rotulo: "Valor", Tipo: campoMoeda, Obrigatorio: true},
			}},
	}}
}

func grupoCriterios() motor.Grupo {
	legal := &motor.Condicao{Campo: "regime", Valores: []string{civel.RegimeLegal}}
	titulo := &motor.Condicao{Campo: "regime", Valores: []string{civel.RegimeTitulo}}
	indices := []motor.Opcao{{Valor: "inpc", Rotulo: "INPC"}, {Valor: "ipca", Rotulo: "IPCA"}, {Valor: "ipcae", Rotulo: "IPCA-E"}}
	return motor.Grupo{Chave: "criterios", Titulo: "Critérios (o título fixou outro?)", Campos: []motor.Campo{
		{Chave: "regime", Rotulo: "O título fixou índice e juros?", Tipo: campoOpcao, Obrigatorio: true,
			Padrao: civel.RegimeLegal, Opcoes: opcoesRegime, Fonte: opcoesRegime[0].Fonte},
		{Chave: "correcaoAntes", Rotulo: "Índice antes do início dos juros, até ago./2024", Tipo: campoOpcao, Padrao: "inpc",
			Opcoes: indices, Condicao: legal, Fonte: "tabelas práticas dos TJs (configurável)"},
		{Chave: "correcaoTitulo", Rotulo: "Índice do título", Tipo: campoOpcao, Condicao: titulo, Padrao: "inpc",
			Opcoes: append(indices, motor.Opcao{Valor: "tr", Rotulo: "TR"}, motor.Opcao{Valor: "nenhuma", Rotulo: "Sem correção"})},
		{Chave: "jurosTitulo", Rotulo: "Juros do título", Tipo: campoOpcao, Condicao: titulo, Padrao: "legal",
			Opcoes: []motor.Opcao{
				{Valor: "legal", Rotulo: "Juros legais (SELIC até 29/08/2024, depois taxa legal)", Fonte: "CC art. 406"},
				{Valor: "selic", Rotulo: "SELIC no período todo"},
				{Valor: "um_por_cento", Rotulo: "1% ao mês"},
				{Valor: "mensal", Rotulo: "Outra taxa mensal"},
			}},
		{Chave: "jurosMensal", Rotulo: "Taxa mensal do título (%)", Tipo: campoPercentual,
			Condicao: &motor.Condicao{Campo: "jurosTitulo", Valores: []string{"mensal"}}},
		{Chave: "base523", Rotulo: "Base da multa e dos honorários do art. 523", Tipo: campoOpcao, Padrao: semHonorarios,
			Fonte: fonte523, Opcoes: []motor.Opcao{
				{Valor: semHonorarios, Rotulo: "Débito atualizado + custas, sem os honorários sucumbenciais"},
				{Valor: comHonorarios, Rotulo: "Débito atualizado + custas + honorários sucumbenciais"},
			}},
	}}
}
