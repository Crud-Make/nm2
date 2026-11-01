package financeiro

import "time"

// Periodos do painel (item 13): mês civil ou semana de segunda a domingo.
const (
	Mensal  = "mensal"
	Semanal = "semanal"
)

// periodosDaSerie é quantos períodos o gráfico mostra, terminando no pedido (item 16).
const periodosDaSerie = 6

// Intervalo é um período fechado de datas civis, em 00:00 UTC como as datas do banco.
type Intervalo struct{ Inicio, Fim time.Time }

// periodoDe devolve o período que contém a data (item 13).
func periodoDe(periodo string, data time.Time) Intervalo {
	if periodo == Semanal {
		volta := (int(data.Weekday()) + 6) % 7 // segunda = 0
		inicio := data.AddDate(0, 0, -volta)
		return Intervalo{inicio, inicio.AddDate(0, 0, 6)}
	}
	inicio := time.Date(data.Year(), data.Month(), 1, 0, 0, 0, 0, time.UTC)
	return Intervalo{inicio, inicio.AddDate(0, 1, -1)}
}

// anterior é o período imediatamente antes.
func (i Intervalo) anterior(periodo string) Intervalo {
	return periodoDe(periodo, i.Inicio.AddDate(0, 0, -1))
}

// pagoDe e pagoAte são os instantes de São Paulo que cercam o período: o pagamento conta pelo dia em SP (decisão 3).
func (i Intervalo) pagoDe() time.Time {
	return time.Date(i.Inicio.Year(), i.Inicio.Month(), i.Inicio.Day(), 0, 0, 0, 0, fusoSP)
}

func (i Intervalo) pagoAte() time.Time {
	return time.Date(i.Fim.Year(), i.Fim.Month(), i.Fim.Day()+1, 0, 0, 0, 0, fusoSP)
}

// serieAte devolve os n períodos que terminam no dado, do mais antigo ao dado.
func serieAte(periodo string, ultimo Intervalo, n int) []Intervalo {
	serie := make([]Intervalo, n)
	serie[n-1] = ultimo
	for i := n - 2; i >= 0; i-- {
		serie[i] = serie[i+1].anterior(periodo)
	}
	return serie
}

// variacaoPercentual é (atual − anterior) / anterior em %, inteiro mais próximo com o meio para longe do zero;
// anterior ≤ 0 não tem variação (item 12).
func variacaoPercentual(atual, anterior int64) *int64 {
	if anterior <= 0 {
		return nil
	}
	num := (atual - anterior) * 100
	q, r := num/anterior, num%anterior
	if r < 0 {
		r = -r
	}
	if 2*r >= anterior {
		if num < 0 {
			q--
		} else {
			q++
		}
	}
	return &q
}
