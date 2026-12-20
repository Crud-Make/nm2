package registros

import (
	"regexp"
	"strconv"
	"time"
)

// Prazo relativo (revisão da Fase 2, achado 5): "amanhã", "hoje", "ontem", "semana que vem", "em N dias" só passam
// se a ferramenta devolveu um prazoEm que caia no dia ou na semana, contados da hora da pergunta no fuso de Brasília.
var (
	reRelativo = regexp.MustCompile(`\b(depois de amanha|anteontem|amanha|ontem|hoje|semana que vem|proxima semana|` +
		`(?:nesta|esta|essa|nessa) semana|(?:em|daqui a) (\d{1,3}) dias?|(?:nos )?proximos (\d{1,3}) dias)\b`)
	rePrazo = regexp.MustCompile(`\b(venc|prazo|entreg|expir)`)
)

// prazosRelativosConferem: cada expressão relativa precisa de um prazo devolvido no intervalo dela; "hoje" só conta
// em frase de prazo ("vence hoje"), porque "base atual de hoje" não é prazo.
func prazosRelativosConferem(t string, c *colhido) bool {
	agora := c.agora.In(fusoBrasilia)
	hoje := time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, fusoBrasilia)
	for _, f := range frases(t) {
		for _, m := range reRelativo.FindAllStringSubmatch(f, -1) {
			if m[1] == "hoje" && !rePrazo.MatchString(f) {
				continue
			}
			de, ate := intervaloRelativo(m, hoje)
			if !c.prazoEntre(de, ate) {
				return false
			}
		}
	}
	return true
}

// intervaloRelativo devolve o primeiro e o último dia (inclusive) que a expressão cobre.
func intervaloRelativo(m []string, hoje time.Time) (time.Time, time.Time) {
	dia := func(n int) time.Time { return hoje.AddDate(0, 0, n) }
	segunda := dia(-((int(hoje.Weekday()) + 6) % 7))
	switch {
	case m[1] == "hoje":
		return hoje, hoje
	case m[1] == "amanha":
		return dia(1), dia(1)
	case m[1] == "depois de amanha":
		return dia(2), dia(2)
	case m[1] == "ontem":
		return dia(-1), dia(-1)
	case m[1] == "anteontem":
		return dia(-2), dia(-2)
	case m[2] != "":
		n, _ := strconv.Atoi(m[2]) // o grupo só casa dígitos
		return dia(n), dia(n)
	case m[3] != "":
		n, _ := strconv.Atoi(m[3])
		return dia(1), dia(n)
	case m[1] == "semana que vem" || m[1] == "proxima semana":
		return segunda.AddDate(0, 0, 7), segunda.AddDate(0, 0, 13)
	}
	return segunda, segunda.AddDate(0, 0, 6) // esta semana
}

func (c *colhido) prazoEntre(de, ate time.Time) bool {
	for d := de; !d.After(ate); d = d.AddDate(0, 0, 1) {
		if c.prazos[d.Format("2006-01-02")] {
			return true
		}
	}
	return false
}
