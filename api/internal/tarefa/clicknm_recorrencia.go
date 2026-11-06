package tarefa

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// Regra é a recorrência da tarefa (spec 055-B, item 21), como o campo recorrencia do contrato.
type Regra struct {
	Tipo      string   `json:"tipo"`
	Intervalo int      `json:"intervalo"`
	Dias      []int    `json:"dias,omitempty"`
	Dia       int      `json:"dia,omitempty"`
	Acao      string   `json:"acao"`
	Copiar    []string `json:"copiar,omitempty"`
}

// regraDe lê a recorrência gravada; nil (sem recorrência) devolve false.
func regraDe(bruto []byte) (Regra, bool, error) {
	if len(bruto) == 0 || string(bruto) == "null" {
		return Regra{}, false, nil
	}
	var r Regra
	if err := json.Unmarshal(bruto, &r); err != nil {
		return Regra{}, false, fmt.Errorf("ler recorrência: %w", err)
	}
	if r.Intervalo < 1 {
		r.Intervalo = 1
	}
	return r, true, nil
}

func (r Regra) copia(campo string) bool { return slices.Contains(r.Copiar, campo) }

// proximo é o prazo do ciclo seguinte, contado do prazo da tarefa (ou da hora de fechar, no depois_de_fechar), no
// fuso de São Paulo; a hora do prazo se mantém.
func (r Regra) proximo(prazo, fechada time.Time) time.Time {
	base := prazo.In(FusoSP)
	switch r.Tipo {
	case "depois_de_fechar":
		return fechada.In(FusoSP).AddDate(0, 0, r.Intervalo)
	case "semanal":
		return r.proximaSemana(base)
	case "mensal":
		return noDia(base, base.Year(), base.Month()+time.Month(r.Intervalo), r.diaOu(base))
	case "anual":
		return noDia(base, base.Year()+r.Intervalo, base.Month(), r.diaOu(base))
	}
	return base.AddDate(0, 0, r.Intervalo)
}

// proximaSemana vai ao próximo dia marcado da mesma semana (domingo a sábado); sem nenhum, ao primeiro dia marcado
// da semana que vem depois do intervalo.
func (r Regra) proximaSemana(base time.Time) time.Time {
	if len(r.Dias) == 0 {
		return base.AddDate(0, 0, 7*r.Intervalo)
	}
	hoje := int(base.Weekday())
	for d := hoje + 1; d <= 6; d++ {
		if slices.Contains(r.Dias, d) {
			return base.AddDate(0, 0, d-hoje)
		}
	}
	return base.AddDate(0, 0, 7*r.Intervalo-hoje+slices.Min(r.Dias))
}

func (r Regra) diaOu(base time.Time) int {
	if r.Dia >= 1 && r.Dia <= 31 {
		return r.Dia
	}
	return base.Day()
}

// noDia monta a data no dia pedido, cortado no último dia do mês (31 em fevereiro vira 28 ou 29).
func noDia(base time.Time, ano int, mes time.Month, dia int) time.Time {
	primeiro := time.Date(ano, mes, 1, base.Hour(), base.Minute(), base.Second(), base.Nanosecond(), FusoSP)
	ultimo := primeiro.AddDate(0, 1, -1).Day()
	return primeiro.AddDate(0, 0, min(dia, ultimo)-1)
}

// motivo é o "Repete …" da tarefa nova.
func (r Regra) motivo() string {
	unidades := map[string][2]string{"diaria": {"todo dia", "dias"}, "semanal": {"toda semana", "semanas"},
		"mensal": {"todo mês", "meses"}, "anual": {"todo ano", "anos"}}
	if r.Tipo == "depois_de_fechar" {
		if r.Intervalo == 1 {
			return "Repete 1 dia depois de fechar"
		}
		return fmt.Sprintf("Repete %d dias depois de fechar", r.Intervalo)
	}
	u, ok := unidades[r.Tipo]
	if !ok {
		u = unidades["diaria"]
	}
	if r.Intervalo == 1 {
		return "Repete " + u[0]
	}
	return fmt.Sprintf("Repete a cada %d %s", r.Intervalo, u[1])
}
