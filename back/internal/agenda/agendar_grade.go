package agenda

import (
	"fmt"
	"slices"
	"time"
)

// HorarioLink é um bloco oferecido no link de agendamento.
type HorarioLink struct {
	Inicio, Fim time.Time
	Preferido   bool
}

// intervalo ocupado da agenda (atendimento, reunião, tarefa com prazo, audiência ou ocupado no Google).
type ocupado struct{ inicio, fim time.Time }

// grade lista os blocos livres do horizonte (regra 3 do NM ONE): dias e expediente da configuração, sem a pausa,
// a partir de agora + antecedência, e sem sobrepor nada ocupado (regra 4).
func grade(r regra, agora time.Time, fuso *time.Location, ocupados []ocupado) []HorarioLink {
	hoje := agora.In(fuso)
	minimo := agora.Add(time.Duration(r.antecedencia) * time.Minute)
	var itens []HorarioLink
	for dia := range r.horizonte {
		d := time.Date(hoje.Year(), hoje.Month(), hoje.Day()+dia, 0, 0, 0, 0, fuso)
		if !slices.ContainsFunc(r.dias, func(x int32) bool { return time.Weekday(x) == d.Weekday() }) {
			continue
		}
		for t := r.abre; t+r.duracao <= r.fecha; t += r.duracao {
			if r.temPausa && t < r.pausaFim && t+r.duracao > r.pausaIni {
				continue
			}
			ini := time.Date(d.Year(), d.Month(), d.Day(), t/60, t%60, 0, 0, fuso)
			h := HorarioLink{Inicio: ini, Fim: ini.Add(time.Duration(r.duracao) * time.Minute), Preferido: r.preferida(t)}
			if !h.Inicio.Before(minimo) && !colide(h, ocupados) {
				itens = append(itens, h)
			}
		}
	}
	return itens
}

func (r regra) preferida(t int) bool {
	return slices.ContainsFunc(r.preferido, func(f [2]int) bool { return t >= f[0] && t <= f[1] })
}

func colide(h HorarioLink, ocupados []ocupado) bool {
	return slices.ContainsFunc(ocupados, func(o ocupado) bool { return h.Inicio.Before(o.fim) && o.inicio.Before(h.Fim) })
}

var (
	diasExtenso = [...]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"}
	diasCurtos  = [...]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"}
)

// porExtenso escreve "quinta-feira, 25/09, às 14h" (ou "às 14h30") no fuso do escritório (regra 8).
func porExtenso(t time.Time, fuso *time.Location) string {
	t = t.In(fuso)
	hora := fmt.Sprintf("%dh", t.Hour())
	if t.Minute() != 0 {
		hora += fmt.Sprintf("%02d", t.Minute())
	}
	return fmt.Sprintf("%s, %02d/%02d, às %s", diasExtenso[t.Weekday()], t.Day(), t.Month(), hora)
}

// diaCurto é o agrupador da tela: "qui, 25/09".
func diaCurto(t time.Time, fuso *time.Location) string {
	t = t.In(fuso)
	return fmt.Sprintf("%s, %02d/%02d", diasCurtos[t.Weekday()], t.Day(), t.Month())
}
