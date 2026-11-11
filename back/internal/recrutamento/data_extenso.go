package recrutamento

import (
	"fmt"
	"time"

	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

var (
	diasSemana = [...]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"}
	meses      = [...]string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}
)

// dataPorExtenso escreve a data em pt-BR no fuso de São Paulo (spec 048 cenário 15):
// "terça-feira, 10 de novembro de 2026, às 14h00".
func dataPorExtenso(t time.Time) string {
	t = t.In(tarefa.FusoSP)
	return fmt.Sprintf("%s, %d de %s de %d, às %02dh%02d",
		diasSemana[t.Weekday()], t.Day(), meses[t.Month()-1], t.Year(), t.Hour(), t.Minute())
}
