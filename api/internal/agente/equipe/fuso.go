package equipe

import (
	"strings"
	"time"
)

var fusoSP = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return l
}()

var diasDaSemana = [...]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"}

// Agora diz ao modelo a hora de Brasília, o dia da semana e a data de cada um dos próximos sete dias: só com a data de hoje
// ele erra a conta de "até segunda" (spec 114).
func Agora(t time.Time) string {
	t = t.In(fusoSP)
	dias := make([]string, 7)
	for i := range dias {
		d := t.AddDate(0, 0, i+1)
		dias[i] = diasDaSemana[d.Weekday()] + " " + d.Format("02/01/2006")
	}
	return "Agora: " + t.Format("02/01/2006 15:04") + " (horário de Brasília), " + diasDaSemana[t.Weekday()] +
		". Os próximos dias são " + strings.Join(dias, ", ") + "."
}
