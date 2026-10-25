package agente

import (
	"regexp"
	"strings"
)

// termosInternos são palavras do sistema que o cliente não deve ler (cenário 19, veto 4), já normalizadas.
// "turno" e "veto" ficam de fora: são português comum ("turno da manhã", "veto da lei") e barrariam o cliente.
var termosInternos = []string{"tenant", "x agente"}

// identificadorInterno pega nome de ferramenta, tabela ou etapa escrito em snake_case (passar_ao_humano, turnos_agente).
var identificadorInterno = regexp.MustCompile(`[a-z0-9]+(?:_[a-z0-9]+)+`)

// similaridadeDeRepeticao e repeticoesToleradas: a 3ª mensagem quase igual é vetada (cenário 19, veto 5).
const (
	similaridadeDeRepeticao = 0.8
	repeticoesToleradas     = 2
)

// email sai do texto antes do snake_case: maria_souza@exemplo.com não é termo interno.
var email = regexp.MustCompile(`\S+@\S+`)

// termoInterno devolve o primeiro termo interno achado no texto, ou "".
func termoInterno(texto string) string {
	semEmail := email.ReplaceAllString(strings.ToLower(texto), " ")
	if id := identificadorInterno.FindString(semEmail); id != "" {
		return id
	}
	alvo := " " + strings.Join(palavras(texto), " ") + " "
	for _, termo := range termosInternos {
		if strings.Contains(alvo, " "+termo+" ") {
			return termo
		}
	}
	return ""
}

// repetida diz se o texto seria a 3ª mensagem quase igual entre as saídas da conversa.
func repetida(texto string, saidas []string) bool {
	iguais := 0
	for _, saida := range saidas {
		if jaccard(texto, saida) >= similaridadeDeRepeticao {
			iguais++
		}
	}
	return iguais >= repeticoesToleradas
}

// jaccard é a semelhança entre os conjuntos de palavras dos dois textos, de 0 a 1.
func jaccard(a, b string) float64 {
	ca, cb := conjunto(a), conjunto(b)
	uniao := len(ca)
	comuns := 0
	for p := range cb {
		if _, ok := ca[p]; ok {
			comuns++
		} else {
			uniao++
		}
	}
	if uniao == 0 {
		return 0
	}
	return float64(comuns) / float64(uniao)
}

func conjunto(texto string) map[string]struct{} {
	c := map[string]struct{}{}
	for _, p := range palavras(texto) {
		c[p] = struct{}{}
	}
	return c
}
