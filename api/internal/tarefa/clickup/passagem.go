package clickup

import (
	"context"
	"net/url"
	"slices"
	"strings"
	"time"
)

// maxTarefasPorLote é quantos task_ids cabem num pedido (developer.clickup.com/reference/getbulktaskstimeinstatus).
const maxTarefasPorLote = 100

// Passagem é a última entrada da tarefa num status: o ClickUp guarda uma por status e não diz quem mudou nem o id do
// status, só o nome.
type Passagem struct {
	Status string
	Desde  time.Time
}

// entradaEmStatus é o current_status e cada item do status_history.
type entradaEmStatus struct {
	Status string `json:"status"`
	Tempo  struct {
		Desde Numero `json:"since"`
	} `json:"total_time"`
}

// tempoEmStatus é a resposta de uma tarefa, igual nas duas rotas.
type tempoEmStatus struct {
	Atual     entradaEmStatus   `json:"current_status"`
	Historico []entradaEmStatus `json:"status_history"`
}

// passagens põe em ordem de data as entradas com nome e data. O status atual só entra se faltar no histórico: no exemplo
// da documentação os dois trazem a mesma entrada, com 1 a 2 ms de diferença.
func (t tempoEmStatus) passagens() []Passagem {
	entradas := t.Historico
	if !slices.ContainsFunc(entradas, func(e entradaEmStatus) bool { return e.Status == t.Atual.Status }) {
		entradas = append(entradas, t.Atual)
	}
	var ps []Passagem
	for _, e := range entradas {
		if nome := strings.TrimSpace(e.Status); nome != "" && e.Tempo.Desde > 0 {
			ps = append(ps, Passagem{Status: nome, Desde: e.Tempo.Desde.Hora()})
		}
	}
	slices.SortStableFunc(ps, func(a, b Passagem) int { return a.Desde.Compare(b.Desde) })
	return ps
}

// Passagens lê por quais status cada tarefa passou, da entrada mais antiga à mais nova; a que veio sem nenhuma fica fora do
// mapa. Vão até 100 tarefas por pedido, e a rota do lote é para duas ou mais: uma só vai pela rota dela
// (developer.clickup.com/reference/gettaskstimeinstatus). Precisa do ClickApp "Total time in Status" ligado, e a
// documentação não diz o que o ClickUp responde sem ele.
func (c *Cliente) Passagens(ctx context.Context, ids []string) (map[string][]Passagem, error) {
	ps := make(map[string][]Passagem, len(ids))
	for lote := range slices.Chunk(ids, maxTarefasPorLote) {
		lidas, err := lerTempoEmStatus(ctx, c, lote)
		if err != nil {
			return nil, err
		}
		for id, t := range lidas {
			if p := t.passagens(); len(p) > 0 {
				ps[id] = p
			}
		}
	}
	return ps, nil
}

func lerTempoEmStatus(ctx context.Context, c *Cliente, ids []string) (map[string]tempoEmStatus, error) {
	if len(ids) == 1 {
		var t tempoEmStatus
		err := c.obter(ctx, "/task/"+url.PathEscape(ids[0])+"/time_in_status", nil, &t)
		return map[string]tempoEmStatus{ids[0]: t}, err
	}
	var ts map[string]tempoEmStatus
	err := c.obter(ctx, "/task/bulk_time_in_status/task_ids", url.Values{"task_ids": ids}, &ts)
	return ts, err
}
