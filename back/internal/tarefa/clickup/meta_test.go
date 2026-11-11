package clickup_test

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup/clickupteste"
)

// Formato das respostas pela página oficial: developer.clickup.com/reference/getgoals (goals e folders com os goals
// dentro), developer.clickup.com/reference/getgoal (o goal com owners e key_results) e
// developer.clickup.com/reference/createkeyresult e editkeyresult (o key result: type, unit, steps_*, task_ids,
// subcategory_ids, completed e last_action).

func TestMetasSoltasEPastas(t *testing.T) {
	c := clickupteste.Novo(t).Cliente(clickupteste.Token)
	soltas, pastas := deveDois(c.Metas(t.Context(), clickupteste.WorkspaceID))(t)
	igual(t, "metas soltas", len(soltas), 1)
	igual(t, "pastas", len(pastas), 1)
	igual(t, "meta da pasta", string(pastas[0].Metas[0].ID), "g2")
	igual(t, "pasta da meta", string(pastas[0].Metas[0].PastaID), "gf1")
	igual(t, "prazo", int64(*soltas[0].Prazo), 1798718400000)
	if pastas[0].Metas[0].Prazo != nil {
		t.Error("due_date nulo virou prazo")
	}
}

func TestMetaComAlvos(t *testing.T) {
	c := clickupteste.Novo(t).Cliente(clickupteste.Token)
	m := deve(c.Meta(t.Context(), "g1"))(t)
	igual(t, "donos", len(m.Donos), 2)
	igual(t, "e-mail do dono", m.Donos[0].Email, "ana@escritorio.test")
	igual(t, "alvos", len(m.Alvos), 5)
	kr1, kr2, kr3, kr4, kr5 := m.Alvos[0], m.Alvos[1], m.Alvos[2], m.Alvos[3], m.Alvos[4]
	igual(t, "kr1 atual", kr1.ValorAtual(), 40)
	igual(t, "kr1 fim", float64(kr1.Fim), 100)
	igual(t, "kr2 atual pelo last_action", kr2.ValorAtual(), 10000)
	igual(t, "kr2 fim em texto", float64(kr2.Fim), 50000)
	igual(t, "kr3 concluído", kr3.Concluido, true)
	igual(t, "kr4 tarefas", len(kr4.Tarefas), 3)
	igual(t, "kr5 lista", kr5.ListasLigadas()[0], "9101")
	if _, err := c.Meta(t.Context(), "nao-existe"); err == nil {
		t.Error("goal inexistente sem erro")
	}
}

func deveDois[A, B any](a A, b B, err error) func(t *testing.T) (A, B) {
	return func(t *testing.T) (A, B) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return a, b
	}
}
