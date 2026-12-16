package conhecimento

import "testing"

func TestHibrido(t *testing.T) {
	sentido := []Trecho{{Conteudo: "a", Nota: 0.8}, {Conteudo: "b", Nota: 0.5}, {Conteudo: "baixo", Nota: 0.1}}
	palavra := []Trecho{{Conteudo: "nome", Nota: 0.2}, {Conteudo: "b", Nota: 0.5}}
	r := hibrido(sentido, palavra, 3)
	var got []string
	for _, i := range r.Itens {
		got = append(got, i.Conteudo)
	}
	// b nas duas listas soma e sobe; o achado por palavra entra mesmo abaixo do limiar; "baixo" só por sentido fica fora
	want := []string{"b", "a", "nome"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("itens = %v, quer %v", got, want)
	}
	if r.MelhorNota == nil || *r.MelhorNota != 0.8 {
		t.Fatalf("melhor nota = %v, quer 0.8", r.MelhorNota)
	}
}
