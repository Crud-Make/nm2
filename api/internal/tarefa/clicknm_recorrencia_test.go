package tarefa

import (
	"testing"
	"time"
)

// Spec 055-B, item 21: o próximo prazo de cada tipo de recorrência e o motivo da tarefa nova.

func TestProximoPrazoDaRecorrencia(t *testing.T) {
	// quarta, 15/01/2025 às 10h em São Paulo
	prazo := time.Date(2025, 1, 15, 10, 0, 0, 0, FusoSP)
	fechada := time.Date(2025, 1, 20, 18, 30, 0, 0, FusoSP)
	casos := []struct {
		nome  string
		regra Regra
		quer  time.Time
	}{
		{"diária de 2", Regra{Tipo: "diaria", Intervalo: 2}, time.Date(2025, 1, 17, 10, 0, 0, 0, FusoSP)},
		{"semanal sem dias", Regra{Tipo: "semanal", Intervalo: 1}, time.Date(2025, 1, 22, 10, 0, 0, 0, FusoSP)},
		{"semanal, sexta na mesma semana", Regra{Tipo: "semanal", Intervalo: 1, Dias: []int{1, 5}}, time.Date(2025, 1, 17, 10, 0, 0, 0, FusoSP)},
		{"semanal de 2, segunda", Regra{Tipo: "semanal", Intervalo: 2, Dias: []int{1}}, time.Date(2025, 1, 27, 10, 0, 0, 0, FusoSP)},
		{"mensal no dia 31 corta em fevereiro", Regra{Tipo: "mensal", Intervalo: 1, Dia: 31}, time.Date(2025, 2, 28, 10, 0, 0, 0, FusoSP)},
		{"mensal sem dia", Regra{Tipo: "mensal", Intervalo: 3}, time.Date(2025, 4, 15, 10, 0, 0, 0, FusoSP)},
		{"anual", Regra{Tipo: "anual", Intervalo: 1}, time.Date(2026, 1, 15, 10, 0, 0, 0, FusoSP)},
		{"depois de fechar", Regra{Tipo: "depois_de_fechar", Intervalo: 3}, time.Date(2025, 1, 23, 18, 30, 0, 0, FusoSP)},
	}
	for _, c := range casos {
		if got := c.regra.proximo(prazo, fechada); !got.Equal(c.quer) {
			t.Errorf("%s: %v, quer %v", c.nome, got, c.quer)
		}
	}
}

func TestMotivoDaRecorrencia(t *testing.T) {
	casos := map[string]Regra{
		"Repete todo dia":                {Tipo: "diaria", Intervalo: 1},
		"Repete a cada 2 semanas":        {Tipo: "semanal", Intervalo: 2},
		"Repete todo mês":                {Tipo: "mensal", Intervalo: 1},
		"Repete 5 dias depois de fechar": {Tipo: "depois_de_fechar", Intervalo: 5},
	}
	for quer, r := range casos {
		if got := r.motivo(); got != quer {
			t.Errorf("%+v: %q, quer %q", r, got, quer)
		}
	}
}
