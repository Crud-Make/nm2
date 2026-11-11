package tarefa

import (
	"slices"
	"testing"
)

func TestValidarConjunto_PedeNaoIniciadoEFechadoENomeUnico(t *testing.T) {
	ok := []EntradaStatus{{Nome: "A fazer", Cor: "#6b7280", Grupo: GrupoNaoIniciado}, {Nome: "Feito", Cor: "#16a34a", Grupo: GrupoFechado}}
	if titulo := validarConjunto(ok); titulo != "" {
		t.Fatalf("conjunto válido recusado: %s", titulo)
	}
	casos := map[string][]EntradaStatus{
		"sem fechado":    ok[:1],
		"nome repetido":  append(slices.Clone(ok), EntradaStatus{Nome: "a FAZER", Cor: "#6b7280", Grupo: GrupoAtivo}),
		"grupo inválido": append(slices.Clone(ok), EntradaStatus{Nome: "X", Cor: "#6b7280", Grupo: "outro"}),
		"cor inválida":   append(slices.Clone(ok), EntradaStatus{Nome: "Y", Cor: "azul", Grupo: GrupoAtivo}),
	}
	for nome, itens := range casos {
		if validarConjunto(itens) == "" {
			t.Errorf("%s: deveria dar 422", nome)
		}
	}
}

// Dado um status que sai com tarefa e sem destino, quando grava, então o 422 lista só ele.
func TestFaltamNoMapa_SoOsQueTemTarefaESemDestino(t *testing.T) {
	faltam := faltamNoMapa([]string{"a", "b", "c"}, map[string]bool{"a": true, "b": true}, map[string]string{"b": "x"})
	if !slices.Equal(faltam, []string{"a"}) {
		t.Fatalf("faltam = %v", faltam)
	}
}

func TestGrupoEStatusDa045SaoInversos(t *testing.T) {
	for grupo, status := range statusDoGrupo {
		if grupoDoStatus[status] != grupo {
			t.Fatalf("%s ↔ %s não volta", grupo, status)
		}
	}
}
