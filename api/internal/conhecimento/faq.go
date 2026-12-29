package conhecimento

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// marcadorFAQ casa "## Pergunta:", "## P:", "## Resposta:" e "## R:" no começo da linha (spec 022, cenário 1).
var marcadorFAQ = regexp.MustCompile(`(?mi)^##[ \t]*(pergunta|p|resposta|r)[ \t]*:[ \t]*`)

// parDaFAQ é uma pergunta com a resposta dela, sem os marcadores.
type parDaFAQ struct{ pergunta, resposta string }

// paresDaFAQ lê os pares completos do texto, na ordem.
func paresDaFAQ(texto string) []parDaFAQ {
	var pares []parDaFAQ
	pergunta := ""
	marcas := marcadorFAQ.FindAllStringSubmatchIndex(texto, -1)
	for i, m := range marcas {
		fim := len(texto)
		if i+1 < len(marcas) {
			fim = marcas[i+1][0]
		}
		corpo := strings.TrimSpace(texto[m[1]:fim])
		if tipo := strings.ToLower(texto[m[2]:m[3]]); tipo == "pergunta" || tipo == "p" {
			pergunta = corpo
			continue
		}
		if pergunta == "" || corpo == "" {
			continue
		}
		pares = append(pares, parDaFAQ{pergunta, corpo})
		pergunta = ""
	}
	return pares
}

// dividirFAQ faz de cada resposta um trecho com a pergunta; só a resposta longa é dividida, cada parte com a pergunta.
// Sem nenhum par completo, devolve vazio (vira 422).
func dividirFAQ(texto string) []string {
	var trechos []string
	for _, p := range paresDaFAQ(texto) {
		trechos = append(trechos, par(p.pergunta, p.resposta)...)
	}
	return trechos
}

func par(pergunta, resposta string) []string {
	cabeca := "Pergunta: " + pergunta + "\nResposta: "
	if utf8.RuneCountInString(cabeca+resposta) <= trechoMaximo {
		return []string{cabeca + resposta}
	}
	// A pergunta enorme cai no corte de documento inteiro; a normal vai na frente de cada parte.
	espaco := trechoMaximo - utf8.RuneCountInString(cabeca)
	if espaco < 2*sobreposicao {
		return dividirDocumento(cabeca+resposta, trechoMaximo)
	}
	partes := dividirDocumento(resposta, espaco)
	for i, p := range partes {
		partes[i] = cabeca + p
	}
	return partes
}
