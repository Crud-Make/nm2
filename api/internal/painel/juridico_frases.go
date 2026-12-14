package painel

import (
	"fmt"
	"time"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
)

// frasesJuridico são as frases da saudação do Jurídico, só com dado real (spec 072, cenário 1; NM ONE
// PainelJuridico.tsx:127-152): audiências de hoje e a hora da próxima, prazos fatais, tarefas pendentes ou "Tudo em dia".
func frasesJuridico(agora time.Time, doDia []audiencia.DoPainel, c Contadores) []string {
	out := []string{}
	if n := len(doDia); n > 0 {
		quantas := fmt.Sprintf("%d %s hoje", n, plural(int64(n), "audiência", "audiências"))
		if prox := proximaDoDia(agora, doDia); prox != nil {
			out = append(out, fmt.Sprintf("%s — a próxima às %s", quantas, prox.In(fusoSP).Format("15:04")))
		} else {
			out = append(out, quantas+" — todas já passaram")
		}
	}
	if c.PrazoFatal == 1 {
		out = append(out, "1 prazo fatal pede atenção")
	} else if c.PrazoFatal > 1 {
		out = append(out, fmt.Sprintf("%d prazos fatais pedem atenção", c.PrazoFatal))
	}
	if c.Pendentes == 1 {
		out = append(out, "1 tarefa pendente na sua lista")
	} else if c.Pendentes > 1 {
		out = append(out, fmt.Sprintf("%d tarefas pendentes na sua lista", c.Pendentes))
	}
	if len(out) == 0 {
		out = append(out, "Tudo em dia — nenhuma pendência por aqui")
	}
	return out
}

// proximaDoDia é o início da primeira audiência de hoje que ainda não começou; nil se todas já passaram.
func proximaDoDia(agora time.Time, doDia []audiencia.DoPainel) *time.Time {
	var prox *time.Time
	for _, a := range doDia {
		if !a.Inicio.Before(agora) && (prox == nil || a.Inicio.Before(*prox)) {
			inicio := a.Inicio
			prox = &inicio
		}
	}
	return prox
}

func plural(n int64, um, varios string) string {
	if n == 1 {
		return um
	}
	return varios
}
