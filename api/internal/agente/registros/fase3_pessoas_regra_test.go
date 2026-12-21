package registros

import (
	"slices"
	"testing"
)

// TestFase3Pessoas: nome simples e menção do mesmo id viram uma pessoa; o mesmo nome com dois ids não une e
// desempata pelo sufixo; a tarefa conta uma vez por pessoa.
func TestFase3Pessoas(t *testing.T) {
	regs := []f3Linha{
		{id: "a", responsaveis: []string{"Ana Souza", "[@Ana Souza](#10)"}},
		{id: "b", responsaveis: []string{"[@ana  souza ](#10)"}},
		{id: "c", responsaveis: []string{"João", "[@João](#2)"}},
		{id: "d", responsaveis: []string{"[@João](#30)", "Bruno", "[@](#5)"}},
	}
	f3IdentificarPessoas(regs)
	esperado := [][]string{{"Ana Souza"}, {"Ana Souza"}, {"João", "João (1)"}, {"João (2)", "Bruno", "[@](#5)"}}
	for i, r := range regs {
		if !slices.Equal(r.responsaveis, esperado[i]) {
			t.Errorf("registro %s: %q, esperado %q", r.id, r.responsaveis, esperado[i])
		}
	}
	if got := f3Agrupar(regs, "responsavel")["Ana Souza"]; got != 2 {
		t.Errorf("Ana Souza = %d tarefas, esperado 2", got)
	}
}
