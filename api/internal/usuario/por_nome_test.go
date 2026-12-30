package usuario

import (
	"slices"
	"testing"
)

func TestPorNome(t *testing.T) {
	equipe := []Pessoa{{Nome: "Lia Torres"}, {Nome: "Otávio Mangaba"}, {Nome: "Rui Campos"}, {Nome: "Rui Campos Filho"}, {Nome: "Lídia Tôrres"}}
	for dito, quer := range map[string][]string{"otavio": {"Otávio Mangaba"}, "MANGABA": {"Otávio Mangaba"}, "torres lia": {"Lia Torres"},
		"Rui Campos": {"Rui Campos"}, "rui": {"Rui Campos", "Rui Campos Filho"}, "torres": {"Lia Torres", "Lídia Tôrres"}, "Lidia Mangaba": nil, "": nil, "li": nil} {
		var got []string
		for _, p := range PorNome(equipe, dito) {
			got = append(got, p.Nome)
		}
		if !slices.Equal(got, quer) {
			t.Errorf("%q = %q, quer %q", dito, got, quer)
		}
	}
}
