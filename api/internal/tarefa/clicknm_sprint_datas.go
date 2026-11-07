package tarefa

import (
	"strconv"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/calendario"
)

// RegraSprint é a parte da config das sprints que decide datas e nome (spec 055-J).
type RegraSprint struct {
	DuracaoSemanas int
	DiaInicio      time.Weekday
	PularNaoUteis  bool
	ModeloNome     string
}

// DatasPrimeiraSprint: começa hoje se hoje é o dia de início, senão no próximo dia de início.
func DatasPrimeiraSprint(r RegraSprint, hoje time.Time) (inicio, fim time.Time) {
	inicio = proximoDia(calendario.Data(hoje), r.DiaInicio)
	return inicio, fimDaSprint(r, inicio)
}

// DatasSprintSeguinte: começa no primeiro dia de início depois do fim da anterior.
func DatasSprintSeguinte(r RegraSprint, fimAnterior time.Time) (inicio, fim time.Time) {
	inicio = proximoDia(calendario.Data(fimAnterior).AddDate(0, 0, 1), r.DiaInicio)
	return inicio, fimDaSprint(r, inicio)
}

// NomeSprint troca {N}, {INICIO} e {FIM} do modelo (datas em dd/mm).
func NomeSprint(modelo string, numero int, inicio, fim time.Time) string {
	return strings.NewReplacer("{N}", strconv.Itoa(numero), "{INICIO}", inicio.Format("02/01"),
		"{FIM}", fim.Format("02/01")).Replace(modelo)
}

// proximoDia é o próprio dia, se cai no dia da semana pedido, ou o próximo.
func proximoDia(d time.Time, dia time.Weekday) time.Time {
	return d.AddDate(0, 0, (int(dia)-int(d.Weekday())+7)%7)
}

// fimDaSprint: o dia antes de completar as semanas; com dias não úteis, volta até o último útil, nunca antes do início.
func fimDaSprint(r RegraSprint, inicio time.Time) time.Time {
	semanas := min(max(r.DuracaoSemanas, 1), 4)
	fim := inicio.AddDate(0, 0, 7*semanas-1)
	for r.PularNaoUteis && fim.After(inicio) && (calendario.FimDeSemana(fim) || calendario.FeriadoNacional(fim)) {
		fim = fim.AddDate(0, 0, -1)
	}
	return fim
}
