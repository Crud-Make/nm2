package execucao

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

// Tipos de campo do esquema CampoDoCalculo.
const (
	campoTexto      = "texto"
	campoInteiro    = "inteiro"
	campoPercentual = "percentual"
	campoData       = "data"
	campoBooleano   = "booleano"
	campoOpcao      = "opcao"
	campoLista      = "lista"
)

func so(campo string, valores ...string) *motor.Condicao {
	return &motor.Condicao{Campo: campo, Valores: valores}
}

func grupoProcesso() motor.Grupo {
	return motor.Grupo{Chave: "processo", Titulo: "Dados da execução", Campos: []motor.Campo{
		{Chave: "numeroProcesso", Rotulo: "Número da execução (ou do processo)", Tipo: campoTexto},
		{Chave: "vara", Rotulo: "Vara de execução", Tipo: campoTexto},
		{Chave: "autor", Rotulo: "Exequente", Tipo: campoTexto, Padrao: "Ministério Público"},
		{Chave: "reu", Rotulo: "Sentenciado", Tipo: campoTexto},
	}}
}

func bool0(chave, rotulo, fonte, ajuda string) motor.Campo {
	return motor.Campo{Chave: chave, Rotulo: rotulo, Tipo: campoBooleano, Padrao: false, Fonte: fonte, Ajuda: ajuda}
}

func grupoCondenacoes() motor.Grupo {
	return motor.Grupo{Chave: "parametros", Titulo: "Condenações", Campos: []motor.Campo{
		{Chave: "condenacoes", Rotulo: "Condenações", Tipo: campoLista, Obrigatorio: true, MaxItens: maxCondenacoes,
			Fonte: "LEP art. 111; STJ Tema 1.354", Ajuda: "cada fato com a sua pena já dosada; a lei é escolhida pela data do fato",
			Itens: []motor.Campo{
				{Chave: "processo", Rotulo: "Processo", Tipo: campoTexto},
				{Chave: "crime", Rotulo: "Crime (artigo)", Tipo: campoTexto},
				{Chave: "dataFato", Rotulo: "Data do fato", Tipo: campoData, Obrigatorio: true,
					Ajuda: "define a versão da lei; não pode ser depois do início do cumprimento"},
				{Chave: "penaAnos", Rotulo: "Pena: anos", Tipo: campoInteiro, Minimo: "0"},
				{Chave: "penaMeses", Rotulo: "Pena: meses", Tipo: campoInteiro, Minimo: "0"},
				{Chave: "penaDias", Rotulo: "Pena: dias", Tipo: campoInteiro, Minimo: "0"},
				bool0("hediondo", "Hediondo ou equiparado (tortura, tráfico, terrorismo)", "Lei 8.072/1990, arts. 1º e 2º",
					"tráfico privilegiado (Lei 11.343, art. 33, §4º) não é hediondo (LEP art. 112, §5º)"),
				bool0("resultadoMorte", "Com resultado morte", "LEP art. 112, VI, a, e VIII", "só pesa em crime hediondo"),
				bool0("violencia", "Com violência ou grave ameaça à pessoa", "LEP art. 112", ""),
				{Chave: "reincidencia", Rotulo: "Reincidência", Tipo: campoOpcao, Obrigatorio: true, Padrao: primario,
					Fonte: "CP arts. 63 e 64", Opcoes: []motor.Opcao{
						{Valor: primario, Rotulo: "Primário"},
						{Valor: reincidenteGenerico, Rotulo: "Reincidente genérico", Fonte: "STJ Tema 1.084"},
						{Valor: reincidenteEspecifico, Rotulo: "Reincidente específico (hediondo ou violento)",
							Fonte: "LEP art. 112, VII e VIII; CP art. 83, V"},
					}},
				bool0("feminicidio", "Feminicídio", "LEP art. 112, VI-A e VI, d", "conta como hediondo"),
				bool0("comandoOrganizacao", "Comando de organização criminosa (para hediondo; ultraviolenta)",
					"LEP art. 112, VI, b", ""),
				bool0("milicia", "Constituição de milícia privada", "LEP art. 112, VI, c", ""),
				bool0("tituloXII", "Crime contra o Estado Democrático de Direito (CP arts. 359-I a 359-T)",
					"LEP art. 112, I e II (red. Lei 15.402/2026)", ""),
				bool0("crimeLei15358", "Crime do art. 2º da Lei 15.358/2026 (domínio social estruturado)",
					"Lei 15.358/2026, art. 2º, §4º, III", "veda o livramento condicional"),
				{Chave: "percentualTitulo", Rotulo: "Percentual fixado na decisão (o título fixou outro critério?)",
					Tipo: campoPercentual, Minimo: "0", Maximo: "100",
					Ajuda: "vazio: a tabela da LEP; preenchido, vale por força do título"},
			}},
	}}
}

func grupoExecucao() motor.Grupo {
	return motor.Grupo{Chave: "execucao", Titulo: "Cumprimento", Campos: []motor.Campo{
		{Chave: "dataInicio", Rotulo: "Início do cumprimento (prisão)", Tipo: campoData, Obrigatorio: true,
			Ajuda: "data-base da 1ª progressão; prisão provisória anterior vai em detração"},
		{Chave: "regimeInicial", Rotulo: "Regime inicial (sentença ou unificação)", Tipo: campoOpcao, Padrao: regimeFechado,
			Fonte: "CP art. 33; LEP art. 111", Opcoes: []motor.Opcao{
				{Valor: regimeFechado, Rotulo: "Fechado"}, {Valor: regimeSemiaberto, Rotulo: "Semiaberto"},
				{Valor: regimeAberto, Rotulo: "Aberto"},
			}},
		{Chave: "antecedentes", Rotulo: "Antecedentes", Tipo: campoOpcao, Padrao: antecedentesBons, Fonte: "CP art. 83, I",
			Opcoes: []motor.Opcao{{Valor: antecedentesBons, Rotulo: "Bons"}, {Valor: antecedentesMaus, Rotulo: "Maus"}}},
		{Chave: "fracaoMausAntecedentes", Rotulo: "Livramento do primário com maus antecedentes", Tipo: campoOpcao,
			Padrao: fracaoMetade, Condicao: so("antecedentes", antecedentesMaus), Opcoes: []motor.Opcao{
				{Valor: fracaoMetade, Rotulo: "Mais de 1/2 (jurisprudência)"},
				{Valor: fracaoTerco, Rotulo: "Mais de 1/3"},
			}},
		bool0("progressaoEspecial", "Gestante, mãe ou responsável por criança ou pessoa com deficiência",
			"LEP art. 112, §3º (Lei 13.769/2018)", "progressão com 1/8; requisitos do §3º são cumulativos"),
		bool0("concluiuEnsino", "Concluiu ensino fundamental, médio ou superior no cumprimento", "LEP art. 126, §5º",
			"acrescenta 1/3 à remição por estudo"),
	}}
}
