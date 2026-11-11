package processo

import (
	"time"
	_ "time/tzdata" // o "hoje" do escritório não pode depender do fuso do contêiner

	"github.com/Crud-Make/nm2/back/internal/plataforma/calendario"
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
	return !calendario.FimDeSemana(d) && !calendario.FeriadoNacional(d)
}
