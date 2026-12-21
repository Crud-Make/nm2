package trabalhista

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

// Tipos de campo do esquema CampoDoCalculo.
const (
	campoTexto      = "texto"
	campoInteiro    = "inteiro"
	campoDecimal    = "decimal"
	campoMoeda      = "moeda"
	campoPercentual = "percentual"
	campoData       = "data"
	campoMes        = "mes"
	campoBooleano   = "booleano"
	campoOpcao      = "opcao"
	campoLista      = "lista"
)

// Limites da conta (cenário 42): 50 anos de competências e listas curtas.
const (
	maxCompetencias = 600
	maxPeriodos     = 50
	maxLancamentos  = 30
	maxFeriados     = 100
)

func so(campo string, valores ...string) *motor.Condicao {
	return &motor.Condicao{Campo: campo, Valores: valores}
}

// ligado é a condição de um bloco de pedido: o campo só vale com o pedido marcado (cenário 5).
func ligado(pedido string) *motor.Condicao { return so(pedido, "true") }

func grupoProcesso() motor.Grupo {
	return motor.Grupo{Chave: "processo", Titulo: "Dados do processo", Campos: []motor.Campo{
		{Chave: "numeroProcesso", Rotulo: "Número do processo", Tipo: campoTexto},
		{Chave: "vara", Rotulo: "Vara do Trabalho", Tipo: campoTexto},
		{Chave: "autor", Rotulo: "Reclamante", Tipo: campoTexto},
		{Chave: "reu", Rotulo: "Reclamada", Tipo: campoTexto},
		{Chave: "documentoReu", Rotulo: "CNPJ/CPF da reclamada", Tipo: campoTexto},
	}}
}

func grupoContrato() motor.Grupo {
	campos := []motor.Campo{
		{Chave: "dataAdmissao", Rotulo: "Admissão", Tipo: campoData, Obrigatorio: true},
		{Chave: "dataDispensa", Rotulo: "Dispensa (último dia trabalhado ou data do aviso)", Tipo: campoData,
			Obrigatorio: true},
		{Chave: "modalidadeRescisao", Rotulo: "Modalidade da rescisão", Tipo: campoOpcao, Obrigatorio: true,
			Padrao: semJustaCausa, Opcoes: opcoesModalidade},
		campoDecisao("avisoPedidoDemissao"), campoDecisao("projecao484A"),
		{Chave: "fimDoPrazo", Rotulo: "Termo final previsto do contrato a prazo", Tipo: campoData, Obrigatorio: true,
			Condicao: so("modalidadeRescisao", "rescisao_antecipada_prazo_empregador"), Fonte: "CLT, art. 479"},
		{Chave: "avisoPrevio", Rotulo: "Aviso prévio", Tipo: campoOpcao, Obrigatorio: true, Padrao: avisoIndenizado,
			Opcoes: opcoesAviso, Fonte: "CLT, art. 487; Lei 12.506/2011"},
		{Chave: "dataAjuizamento", Rotulo: "Ajuizamento", Tipo: campoData, Obrigatorio: true,
			Ajuda: "marco da fase judicial (ADC 58) e da prescrição"},
		{Chave: "dataCitacao", Rotulo: "Citação", Tipo: campoData, Ajuda: "só informativo: a ADC 58 (ED) usa o ajuizamento"},
		{Chave: "dataCalculo", Rotulo: "Atualizar até", Tipo: campoData, Ajuda: "vazio: hoje"},
		{Chave: "salarioBase", Rotulo: "Salário-base mensal (o último)", Tipo: campoMoeda, Obrigatorio: true},
		{Chave: "historicoSalarial", Rotulo: "Histórico salarial", Tipo: campoLista, MaxItens: maxCompetencias,
			Ajuda: "a partir de cada competência vale o salário informado; sem histórico, o salário-base no contrato todo",
			Itens: []motor.Campo{
				{Chave: "competencia", Rotulo: "A partir de", Tipo: campoMes, Obrigatorio: true},
				{Chave: "valor", Rotulo: "Salário-base", Tipo: campoMoeda, Obrigatorio: true},
			}},
		{Chave: "parcelasSalariais", Rotulo: "Outras parcelas salariais habituais (comissões, gratificações)",
			Tipo: campoLista, MaxItens: maxCompetencias, Fonte: "Súmula 264 TST", Ajuda: "entram na base das horas extras",
			Itens: []motor.Campo{
				{Chave: "competencia", Rotulo: "Competência", Tipo: campoMes, Obrigatorio: true},
				{Chave: "descricao", Rotulo: "Parcela", Tipo: campoTexto},
				{Chave: "valor", Rotulo: "Valor", Tipo: campoMoeda, Obrigatorio: true},
			}},
		{Chave: "jornadaSemanal", Rotulo: "Jornada contratual semanal", Tipo: campoOpcao, Obrigatorio: true, Padrao: "44",
			Opcoes: opcoesJornada, Ajuda: "define o divisor da hora"},
		{Chave: "categoria", Rotulo: "Categoria", Tipo: campoOpcao, Obrigatorio: true, Padrao: categoriaComum,
			Opcoes: opcoesCategoria},
		{Chave: "simplesNacional", Rotulo: "Reclamada no Simples Nacional", Tipo: campoBooleano, Padrao: false,
			Ajuda: "sem cota patronal do INSS (salvo Anexo IV)"},
	}
	return motor.Grupo{Chave: "contrato", Titulo: "Dados do contrato", Campos: append(campos, camposPagos()...)}
}

// camposPagos são o que já foi gozado, pago ou depositado, para abater (§1.1).
func camposPagos() []motor.Campo {
	return []motor.Campo{
		{Chave: "ferias", Rotulo: "Férias por período aquisitivo", Tipo: campoLista, MaxItens: maxPeriodos,
			Fonte: "CLT, arts. 130, 134 e 137", Ajuda: "período sem linha: não gozado e não pago, sem faltas",
			Itens: []motor.Campo{
				{Chave: "inicio", Rotulo: "Início do período aquisitivo", Tipo: campoData, Obrigatorio: true},
				{Chave: "gozadas", Rotulo: "Gozadas", Tipo: campoBooleano, Padrao: false},
				{Chave: "pagas", Rotulo: "Pagas", Tipo: campoBooleano, Padrao: false},
				{Chave: "faltas", Rotulo: "Faltas injustificadas no período", Tipo: campoInteiro, Minimo: "0",
					Fonte: "CLT, art. 130"},
			}},
		{Chave: "decimosPagos", Rotulo: "13º salário já pago", Tipo: campoLista, MaxItens: maxPeriodos,
			Ajuda: "adiantamentos do 13º do ano da dispensa (ou do seguinte), abatidos do proporcional", Itens: []motor.Campo{
				{Chave: "ano", Rotulo: "Ano", Tipo: campoInteiro, Obrigatorio: true},
				{Chave: "valor", Rotulo: "Valor pago", Tipo: campoMoeda, Obrigatorio: true},
			}},
		{Chave: "fgtsDepositado", Rotulo: "FGTS depositado no contrato (total do extrato)", Tipo: campoMoeda,
			Ajuda: "base da multa e abatido das diferenças; vazio: multa do FGTS não calculada; 0 se nada foi depositado"},
		{Chave: "trct", Rotulo: "Verbas rescisórias já pagas (TRCT)", Tipo: campoLista, MaxItens: maxLancamentos,
			Itens: []motor.Campo{
				{Chave: "rubrica", Rotulo: "Rubrica", Tipo: campoOpcao, Obrigatorio: true, Opcoes: opcoesRubrica},
				{Chave: "valor", Rotulo: "Valor pago", Tipo: campoMoeda, Obrigatorio: true},
			}},
		{Chave: "dataPagamentoRescisorias", Rotulo: "Pagamento das verbas rescisórias", Tipo: campoData,
			Fonte: "CLT, art. 477, §§6º e 8º", Ajuda: "vazio: não pagas"},
	}
}

func grupoObservacoes() motor.Grupo {
	return motor.Grupo{Chave: "observacoes", Titulo: "Observações", Campos: []motor.Campo{
		{Chave: "observacoes", Rotulo: "Observações ao Caco", Tipo: campoTexto, Maximo: "4000",
			Ajuda: "até 4.000 caracteres; ex.: \"considerar feriado municipal 13/06\", \"reclamada é Simples\""},
	}}
}
