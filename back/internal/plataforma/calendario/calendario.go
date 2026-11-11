// Package calendario é o calendário forense único: feriados nacionais, forenses da Lei 5.010/66 e suspensão do art. 220.
package calendario

import "time"

// Origem diz de onde vem o dia sem expediente.
type Origem string

// Origens possíveis de um dia sem expediente.
const (
	Nacional  Origem = "nacional"
	Forense   Origem = "forense"
	Local     Origem = "local"
	Suspensao Origem = "suspensao"
)

// Feriado é um dia sem expediente, com o nome que vai no passo a passo.
type Feriado struct {
	Nome   string
	Origem Origem
}

// fixos: Confraternização, Tiradentes, Trabalho, Independência, Aparecida, Finados, República,
// Consciência Negra (Lei 14.759/2023) e Natal.
var fixos = map[[2]int]Feriado{
	{1, 1}: {"Confraternização Universal", Nacional}, {4, 21}: {"Tiradentes", Nacional},
	{5, 1}: {"Dia do Trabalho", Nacional}, {9, 7}: {"Independência", Nacional},
	{10, 12}: {"Nossa Senhora Aparecida", Nacional}, {11, 2}: {"Finados", Nacional},
	{11, 15}: {"Proclamação da República", Nacional}, {11, 20}: {"Consciência Negra", Nacional},
	{12, 25}: {"Natal", Nacional},
	// Lei 5.010/66, art. 62: sem expediente na Justiça Federal.
	{1, 6}: {"Dia de Reis (forense)", Forense}, {8, 11}: {"Dia do Advogado", Forense},
	{10, 28}: {"Dia do Servidor Público", Forense}, {11, 1}: {"Todos os Santos", Forense},
	{12, 8}: {"Nossa Senhora da Conceição", Forense}, {12, 24}: {"Véspera de Natal", Forense},
	{12, 31}: {"Véspera de Ano Novo", Forense},
}

// moveis: dias contados da Páscoa. Carnaval e Corpus Christi ficam nacionais, como o prazo da spec 026 já contava.
var moveis = map[int]Feriado{
	-48: {"Carnaval (segunda)", Nacional}, -47: {"Carnaval (terça)", Nacional},
	-46: {"Quarta-feira de Cinzas", Forense}, -2: {"Sexta-feira Santa", Nacional}, 60: {"Corpus Christi", Nacional},
}

// Do devolve o feriado de calendário do dia (nacional ou forense), sem fim de semana, suspensão nem local.
func Do(d time.Time) (Feriado, bool) {
	d = Data(d)
	if f, ok := fixos[[2]int{int(d.Month()), d.Day()}]; ok {
		return f, true
	}
	f, ok := moveis[int(d.Sub(Pascoa(d.Year()))/(24*time.Hour))]
	return f, ok
}

// FeriadoNacional diz se o dia é feriado nacional (o único que o prazo da spec 026 conta).
func FeriadoNacional(d time.Time) bool {
	f, ok := Do(d)
	return ok && f.Origem == Nacional
}

// FimDeSemana diz se o dia é sábado ou domingo.
func FimDeSemana(d time.Time) bool {
	return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
}

// Data guarda só ano, mês e dia, em 00:00 UTC.
func Data(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// Pascoa é o domingo de Páscoa pelo algoritmo gregoriano anônimo (Meeus/Jones/Butcher).
func Pascoa(ano int) time.Time {
	a, b, c := ano%19, ano/100, ano%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	mes := (h + l - 7*m + 114) / 31
	dia := (h+l-7*m+114)%31 + 1
	return time.Date(ano, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
}
