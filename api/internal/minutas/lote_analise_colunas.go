package minutas

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// maxRespostaColuna é o teto de cada resposta da tabela da análise em lote (spec 056, item 26).
const maxRespostaColuna = 500

// reBlocoColunas acha o começo do bloco JSON que a IA põe depois da análise.
var reBlocoColunas = regexp.MustCompile(`\{\s*"colunas"\s*:`)

// perguntasColunas é o fim do pedido da análise de lote: as perguntas da tabela (já tarjadas) e o formato do bloco.
func perguntasColunas(perguntas []string) string {
	var b strings.Builder
	b.WriteString("Depois da análise, responda em poucas palavras cada pergunta abaixo, só com o que está no contexto ")
	b.WriteString("(sem resposta no contexto, escreva \"não consta\"):\n")
	for _, p := range perguntas {
		fmt.Fprintf(&b, "- %s\n", p)
	}
	b.WriteString("Termine a resposta com um bloco JSON, sem nada depois, no formato ")
	b.WriteString(`{"colunas": {"<pergunta exatamente como acima>": "<resposta curta>"}}`)
	return b.String()
}

// separarColunas tira do texto da IA o último bloco {"colunas": {...}} e devolve o texto sem ele e as respostas por
// coluna: chave comparada com a pergunta tarjada (ou a coluna) sem maiúscula, marcadores desfeitos, cortada em 500;
// coluna sem resposta fica vazia; o bloco que não decodifica (truncado) sai do texto mesmo assim, com os valores vazios.
func separarColunas(texto string, colunas, perguntas []string, devolver func(string) string) (string, map[string]string) {
	valores := make(map[string]string, len(colunas))
	for _, c := range colunas {
		valores[c] = ""
	}
	achados := reBlocoColunas.FindAllStringIndex(texto, -1)
	if len(achados) == 0 {
		return texto, valores
	}
	inicio := achados[len(achados)-1][0]
	var bloco struct {
		Colunas map[string]any `json:"colunas"`
	}
	if json.NewDecoder(strings.NewReader(texto[inicio:])).Decode(&bloco) != nil {
		return semCerca(texto[:inicio]), valores // bloco truncado: sai do texto mesmo assim, sem valores
	}
	for i, c := range colunas {
		valores[c] = cortarRunas(strings.TrimSpace(devolver(respostaDe(bloco.Colunas, perguntas[i], c))), maxRespostaColuna)
	}
	return semCerca(texto[:inicio]), valores
}

// respostaDe acha a resposta pela pergunta enviada ou pelo nome da coluna, sem maiúscula nem espaço nas pontas.
func respostaDe(respostas map[string]any, pergunta, coluna string) string {
	for k, v := range respostas {
		k = strings.TrimSpace(k)
		if strings.EqualFold(k, strings.TrimSpace(pergunta)) || strings.EqualFold(k, coluna) {
			if s, ok := v.(string); ok {
				return s
			}
			if v != nil {
				return fmt.Sprint(v)
			}
		}
	}
	return ""
}

// semCerca tira a abertura ```json que a IA às vezes põe antes do bloco.
func semCerca(texto string) string {
	texto = strings.TrimRight(texto, " \t\r\n")
	for _, cerca := range []string{"```json", "```JSON", "```"} {
		if strings.HasSuffix(texto, cerca) {
			return strings.TrimRight(strings.TrimSuffix(texto, cerca), " \t\r\n")
		}
	}
	return texto
}
