package orquestrador

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/processos"
)

var (
	reDias = regexp.MustCompile(`(?i)\b(\d{1,3}|dois|tr[êe]s|quatro|cinco|seis|sete|oito|dez|doze|quinze|vinte|trinta|quarenta|sessenta|noventa|quarenta e cinco|cento e vinte|cento e oitenta)\s*(?:\([^)\n]{1,30}\)\s*)?dias?\b(?:\s+(?:[úu]teis|corridos))?`)
	// diasPorExtenso são os prazos que a lei costuma escrever.
	diasPorExtenso = map[string]int{"dois": 2, "três": 3, "tres": 3, "quatro": 4, "cinco": 5, "seis": 6, "sete": 7, "oito": 8, "dez": 10,
		"doze": 12, "quinze": 15, "vinte": 20, "trinta": 30, "quarenta": 40, "quarenta e cinco": 45, "sessenta": 60, "noventa": 90,
		"cento e vinte": 120, "cento e oitenta": 180}
	reListaDeDias  = regexp.MustCompile(`(?i)\b(\d{1,3}(?:\s*(?:\([^)\n]{1,30}\)\s*)?(?:,|\be\b|\bou\b|\ba\b)\s*\d{1,3})+)\s*(?:\([^)\n]{1,30}\)\s*)?dias\b`)
	reDiasNoJSON   = regexp.MustCompile(`"dias":\s*(\d{1,3})\b`)
	reColunaDeDias = regexp.MustCompile(`(?i)\|[^|\n]*\bdias\b[^|\n]*\|`)

	reFalaDePrazo = regexp.MustCompile(`(?i)\bprazos?\b|recorr|recurso|contest|embarg|agrav|apela|impugna|manifesta|intima|[úu]teis|corridos`)
	reJaCorreu    = regexp.MustCompile(`(?i)\bfaltam?\b|\bh[áa]\s+\S+\s+dias|atras`) // conta de data, não regra
	reFimDaFrase  = regexp.MustCompile(`[.!?;]\s|\n`)
	reEmDobro     = regexp.MustCompile(`(?i)\bem dobro\b`)

	// O prazo de tarefa, cobrança ou follow-up não é processual: ou a frase não fala de ato do processo, ou o liga à tarefa.
	reDeTarefa       = regexp.MustCompile(`(?i)\b(?:tarefas?|cobran[çc]as?|cobrar|follow-?ups?|retornos?|lembretes?)\b`)
	reAtoDoProcesso  = regexp.MustCompile(`(?i)recorr|recurso|contest|embarg|agrav|apela|impugna|manifesta|intima|processua|a[çc][ãa]o de cobran`)
	rePrazoDaTarefa  = regexp.MustCompile(`(?i)\bprazo d[aeo]s? (?:tarefa|follow-?up|retorno|lembrete)|\b(?:tarefa|follow-?up|retorno|lembrete)s?\b[^:]*\bcom (?:o )?prazo (?:de|em)\b`)
	areasComProcesso = []string{dominioProcessos, dominioAcervo, dominioLeis, dominioJurisp, dominioCoord, dominioNenhum}
)

// falaDePrazoProcessual diz se o prazo em dias da área é o do processo (spec 113, item 3).
func falaDePrazoProcessual(dominio string) bool { return slices.Contains(areasComProcesso, dominio) }

type diasCitados struct {
	n     int
	texto string
}

func diasDe(texto string) []diasCitados {
	var ds []diasCitados
	for _, m := range reDias.FindAllStringSubmatch(texto, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			n = diasPorExtenso[strings.ToLower(m[1])]
		}
		ds = append(ds, diasCitados{n, m[0]})
	}
	return ds
}

// diasLidos são os números de dias de um texto lido, também os da lista ("5, 10 ou 15 dias"), do JSON do sistema e da tabela
// que traz "dias" só no título da coluna.
func diasLidos(texto string) map[int]bool {
	dias := map[int]bool{}
	for _, d := range diasDe(texto) {
		dias[d.n] = true
	}
	por := func(numero string) {
		if n, err := strconv.Atoi(strings.TrimSpace(numero)); err == nil {
			dias[n] = true
		}
	}
	for _, m := range reListaDeDias.FindAllStringSubmatch(texto, -1) {
		for _, n := range reNumeroLido.FindAllString(m[1], -1) {
			por(n)
		}
	}
	for _, m := range reDiasNoJSON.FindAllStringSubmatch(texto, -1) {
		por(m[1])
	}
	if reColunaDeDias.MatchString(texto) {
		for celula := range strings.SplitSeq(texto, "|") {
			por(celula)
		}
	}
	return dias
}

// prazosSemFonte são os prazos em dias que a resposta afirma sem o número estar no que se leu ou no que a pessoa escreveu; o
// prazo em dobro vale pelo simples que foi lido.
func prazosSemFonte(resposta string, ls []lido) []string {
	lidos := func(n int) bool {
		// o cálculo de prazo repete os dias que o modelo mandou: não os confirma
		return slices.ContainsFunc(ls, func(l lido) bool { return l.dias[n] && l.origem != processos.CalcularPrazo.Nome })
	}
	var out []string
	for _, frase := range reFimDaFrase.Split(resposta, -1) {
		if !reFalaDePrazo.MatchString(frase) || reJaCorreu.MatchString(frase) || reDeTarefa.MatchString(frase) && !reAtoDoProcesso.MatchString(frase) {
			continue
		}
		emDobro := reEmDobro.MatchString(frase)
		for parte := range strings.SplitSeq(frase, ",") {
			if rePrazoDaTarefa.MatchString(parte) {
				continue
			}
			for _, d := range diasDe(parte) {
				texto := "prazo de " + strings.ToLower(d.texto)
				if !lidos(d.n) && !(emDobro && d.n%2 == 0 && lidos(d.n/2)) && !slices.Contains(out, texto) {
					out = append(out, texto)
				}
			}
		}
	}
	return out
}
