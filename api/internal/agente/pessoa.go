package agente

import (
	"strings"
	"unicode"
)

// Motivos da passagem sem modelo (spec 018, cenários 13 e 32).
const (
	MotivoPediuPessoa     = "Pediu para falar com uma pessoa"
	MotivoAssuntoAdvogado = "Assunto para o advogado"
)

// pedidosDePessoa é a lista conservadora do cenário 13, já normalizada (sem acento, minúscula, sem pontuação).
// "pessoa de verdade" fica de fora: é pergunta sobre ser automático, que o agente responde com honestidade.
var pedidosDePessoa = []string{
	"falar com o advogado", "falar com a advogada", "falar com um advogado", "falar com uma advogada",
	"falar com advogado", "falar com o doutor", "falar com a doutora", "falar com o dr", "falar com a dra",
	"falar com uma pessoa", "falar com pessoa", "falar com alguem", "falar com um humano", "falar com humano",
	"falar com atendente", "falar com o atendente", "falar com a atendente", "falar com um atendente",
	"falar com uma atendente", "atendente humano", "atendimento humano",
	"uma pessoa por favor", "nao quero falar com robo", "nao quero robo", "me passa para o advogado",
	"me passa pro advogado", "chama o advogado",
}

var semAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "ê", "e", "è", "e", "í", "i", "ì", "i",
	"ó", "o", "ô", "o", "õ", "o", "ò", "o", "ú", "u", "ü", "u", "ù", "u", "ç", "c",
)

// PediuPessoa devolve o motivo da passagem sem modelo, ou "" se nenhuma mensagem da rajada pede;
// palavras são as do papel (nicho e escritório). Pedido de pessoa ganha de assunto do escritório.
func PediuPessoa(textos []string, palavrasDoPapel []string) string {
	alvos := make([]string, len(textos))
	for i, texto := range textos {
		alvos[i] = " " + strings.Join(palavras(texto), " ") + " "
	}
	switch {
	case algumContem(alvos, pedidosDePessoa):
		return MotivoPediuPessoa
	case algumContem(alvos, palavrasDoPapel):
		return MotivoAssuntoAdvogado
	}
	return ""
}

func algumContem(alvos []string, frases []string) bool {
	for _, alvo := range alvos {
		if contemFrase(alvo, frases) {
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
