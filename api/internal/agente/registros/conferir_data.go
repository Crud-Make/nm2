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

var (
	// rePergunta: frase que termina em "?" (a pergunta de esclarecimento do CACO).
	rePergunta = regexp.MustCompile(`[^.!?\n]*\?`)
	reAno      = regexp.MustCompile(`\b(?:19\d{2}|20\d{2}|2100)\b`)
	reAnoConta = regexp.MustCompile(`\b(?:19\d{2}|20\d{2}|2100)\s+(?:\p{L}+\s+)?(?:` + palavrasDeQuantidade + `)\b`)
)

// semAnosDePergunta tira o ano (1900 a 2100) de uma frase de pergunta ("março de 2025 ou 2026?"): ali é opção de
// esclarecimento, não contagem. Com palavra de quantidade junto ("há 2025 tarefas?") o ano fica e é conferido.
func semAnosDePergunta(t string) string {
	return rePergunta.ReplaceAllStringFunc(t, func(f string) string {
		if reAnoConta.MatchString(f) || reAntesDoNum.MatchString(f) && reAntesAno(f) {
			return f
		}
		return reAno.ReplaceAllString(f, " ")
	})
}

// reAntesAno: o ano vem logo depois de "há", "são", "total de" ("são 2025?"), que fazem dele contagem.
func reAntesAno(f string) bool {
	for _, m := range reAntesDoNum.FindAllStringSubmatch(f, -1) {
		if reAno.MatchString(m[2]) && strings.TrimSpace(m[2]) == reAno.FindString(m[2]) {
			return true
		}
	}
	return false
}
