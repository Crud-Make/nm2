package minutas

import "testing"

func TestBuscaDaInstrucao(t *testing.T) {
	got := buscaDaInstrucao("Contestação de dano moral, art. 186 do CC")
	if want := "Contestação or dano or moral"; got != want {
		t.Fatalf("busca = %q, quero %q", got, want)
	}
	if buscaDaInstrucao("a de um") != "" {
		t.Fatal("palavras curtas não entram")
	}
}
