package rescisao

import "time"

// dia é a data sem hora, em UTC.
func dia(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }

// maisMeses soma n meses; o dia que não existe no mês de chegada vira o último dia dele (31/01 + 1 = 28/02).
func maisMeses(t time.Time, n int) time.Time {
	primeiro := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	ultimo := primeiro.AddDate(0, 1, -1).Day()
	return time.Date(primeiro.Year(), primeiro.Month(), min(t.Day(), ultimo), 0, 0, 0, 0, time.UTC)
}

// diasEntre conta os dias de a até b, os dois inclusive; 0 se b é antes de a.
func diasEntre(a, b time.Time) int {
	if b.Before(a) {
		return 0
	}
	return int(dia(b).Sub(dia(a)).Hours()/24) + 1
}

// competencia é o "aaaa-mm" da data.
func competencia(t time.Time) string { return t.Format("2006-01") }

// DiasDeAviso é o aviso prévio proporcional da Lei 12.506/2011: 30 dias mais 3 por ano completo de serviço até a
// dispensa, até 90 dias (trabalhista.md §2.2 A).
func DiasDeAviso(admissao, dispensa time.Time) int {
	anos := 0
	for anos < 20 && !maisMeses(dia(admissao), 12*(anos+1)).After(dia(dispensa)) {
		anos++
	}
	return 30 + 3*anos
}
