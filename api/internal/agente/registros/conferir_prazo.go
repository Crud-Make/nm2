package registros

import (
	"regexp"
	"slices"
	"strings"
	"time"
)

// Prazo relativo (revisão da Fase 2, achado 5; etapa complementar, item 5): "amanhã", "hoje", "ontem", "semana que
// vem", "em N dias" (também por extenso), "sexta", "até o fim do mês", "mês que vem" só passam se a ferramenta
// devolveu um prazoEm que caia no intervalo, contado da hora da pergunta no fuso de Brasília.
var (
	reRelativo = regexp.MustCompile(`\b(depois de amanha|anteontem|amanha|ontem|hoje|semana que vem|proxima semana|` +
		`(?:nesta|esta|essa|nessa) semana|(?:ate )?(?:o )?fim (?:da|desta) semana|(?:ate )?(?:o )?fim (?:do|deste) mes|` +
		`(?:neste|este|esse|nesse) mes|mes que vem|proximo mes|` +
		`(?:em|daqui a) ` + reNumero + ` dias?|(?:nos )?proximos ` + reNumero + ` dias|` +
		`(?:(proxima|proximo|nesta|neste|na|no|venc\w*|entreg\w*|ate|expir\w*) )?(segunda|terca|quarta|quinta|sexta|sabado|domingo)(-feira)?)\b`)
	rePrazo = regexp.MustCompile(`\b(venc|prazo|entreg|expir|limite|atras)`)
	// reDaBase: frase que fala da base ou da consulta, onde "hoje" é a data dos dados, não prazo.
	reDaBase     = regexp.MustCompile(`\b(base|fotografia|consulta|dados|atualizad)`)
	diasDaSemana = []string{"domingo", "segunda", "terca", "quarta", "quinta", "sexta", "sabado"}
)

// prazosRelativosConferem: cada expressão relativa precisa de um prazo devolvido no intervalo dela. "hoje" fora de
// frase de prazo conta, menos na frase da base ("base atual de hoje"); dia da semana só conta com "-feira" ou logo
// depois de "vence", "até", "na", "nesta", "próxima" ("a segunda tarefa" não é segunda-feira).
func prazosRelativosConferem(t string, c *colhido) bool {
	agora := c.agora.In(fusoBrasilia)
	hoje := time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, fusoBrasilia)
	for _, f := range frases(t) {
		for _, m := range reRelativo.FindAllStringSubmatch(f, -1) {
			if (m[1] == "hoje" && !rePrazo.MatchString(f) && reDaBase.MatchString(f)) ||
				(m[5] != "" && m[4] == "" && m[6] == "") {
				continue
			}
			if !c.prazoEm(intervalosRelativos(m, hoje)) {
				return false
			}
		}
	}
	return true
}

// intervalosRelativos devolve os intervalos (primeiro e último dia, inclusive) que a expressão pode cobrir.
func intervalosRelativos(m []string, hoje time.Time) [][2]time.Time {
	dia := func(n int) time.Time { return hoje.AddDate(0, 0, n) }
	um := func(n int) [][2]time.Time { return [][2]time.Time{{dia(n), dia(n)}} }
	switch e := m[1]; {
	case e == "hoje":
		return um(0)
	case e == "amanha":
		return um(1)
	case e == "depois de amanha":
		return um(2)
	case e == "ontem":
		return um(-1)
	case e == "anteontem":
		return um(-2)
	case m[2] != "":
		n, _ := lerNumero(m[2])
		return um(n)
	case m[3] != "":
		n, _ := lerNumero(m[3])
		return [][2]time.Time{{dia(1), dia(n)}}
	case m[5] != "":
		d := (slices.Index(diasDaSemana, m[5]) - int(hoje.Weekday()) + 7) % 7
		if m[4] == "proxima" || m[4] == "proximo" {
			return append(um(d), um(d+7)...)
		}
		return append(um(d), um(d-7)...) // "vence sexta" ou "venceu na sexta"
	}
	return [][2]time.Time{semanaOuMes(m[1], hoje)}
}

// semanaOuMes cobre "semana que vem", "fim da semana", "fim do mês", "este mês", "mês que vem" e "esta semana".
func semanaOuMes(e string, hoje time.Time) [2]time.Time {
	segunda := hoje.AddDate(0, 0, -((int(hoje.Weekday()) + 6) % 7))
	inicioMes := time.Date(hoje.Year(), hoje.Month(), 1, 0, 0, 0, 0, fusoBrasilia)
	fimMes := inicioMes.AddDate(0, 1, -1)
	proximo := strings.Contains(e, "que vem") || strings.HasPrefix(e, "proxim")
	switch {
	case strings.Contains(e, "semana") && proximo:
		return [2]time.Time{segunda.AddDate(0, 0, 7), segunda.AddDate(0, 0, 13)}
	case strings.Contains(e, "semana") && strings.Contains(e, "fim"):
		return [2]time.Time{hoje, segunda.AddDate(0, 0, 6)}
	case strings.Contains(e, "fim"):
		return [2]time.Time{hoje, fimMes}
	case strings.Contains(e, "mes") && proximo:
		return [2]time.Time{inicioMes.AddDate(0, 1, 0), inicioMes.AddDate(0, 2, -1)}
	case strings.Contains(e, "mes"):
		return [2]time.Time{inicioMes, fimMes}
	}
	return [2]time.Time{segunda, segunda.AddDate(0, 0, 6)} // esta semana
}

func (c *colhido) prazoEm(is [][2]time.Time) bool {
	return slices.ContainsFunc(is, func(i [2]time.Time) bool { return c.prazoEntre(i[0], i[1]) })
}

func (c *colhido) prazoEntre(de, ate time.Time) bool {
	for d := de; !d.After(ate); d = d.AddDate(0, 0, 1) {
		if c.prazos[d.Format("2006-01-02")] {
			return true
		}
	}
	return false
}
