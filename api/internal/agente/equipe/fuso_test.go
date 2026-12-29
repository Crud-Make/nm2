package equipe

import (
	"testing"
	"time"
)

// Às 23h30 de Brasília já é outro dia em UTC, e a semana seguinte vira o ano: vale o dia de Brasília.
func TestAgora_DiaDaSemanaEOsProximosSete(t *testing.T) {
	const quero = "Agora: 29/12/2026 23:30 (horário de Brasília), terça-feira. Os próximos dias são quarta-feira 30/12/2026, " +
		"quinta-feira 31/12/2026, sexta-feira 01/01/2027, sábado 02/01/2027, domingo 03/01/2027, segunda-feira 04/01/2027, " +
		"terça-feira 05/01/2027."
	if got := Agora(time.Date(2026, 12, 30, 2, 30, 0, 0, time.UTC)); got != quero {
		t.Errorf("Agora = %q, quero %q", got, quero)
	}
}
