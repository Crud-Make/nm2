package tarefa

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 055-H: progresso de cada tipo (inclusive a meta de reduzir) e quem vê as privadas.

func TestProgressoDeCadaTipo(t *testing.T) {
	casos := []struct {
		nome string
		got  float64
		quer float64
	}{
		{"número no meio", progressoValor(0, 10, 5), 0.5},
		{"número passou do alvo", progressoValor(0, 10, 15), 1},
		{"número abaixo do início", progressoValor(10, 20, 5), 0},
		{"meta de reduzir no meio", progressoValor(100, 60, 80), 0.5},
		{"meta de reduzir passou", progressoValor(100, 60, 50), 1},
		{"meta de reduzir subiu", progressoValor(100, 60, 120), 0},
		{"alvo igual ao início, atingido", progressoValor(5, 5, 5), 1},
		{"alvo igual ao início, longe", progressoValor(5, 5, 7), 0},
		{"sim", progressoFeito(true), 1},
		{"não", progressoFeito(false), 0},
		{"tarefas 1 de 4", progressoTarefas(1, 4), 0.25},
		{"sem tarefa visível", progressoTarefas(0, 0), 0},
		{"meta sem alvo", progressoMeta(nil), 0},
		{"meta média", progressoMeta([]AlvoMeta{{Progresso: 1}, {Progresso: 0.5}, {Progresso: 0}}), 0.5},
	}
	for _, c := range casos {
		if c.got != c.quer {
			t.Errorf("%s = %v, quer %v", c.nome, c.got, c.quer)
		}
	}
}

func TestVeMetasPrivadas(t *testing.T) {
	if VeMetasPrivadas(sessao.Identidade{Papel: sessao.Gestor}) || !VeMetasPrivadas(sessao.Identidade{Papel: sessao.Admin}) {
		t.Fatal("só o admin vê todas as privadas")
	}
}
