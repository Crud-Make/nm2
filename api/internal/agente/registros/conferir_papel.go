package registros

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Conferência por papel (revisão da Fase 2, achados 1 a 5): número citado como contagem só vale se a ferramenta o
// devolveu como total ou contagem; nome citado como responsável só vale se veio como responsável.
var (
	reNumero      = `(\d{1,3}(?:\.\d{3})+|\d+|(?:` + palavrasExtenso() + `|mil)(?:(?: e | )(?:` + palavrasExtenso() + `|mil))*)`
	reAntesDoNum  = regexp.MustCompile(`\b(total(?: de| e| sao| foi| geral)?|ao todo|ha|sao|existem|temos|tem|somam|soma)\s*:?\s+` + reNumero + `\b`)
	reDepoisDoNum = regexp.MustCompile(`\b` + reNumero + `\s+(?:\p{L}+\s+)?(` + palavrasDeQuantidade + `)\b`)
	// palavrasDeQuantidade são os substantivos que fazem do número que vem antes uma contagem.
	palavrasDeQuantidade = `tarefas?|registros?|itens|item|casos?|clientes?|processos?|pendencias?|demandas?|atividades?`
	// reAnoEmContagem: número de 4 dígitos depois de artigo ou verbo de quantidade, sem palavra de quantidade ("as 2026
	// vencidas", "seriam 2031 no espaço"): é contagem mesmo que coincida com o ano de uma data devolvida.
	reAnoEmContagem = regexp.MustCompile(`\b(?:as|os|seriam|serao|foram|sao|ha|temos|existem)\s+((?:19|20)\d{2}|2100)(?:[\s,;!?)]|$)`)
	reNoTotal       = regexp.MustCompile(`\b(no total|ao todo|no geral|total geral|totaliza)`)
	reFrase         = regexp.MustCompile(`[.!?;]+(?:\s|$)|\n`)
	// naoNome são as palavras que, logo depois de "com" ou "responsável", não são nome; também encerram um nome.
	naoNome = strings.Fields(`o a os as um uma uns umas e de da do das dos que em no na nos nas para por pelo pela ao aos
		ate como mas ou sem cada todos todas todo toda varios varias mais menos ele ela eles elas voce isso este esta esse
		essa prazo prazos status lista listas espaco espacos pasta pastas responsavel responsaveis base total data datas
		fotografia assinatura filtro filtros tarefa tarefas registro registros item itens aviso avisos campo campos
		titulo valor valores nome nomes historico historica atual mes meses ano anos dia vencimento prioridade
		situacao id ids relacao seguinte seguintes nenhum nenhuma outro outra outros outras sha256 sucesso base
		numero numeros dado dados informacao informacoes certeza seguranca precisao exatidao consulta consultas
		quem ninguem alguem`)
	// termosDoDominio são substantivos comuns do escritório e do sistema: depois de "com" não abrem nome de pessoa
	// ("com Tutela Antecipada", "com pedido de Justiça Gratuita", "com texto que não é data"). Ficam fora do dicionário
	// de nomesSoltos: com maiúscula no meio da frase continuam conferidos contra o devolvido.
	termosDoDominio = strings.Fields(`texto textos pedido pedidos tutela justica documento documentos sistema sistemas
		processo acao acoes recurso recursos peticao audiencia sentenca contrato contratos arquivo arquivos planilha
		acervo ferramenta tempo beneficio auxilio aposentadoria pericia revisao liminar urgencia cliente acordo
		honorarios mandado intimacao citacao prova provas laudo etiqueta etiquetas urgente andamento concluida
		concluidas pendente pendentes atraso acesso permissao direcao equipe administradores origem motivo causa
		divergencia metadado metadados conferencia integridade reconciliacao conciliacao`)
)

func ordenarPorTamanho(ps []string) {
	slices.SortFunc(ps, func(a, b string) int { return len(b) - len(a) })
}

// frases divide o texto normalizado nas frases e nas linhas.
func frases(t string) []string { return reFrase.Split(t, -1) }

// normalizarLinhas normaliza cada linha e mantém as quebras, para a frase e o item de lista não se juntarem.
func normalizarLinhas(s string) string {
	ls := strings.Split(s, "\n")
	for i, l := range ls {
		ls[i] = normalizar(l)
	}
	return strings.Join(ls, "\n")
}

// contagensConferem: em cada frase, o número de "há N", "são N", "total de N" ou "N tarefas" (em algarismo ou por
// extenso) tem de ser uma contagem devolvida; se a frase fala do total ("total", "no total", "ao todo"), tem de ser
// um total de consulta, não o de um grupo. O texto vem normalizado e sem os hashes, antes de tirar os textos
// devolvidos: número dentro de título não prova contagem.
func contagensConferem(t string, c *colhido) bool {
	for _, f := range frases(t) {
		f, ok := semQtdResponsaveis(f, c)
		if !ok {
			return false
		}
		doTotal := reNoTotal.MatchString(f)
		for _, m := range reAnoEmContagem.FindAllStringSubmatch(f, -1) {
			if !contagemDevolvida(m[1], doTotal, c) {
				return false
			}
		}
		for _, m := range reAntesDoNum.FindAllStringSubmatch(f, -1) {
			if !contagemDevolvida(m[2], doTotal || strings.HasPrefix(m[1], "total"), c) {
				return false
			}
		}
		for _, m := range reDepoisDoNum.FindAllStringSubmatch(f, -1) {
			if !contagemDevolvida(m[1], doTotal, c) {
				return false
			}
		}
	}
	return true
}

func contagemDevolvida(s string, doTotal bool, c *colhido) bool {
	n, ok := deExtenso(s)
	if !ok {
		var err error
		if n, err = strconv.Atoi(strings.ReplaceAll(s, ".", "")); err != nil {
			return false
		}
	}
	if doTotal {
		return c.totais[n]
	}
	return c.contagens[n]
}

// verbosComuns encerram o nome depois de "e" ("com Ana Souza e vence amanhã").
var verbosComuns = strings.Fields(`vence vencem venceu vencia sao foi sera era estao ficam aguarda aguardam precisa precisam
	deve devem segue seguem continua continuam`)

// casaNome: um é prefixo, palavra a palavra, do outro.
func casaNome(nome, resp []string) bool {
	n := min(len(nome), len(resp))
	return n > 0 && slices.Equal(nome[:n], resp[:n])
}
