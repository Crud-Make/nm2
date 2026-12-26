package jornada

import (
	"math/big"
	"time"
)

// janelaNoturna são os trechos noturnos, em minutos desde a meia-noite do dia da entrada.
func (r regraNoturna) janelas() [][2]int {
	return [][2]int{{r.ini - 1440, r.fim - 1440}, {r.ini, r.fim}, {r.ini + 1440, r.fim + 1440}}
}

// sobreposicao são os minutos de [a, b) dentro das janelas.
func sobreposicao(a, b int, js [][2]int) int {
	t := 0
	for _, j := range js {
		de, ate := max(a, j[0]), min(b, j[1])
		if ate > de {
			t += ate - de
		}
	}
	return t
}

func lerHora(s string) (int, bool) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, false
	}
	return t.Hour()*60 + t.Minute(), true
}

// diaTipo são os minutos de um dia da jornada-tipo, multiplicados por n (dias por semana) para ficar inteiro.
type diaTipo struct{ he, heNot, not, n int }

func (p *pedido) lerJornadaTipo() (diaTipo, error) {
	j := p.e.JornadaTipo
	ent, ok := lerHora(j.Entrada)
	if !ok {
		return diaTipo{}, campo("jornadaTipo.entrada", "use hh:mm")
	}
	sai, ok := lerHora(j.Saida)
	if !ok {
		return diaTipo{}, campo("jornadaTipo.saida", "use hh:mm")
	}
	if j.DiasPorSemana < 1 || j.DiasPorSemana > 6 {
		return diaTipo{}, campo("jornadaTipo.diasPorSemana", "entre 1 e 6")
	}
	dur := sai - ent
	if dur <= 0 {
		dur += 1440
	}
	if j.IntervaloMinutos < 0 || j.IntervaloMinutos >= dur {
		return diaTipo{}, campo("jornadaTipo.intervaloMinutos", "entre 0 e a duração da jornada")
	}
	return p.minutosDoDia(ent, dur, j.IntervaloMinutos, j.DiasPorSemana), nil
}

// minutosDoDia separa a hora extra (os últimos minutos do dia) e o trecho noturno; o intervalo fica fora do noturno.
func (p *pedido) minutosDoDia(ent, dur, intervalo, n int) diaTipo {
	limD := 480
	if p.c.JornadaSemanal <= 36 || p.c.Categoria == "bancario_6h" {
		limD = 360
	}
	trab := dur - intervalo
	he := max(0, (trab-limD)*n, trab*n-p.c.JornadaSemanal*60) // escala n: excesso diário ou semanal, o maior
	js := p.noturno.janelas()
	if sobreposicao(ent, ent+1, js) == 1 { // jornada iniciada no noturno e prorrogada: Súm. 60 II
		for i := range js {
			if js[i][0] <= ent && ent < js[i][1] {
				js[i][1] = max(js[i][1], ent+dur)
			}
		}
	}
	a, b := ent*n, (ent+dur)*n
	for i := range js {
		js[i] = [2]int{js[i][0] * n, js[i][1] * n}
	}
	corte := b - he
	not := min(sobreposicao(a, corte, js), corte-a-intervalo*n) // o noturno não passa das horas trabalhadas
	return diaTipo{he: he, heNot: sobreposicao(corte, b, js), not: not, n: n}
}

// intervaloNoturno: o intervalo é tido como fora do horário noturno (registrado no critério).
func intervaloNoturno() int { return 0 }

func (p *pedido) apurarJornada() error {
	d, err := p.lerJornadaTipo()
	if err != nil {
		return err
	}
	for i := range p.meses {
		ma := &p.meses[i]
		dias := int64(p.cal.trabalhados(ma.de, ma.ate, d.n))
		ma.diasTrab = int(dias)
		horasDia := func(min int) *big.Rat { return fracao(int64(min)*dias, int64(60*d.n)) }
		ma.q50, ma.qHENot, ma.qNot = horasDia(d.he-d.heNot), horasDia(d.heNot), horasDia(d.not)
	}
	p.criterio("jornada.apuracao", "Apuração pela jornada-tipo",
		"excesso diário ou semanal (o maior); HE nos últimos minutos do dia; intervalo fora do horário noturno; feriados não trabalhados",
		"CF art. 7º XIII; CLT 58 e 59", true)
	return nil
}
