// Package periodo é o intervalo de dias de São Paulo que as leituras do Caco recebem em de e ate (spec 116).
package periodo

import (
	"fmt"
	"strings"
	"time"
)

const (
	formatoDia       = "02/01/2006"
	dataInvalida     = "Data inválida: de e ate são dias que existem, no formato AAAA-MM-DD."
	periodoInvertido = "Período invertido: de é o primeiro dia e ate é o último."
)

var fusoSP = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("-03", -3*60*60)
	}
	return l
}()

// Dias vai da meia-noite do primeiro dia até a do dia seguinte ao último, em São Paulo; zero é sem limite daquele lado.
type Dias struct{ De, Fim time.Time }

// Ler entende de e ate, cada um opcional, com os dois dias incluídos; a recusa vai a quem pediu como está.
func Ler(de, ate string) (d Dias, recusa string) {
	var ok [2]bool
	d.De, ok[0] = dia(de)
	d.Fim, ok[1] = dia(ate)
	if !ok[0] || !ok[1] {
		return Dias{}, dataInvalida
	}
	if d.Fim.IsZero() {
		return d, ""
	}
	if d.Fim.Before(d.De) {
		return Dias{}, periodoInvertido
	}
	d.Fim = d.Fim.AddDate(0, 0, 1)
	return d, ""
}

func dia(s string) (time.Time, bool) {
	if s = strings.TrimSpace(s); s == "" {
		return time.Time{}, true
	}
	t, err := time.ParseInLocation(time.DateOnly, s, fusoSP)
	return t, err == nil
}

// Vazio diz que ninguém pediu período.
func (d Dias) Vazio() bool { return d.De.IsZero() && d.Fim.IsZero() }

// Tem diz se o instante cai no período.
func (d Dias) Tem(t time.Time) bool { return !t.Before(d.De) && (d.Fim.IsZero() || t.Before(d.Fim)) }

// TemDia é o Tem da data sem hora, que os módulos guardam em 00:00 UTC e em São Paulo cairia na véspera.
func (d Dias) TemDia(dia time.Time) bool {
	return d.Tem(time.Date(dia.Year(), dia.Month(), dia.Day(), 0, 0, 0, 0, fusoSP))
}

// String diz o período como a resposta o mostra.
func (d Dias) String() string {
	de, ate := d.De.Format(formatoDia), d.Fim.AddDate(0, 0, -1).Format(formatoDia)
	switch {
	case d.Vazio():
		return "sem limite de dias"
	case d.Fim.IsZero():
		return "de " + de + " em diante"
	case d.De.IsZero():
		return "até " + ate
	}
	return "de " + de + " a " + ate + ", os dois dias incluídos"
}

// FimDeSemanaDepois são os dias que faltam até o domingo quando o período acaba na sexta ou no sábado; fora disso, nenhum dia.
func (d Dias) FimDeSemanaDepois() Dias {
	switch {
	case !d.Fim.IsZero() && d.Fim.Weekday() == time.Saturday: // Fim é o dia seguinte ao último
		return Dias{De: d.Fim, Fim: d.Fim.AddDate(0, 0, 2)}
	case !d.Fim.IsZero() && d.Fim.Weekday() == time.Sunday:
		return Dias{De: d.Fim, Fim: d.Fim.AddDate(0, 0, 1)}
	}
	nenhum := time.Unix(0, 0)
	return Dias{De: nenhum, Fim: nenhum}
}

// AvisoDoFimDeSemana diz quantos prazos ficaram logo depois do período.
func AvisoDoFimDeSemana(n int) string {
	return fmt.Sprintf("o período parou antes do domingo e no fim de semana logo depois vencem mais %d prazos de processo, fora do total: a semana "+
		"vai até o domingo; se a pergunta é da semana, leia de novo com ate no domingo", n)
}
