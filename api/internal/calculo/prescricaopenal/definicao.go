package prescricaopenal

import "github.com/Crud-Make/nm2/api/internal/calculo/motor"

// Tipos do fato: definem o termo inicial da prescrição antes da sentença (CP art. 111).
const (
	consumado   = "consumado"
	tentado     = "tentado"
	permanente  = "permanente"
	continuado  = "continuado"
	contraMenor = "crianca_adolescente"
)

// Natureza do crime contra criança ou adolescente: cada uma ganhou o marco dos 18 anos numa lei (CP art. 111, V).
const (
	menorSexual    = "dignidade_sexual"
	menorViolencia = "violencia"
)

// Tipos de campo do esquema CampoDoCalculo.
const (
	campoTexto    = "texto"
	campoInteiro  = "inteiro"
	campoData     = "data"
	campoBooleano = "booleano"
	campoOpcao    = "opcao"
	campoLista    = "lista"
)

// maxSuspensoes limita a lista de suspensões (cenário 42).
const maxSuspensoes = 20

// Fontes conferidas no CP compilado (Planalto, 20/12/2026).
const (
	fonte109 = "CP art. 109"
	fonte110 = "CP art. 110"
	fonte111 = "CP art. 111"
	fonte112 = "CP art. 112"
	fonte113 = "CP art. 113"
	fonte115 = "CP art. 115"
	fonte116 = "CP art. 116"
	fonte117 = "CP art. 117"
	fonte119 = "CP art. 119"
	fonte10  = "CP art. 10"
)

func grupoProcesso() motor.Grupo {
	return motor.Grupo{Chave: "processo", Titulo: "Dados do processo", Campos: []motor.Campo{
		{Chave: "numeroProcesso", Rotulo: "Número do processo", Tipo: campoTexto},
		{Chave: "vara", Rotulo: "Vara", Tipo: campoTexto},
		{Chave: "autor", Rotulo: "Autor", Tipo: campoTexto, Padrao: "Ministério Público"},
		{Chave: "reu", Rotulo: "Réu", Tipo: campoTexto},
	}}
}

// pena devolve os três campos (anos, meses, dias) de uma pena com o prefixo dado.
func pena(prefixo, rotulo string, obrigatoria bool, ajuda string, c *motor.Condicao) []motor.Campo {
	return []motor.Campo{
		{Chave: prefixo + "Anos", Rotulo: rotulo + ": anos", Tipo: campoInteiro, Obrigatorio: obrigatoria, Minimo: "0",
			Ajuda: ajuda, Condicao: c},
		{Chave: prefixo + "Meses", Rotulo: rotulo + ": meses", Tipo: campoInteiro, Minimo: "0", Condicao: c},
		{Chave: prefixo + "Dias", Rotulo: rotulo + ": dias", Tipo: campoInteiro, Minimo: "0", Condicao: c},
	}
}

func grupoParametros() motor.Grupo {
	campos := []motor.Campo{{Chave: "crime", Rotulo: "Crime / artigo", Tipo: campoTexto, Ajuda: "ex.: furto simples, CP art. 155"}}
	campos = append(campos, pena("penaMaxima", "Pena máxima em abstrato", true,
		"máximo cominado ao crime; causas de aumento ou diminuição (ex.: tentativa) entram só se o advogado as somar aqui", nil)...)
	campos = append(campos, pena("penaAplicada", "Pena aplicada", false,
		"a da sentença ou do acórdão; no crime continuado, a pena com o acréscimo do art. 71", nil)...)
	return motor.Grupo{Chave: "parametros", Titulo: "Crime, pena e réu", Campos: append(campos, camposDoFato()...)}
}

func camposDoFato() []motor.Campo {
	soMenor := &motor.Condicao{Campo: "tipoFato", Valores: []string{contraMenor}}
	return []motor.Campo{
		{Chave: "tipoFato", Rotulo: "Tipo do fato", Tipo: campoOpcao, Obrigatorio: true, Padrao: consumado, Fonte: fonte111,
			Opcoes: []motor.Opcao{
				{Valor: consumado, Rotulo: "Consumado: do dia da consumação", Fonte: fonte111 + ", I"},
				{Valor: tentado, Rotulo: "Tentado: do dia em que cessou a atividade", Fonte: fonte111 + ", II"},
				{Valor: permanente, Rotulo: "Permanente: do dia em que cessou a permanência", Fonte: fonte111 + ", III"},
				{Valor: continuado, Rotulo: "Continuado: cada crime isolado, sem o acréscimo", Fonte: fonte119},
				{Valor: contraMenor, Rotulo: "Contra criança ou adolescente: dos 18 anos da vítima", Fonte: fonte111 + ", V"},
			}},
		{Chave: "dataFato", Rotulo: "Data do fato", Tipo: campoData, Obrigatorio: true,
			Ajuda: "tentado: último ato; permanente: cessação da permanência; continuado: data do crime em questão"},
		{Chave: "acrescimoContinuidade", Rotulo: "Acréscimo da continuidade aplicado", Tipo: campoOpcao, Padrao: "1/6",
			Fonte: "CP art. 71", Condicao: &motor.Condicao{Campo: "tipoFato", Valores: []string{continuado}},
			Opcoes: fracoes("1/6", "1/5", "1/4", "1/3", "1/2", "2/3")},
		{Chave: "naturezaContraMenor", Rotulo: "Natureza do crime contra a criança ou o adolescente", Tipo: campoOpcao,
			Padrao: menorSexual, Condicao: soMenor, Fonte: fonte111 + ", V",
			Ajuda: "define desde quando o prazo corre dos 18 anos da vítima; fato anterior corre da consumação",
			Opcoes: []motor.Opcao{
				{Valor: menorSexual, Rotulo: "Contra a dignidade sexual: fatos desde 18/05/2012", Fonte: "Lei 12.650/2012"},
				{Valor: menorViolencia, Rotulo: "Outro crime com violência: fatos desde 09/07/2022", Fonte: "Lei 14.344/2022"},
			}},
		{Chave: "dataNascimentoVitima", Rotulo: "Nascimento da vítima", Tipo: campoData, Condicao: soMenor, Fonte: fonte111 + ", V"},
		{Chave: "dataPropositura", Rotulo: "Oferecimento da denúncia ou queixa", Tipo: campoData, Condicao: soMenor,
			Fonte: fonte111 + ", V", Ajuda: "se a ação foi proposta antes dos 18 anos da vítima, o prazo corre do fato"},
		{Chave: "dataNascimentoReu", Rotulo: "Nascimento do réu", Tipo: campoData, Fonte: fonte115,
			Ajuda: "menor de 21 no fato ou maior de 70 na sentença: prazos pela metade"},
		{Chave: "reincidente", Rotulo: "Réu reincidente (reconhecido na sentença)", Tipo: campoBooleano, Padrao: false,
			Fonte: fonte110, Ajuda: "aumenta de 1/3 só a prescrição executória"},
		{Chave: "violenciaSexualMulher", Rotulo: "Crime com violência sexual contra a mulher", Tipo: campoBooleano,
			Padrao: false, Fonte: fonte115 + " (Lei 15.160/2025)", Ajuda: "fato a partir de 04/07/2025: sem a redução pela idade"},
		{Chave: "dataReferencia", Rotulo: "Data de referência", Tipo: campoData, Ajuda: "vazio: hoje"},
	}
}

func fracoes(vs ...string) []motor.Opcao {
	out := make([]motor.Opcao, 0, len(vs))
	for _, v := range vs {
		out = append(out, motor.Opcao{Valor: v, Rotulo: v})
	}
	return out
}

func grupoObservacoes() motor.Grupo {
	return motor.Grupo{Chave: "observacoes", Titulo: "Observações", Campos: []motor.Campo{
		{Chave: "observacoes", Rotulo: "Observações ao Caco", Tipo: campoTexto, Maximo: "4000",
			Ajuda: "até 4.000 caracteres; o Caco transforma em campos ou leva ao rodapé"},
	}}
}
