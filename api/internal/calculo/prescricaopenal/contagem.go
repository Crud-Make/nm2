package prescricaopenal

import "time"

// convencaoContagem é a linha do quadro de critérios que explica a conta de datas (CP art. 10).
const convencaoContagem = "o dia do começo conta: prazo de N anos a partir de D termina em D + N anos − 1 dia " +
	"(ex.: 10/03/2022 + 2 anos → 09/03/2024); sem o dia de igual número no mês final (29/02, 31), termina no último dia " +
	"desse mês; não se prorroga em feriado"

// suspensao é um período em que o prazo não corre, de e ate inclusive.
type suspensao struct {
	motivo  string
	de, ate time.Time
	aberta  bool // sem data de fim: ainda suspensa na data de referência
}

// fimDoPrazo é o último dia de um prazo de n meses que começa em inicio (CP art. 10).
func fimDoPrazo(inicio time.Time, meses int) time.Time {
	alvo := time.Date(inicio.Year(), inicio.Month()+time.Month(meses), 1, 0, 0, 0, 0, time.UTC)
	ultimo := alvo.AddDate(0, 1, -1).Day()
	if inicio.Day() > ultimo {
		return alvo.AddDate(0, 0, ultimo-1)
	}
	return alvo.AddDate(0, 0, inicio.Day()-2)
}

// diasEntre conta os dias de a até b, sem contar b.
func diasEntre(a, b time.Time) int { return int(b.Sub(a).Hours() / 24) }

// contagem é o fim de um prazo com as suspensões que caíram nele.
type contagem struct {
	fim       time.Time
	suspensos int
	aberta    bool
}

// contar estende o fim do prazo pelos dias suspensos entre o início e limite (o marco seguinte); as suspensões vêm
// em ordem e sem sobreposição, e cada uma empurra o fim, podendo alcançar a seguinte.
func contar(inicio time.Time, meses int, limite time.Time, ss []suspensao) contagem {
	c := contagem{fim: fimDoPrazo(inicio, meses)}
	for _, s := range ss {
		if s.ate.Before(inicio) || s.de.After(c.fim) || s.de.After(limite) {
			continue
		}
		de := s.de
		if de.Before(inicio) {
			de = inicio
		}
		n := diasEntre(de, s.ate) + 1
		c.fim = c.fim.AddDate(0, 0, n)
		c.suspensos += n
		c.aberta = c.aberta || s.aberta
	}
	return c
}
