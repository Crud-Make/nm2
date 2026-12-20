package registros

import (
	"regexp"
	"strings"
)

// Data no padrão brasileiro e fuso (rodada 2, 45#38 e 21#13): a data citada é DD/MM/AAAA e tem de casar com uma
// devolvida (semDatas; a mês/dia invertida não casa e reprova); a hora junto da data tem de ser o horário local
// devolvido (America/Sao_Paulo); AM/PM é formato americano e fuso IANA que não seja America/Sao_Paulo reprova.
// "America/Sao_Paulo" e "horário de Brasília" são formato de data, não nome de pessoa.
var (
	reDataHora = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{4}),?[ \t]+(?:as[ \t]+)?(\d{1,2})(?::|h)(\d{2})\b`)
	reAMPM     = regexp.MustCompile(`\b\d{1,2}(?::\d{2})?[ \t]*(?:am|pm|a\.m\.|p\.m\.)(?:[^\p{L}]|$)`)
	reFusoIANA = regexp.MustCompile(`(?i)\b(?:africa|america|antarctica|asia|atlantic|australia|europe|indian|pacific|etc)` +
		`/[a-z_]+(?:/[a-z_]+)?\b`)
	reAMPMCaixa = regexp.MustCompile(`(?i)(\d)([ \t]*)(?:am|pm)\b`)
)

const fusoLocal = "america/sao_paulo"

// semFusos tira do texto original o nome do fuso e o AM/PM, para a conferência de nome não lê-los como pessoa; a
// de data (semHoras) é quem os barra.
func semFusos(texto string) string {
	texto = reFusoIANA.ReplaceAllString(texto, " ")
	return reAMPMCaixa.ReplaceAllString(texto, "$1$2")
}

// semHoras confere, no texto normalizado, o AM/PM, o fuso e a hora junto da data; deixa a data para semDatas e tira
// a hora e o fuso do texto, para não contarem como número.
func semHoras(t string, c *colhido) (string, bool) {
	t = semMesesDePergunta(t)
	ok := !reAMPM.MatchString(t)
	t = reFusoIANA.ReplaceAllStringFunc(t, func(z string) string {
		ok = ok && z == fusoLocal
		return " "
	})
	t = reDataHora.ReplaceAllStringFunc(t, func(s string) string {
		m := reDataHora.FindStringSubmatch(s)
		if !c.horarios[m[3]+"-"+dois(m[2])+"-"+dois(m[1])+" "+dois(m[4])+":"+m[5]] {
			ok = false
		}
		return m[1] + "/" + m[2] + "/" + m[3]
	})
	return t, ok
}

const anoRe = `(?:19\d{2}|20\d{2}|2100)`

var (
	// rePergunta: frase que termina em "?" (a pergunta de esclarecimento do CACO); ponto colado ("ex.:") não a encerra.
	rePergunta = regexp.MustCompile(`(?:[^!?\n.]|\.\S)*\?`)
	// reAnoDeData: ano em posição de data, depois de mês, "de", "em" ou "ano", com as opções seguintes ("de 2025 ou 2026").
	reAnoDeData = regexp.MustCompile(`\b(?:` + strings.Join(nomesMeses, "|") + `|de|em|ano)\s+` + anoRe +
		`(?:\s*(?:,|ou|e)\s*` + anoRe + `)*\b`)
	// reOpcoesDeAno: "2025 ou 2026" na pergunta ("quer que eu conte 2026 ou 2025?").
	reOpcoesDeAno = regexp.MustCompile(`\b` + anoRe + `(?:\s*(?:,|ou)\s*` + anoRe + `)+\b`)
	// reMesDeAno: "março de 2025" ou "março/2025" (só mês e ano, sem dia).
	reMesDeAno = regexp.MustCompile(`\b(?:` + strings.Join(nomesMeses, "|") + `)(?:[ \t]+de[ \t]+|/|[ \t]+)` + anoRe + `\b`)
	reAno      = regexp.MustCompile(`\b` + anoRe + `\b`)
	reAnoConta = regexp.MustCompile(`\b` + anoRe + `\s+(?:\p{L}+\s+)?(?:` + palavrasDeQuantidade + `)\b`)
)

// semAnosDePergunta tira, de uma frase de pergunta, o ano que é opção de data ("março de 2025 ou 2026?", "em 2025?",
// "2026 ou 2025?"): ali é esclarecimento, não contagem. Ano em posição de contagem
// ("há 2025 tarefas?", "seriam 2031 no espaço, confirma?") fica e é conferido.
func semAnosDePergunta(t string) string {
	return rePergunta.ReplaceAllStringFunc(t, func(f string) string {
		if reAnoConta.MatchString(f) {
			return f
		}
		f = reAnoDeData.ReplaceAllStringFunc(f, func(s string) string { return reAno.ReplaceAllString(s, " ") })
		return reOpcoesDeAno.ReplaceAllString(f, " ")
	})
}

// semMesesDePergunta tira, de uma frase de pergunta sem palavra de quantidade, o mês com ano ("você quis março de 2025
// ou março de 2026?"): é opção de esclarecimento, não data afirmada. Data com dia (DD/MM/AAAA) continua conferida.
func semMesesDePergunta(t string) string {
	return rePergunta.ReplaceAllStringFunc(t, func(f string) string {
		if reAnoConta.MatchString(f) {
			return f
		}
		return reMesDeAno.ReplaceAllString(f, " ")
	})
}
