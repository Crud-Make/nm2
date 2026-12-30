package conhecimento

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

const numeros = "0123456789"

// marcadorFAQ casa "## Pergunta:", "## P:", "## Resposta:" e "## R:" no começo da linha (spec 022, cenário 1).
var marcadorFAQ = regexp.MustCompile(`(?mi)^##[ \t]*(pergunta|p|resposta|r)[ \t]*:[ \t]*`)

var reFrase = regexp.MustCompile(`[^.!?\n]+[.!?]?`)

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

// saiuDe diz de que ensinamento a resposta corrigida saiu, só sem dúvida: ela cita a FAQ, traz inteira a resposta de um e nem metade
// da de outro, e a correção é sobre ele. Uma palavra sozinha, sem número, não prova.
func saiuDe(disse, certa string, vigentes []db.EnsinamentosVigentesRow) string {
	if !strings.Contains(" "+semPontuacao(disse)+" ", " "+semPontuacao(FonteCorrecoes)+" ") {
		return ""
	}
	pergunta, regra := "", ""
	for _, v := range vigentes {
		palavras, ditas := relevantes(v.Resposta), emComum(v.Resposta, disse)
		switch {
		case ditas == 0 || 2*ditas < len(palavras):
			continue
		case pergunta != "", ditas < len(palavras), len(palavras) == 1 && !strings.ContainsAny(palavras[0], numeros):
			return ""
		}
		pergunta, regra = v.Pergunta, v.Pergunta+" "+v.Resposta
	}
	if pergunta == "" || !SobreARegra(disse, certa, regra) {
		return ""
	}
	return pergunta
}

// SobreARegra diz se a correção é da parte da resposta que repetiu a regra (ou a memória), e não do resto: vale a frase com que ela mais
// se parece. A pergunta que o Caco faz no fim não afirma nada. Sem nada em comum, só a curta com número ("24h") serve, e número só corrige
// número: o da regra, se o resto não tem outro. "Faltou dizer que aceitamos pix" acrescenta, não troca.
func SobreARegra(disse, certa, regra string) bool {
	corpo, _, _ := strings.Cut(disse, equipe.RodapeFontes)
	frases, maior := reFrase.FindAllString(corpo, -1), 0
	for _, f := range frases {
		maior = max(maior, emComum(f, regra))
	}
	daRegra, doResto, outroNumero := 0, 0, false
	for _, f := range frases {
		switch da, n := emComum(f, regra), emComum(f, certa); {
		case da == maior, 2*da >= len(relevantes(f)):
			daRegra = max(daRegra, n)
		case !strings.HasSuffix(f, "?"):
			doResto, outroNumero = max(doResto, n), outroNumero || strings.ContainsAny(f, numeros)
		}
	}
	if daRegra+doResto == 0 {
		return len(relevantes(certa)) < 4 && strings.ContainsAny(certa, numeros) && strings.ContainsAny(regra, numeros) && !outroNumero
	}
	return doResto < daRegra
}

// relevantes são as palavras que dizem o assunto: as de quatro letras ou mais e as que têm número.
func relevantes(t string) []string {
	return slices.DeleteFunc(strings.Fields(semPontuacao(t)), func(p string) bool { return len(p) < 4 && !strings.ContainsAny(p, numeros) })
}

// emComum conta as palavras relevantes de a que também estão em b.
func emComum(a, b string) (n int) {
	deB := relevantes(b)
	for _, p := range relevantes(a) {
		if slices.Contains(deB, p) {
			n++
		}
	}
	return n
}
