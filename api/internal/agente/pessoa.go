package agente

import (
	"strings"
	"unicode"
)

// MotivoPediuPessoa é o motivo gravado quando o cliente pede uma pessoa (spec 018, cenário 13).
const MotivoPediuPessoa = "Pediu para falar com uma pessoa"

// pedidosDePessoa é a lista conservadora do cenário 13, já normalizada (sem acento, minúscula, sem pontuação).
var pedidosDePessoa = []string{
	"falar com o advogado", "falar com a advogada", "falar com um advogado", "falar com uma advogada",
	"falar com advogado", "falar com o doutor", "falar com a doutora", "falar com o dr", "falar com a dra",
	"falar com uma pessoa", "falar com pessoa", "falar com alguem", "falar com um humano", "falar com humano",
	"falar com atendente", "falar com o atendente", "falar com a atendente", "falar com um atendente",
	"falar com uma atendente", "atendente humano", "atendimento humano", "pessoa de verdade",
	"uma pessoa por favor", "nao quero falar com robo", "nao quero robo", "me passa para o advogado",
	"me passa pro advogado", "chama o advogado",
}

var semAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "ê", "e", "è", "e", "í", "i", "ì", "i",
	"ó", "o", "ô", "o", "õ", "o", "ò", "o", "ú", "u", "ü", "u", "ù", "u", "ç", "c",
)

// PediuPessoa diz se alguma mensagem da rajada pede uma pessoa; extras são as palavras do escritório.
func PediuPessoa(textos []string, extras []string) bool {
	for _, texto := range textos {
		alvo := " " + strings.Join(palavras(texto), " ") + " "
		if contemFrase(alvo, pedidosDePessoa) || contemFrase(alvo, extras) {
			return true
		}
	}
	return false
}

// contemFrase confere frase inteira, para "pessoal" não casar com "pessoa".
func contemFrase(alvo string, frases []string) bool {
	for _, frase := range frases {
		f := strings.Join(palavras(frase), " ")
		if f != "" && strings.Contains(alvo, " "+f+" ") {
			return true
		}
	}
	return false
}

// palavras devolve as palavras do texto em minúscula, sem acento e sem pontuação.
func palavras(texto string) []string {
	limpo := semAcento.Replace(strings.ToLower(texto))
	return strings.FieldsFunc(limpo, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}
