package processo

import (
	"time"
	_ "time/tzdata" // o "hoje" do escritório não pode depender do fuso do contêiner
)

// fusoSP é o calendário do escritório (spec 026, cenário 4); sem a base de fusos, -03 (sem horário de verão desde 2019).
var fusoSP = func() *time.Location {
	if fuso, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return fuso
	}
	return time.FixedZone("-03", -3*60*60)
}()

// HojeSP é a data civil de São Paulo em agora, em 00:00 UTC para comparar com as datas do banco.
func HojeSP(agora time.Time) time.Time {
	return data(agora.In(fusoSP))
}

// data guarda só ano, mês e dia, em 00:00 UTC.
func data(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// DataLimite é o único cálculo do prazo (spec 026, cenário 8): o dia da intimação não conta; em dias úteis do CPC
// pula fim de semana e feriado nacional; corrido conta todo dia, mas o vencimento sem expediente vai ao próximo útil.
// Feriado estadual e municipal não entram.
func DataLimite(intimacao time.Time, dias int, corrido bool) time.Time {
	d := data(intimacao)
	if corrido {
		d = d.AddDate(0, 0, dias)
		for !DiaUtil(d) {
			d = d.AddDate(0, 0, 1)
		}
		return d
	}
	for contados := 0; contados < dias; {
		d = d.AddDate(0, 0, 1)
		if DiaUtil(d) {
			contados++
		}
	}
	return d
}

// diasUteisAte conta os dias úteis depois de hoje até o limite, inclusive; 0 = vence hoje (ou já venceu).
func diasUteisAte(hoje, limite time.Time) int {
	n := 0
	for d := hoje.AddDate(0, 0, 1); !d.After(limite); d = d.AddDate(0, 0, 1) {
		if DiaUtil(d) {
			n++
		}
	}
	return n
}

// DiaUtil diz se o dia conta no prazo: nem fim de semana, nem feriado nacional.
func DiaUtil(d time.Time) bool {
	if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		return false
	}
	return !feriadoNacional(d)
}

// feriadosFixos: Confraternização, Tiradentes, Trabalho, Independência, Aparecida, Finados, República,
// Consciência Negra (Lei 14.759/2023) e Natal.
var feriadosFixos = map[[2]int]bool{
	{1, 1}: true, {4, 21}: true, {5, 1}: true, {9, 7}: true, {10, 12}: true,
	{11, 2}: true, {11, 15}: true, {11, 20}: true, {12, 25}: true,
}

func feriadoNacional(d time.Time) bool {
	if feriadosFixos[[2]int{int(d.Month()), d.Day()}] {
		return true
	}
	// Móveis pela Páscoa: Carnaval (segunda e terça), Sexta-feira Santa e Corpus Christi.
	switch d.Sub(pascoa(d.Year())) / (24 * time.Hour) {
	case -48, -47, -2, 60:
		return true
	}
	return false
}

// pascoa é o domingo de Páscoa pelo algoritmo gregoriano anônimo (Meeus/Jones/Butcher).
func pascoa(ano int) time.Time {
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
