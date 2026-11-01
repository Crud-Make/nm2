package chat

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func uuidDe(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		t.Fatal(err)
	}
	return id
}

// Item 11: a menção é conferida contra os participantes; @nome de quem não está fica só como texto.
func TestMencionados(t *testing.T) {
	ana := uuidDe(t, "0193a5c0-0000-7000-8000-00000000000a")
	joao := uuidDe(t, "0193a5c0-0000-7000-8000-00000000000b")
	participantes := map[pgtype.UUID]string{ana: "Ana Paula Souza", joao: "João Lima"}
	casos := []struct {
		texto string
		quero []pgtype.UUID
	}{
		{"oi @ana, tudo bem?", []pgtype.UUID{ana}},
		{"@JOÃO e @Ana", []pgtype.UUID{ana, joao}},
		{"@anabela não é a Ana", nil},
		{"fala com @carlos", nil},
		{"@todos reunião", []pgtype.UUID{ana, joao}},
		{"sem menção", nil},
	}
	for _, c := range casos {
		got := mencionados(c.texto, participantes)
		if got == nil || len(got) != len(c.quero) {
			t.Errorf("%q = %v, quero %v", c.texto, got, c.quero)
			continue
		}
		for _, id := range c.quero {
			if !slices.Contains(got, id) {
				t.Errorf("%q não marcou %v", c.texto, id)
			}
		}
	}
}

// Item 2: nome exibido da lista.
func TestNomeExibido(t *testing.T) {
	casos := [][4]string{
		{"direta", "", "Bia", "Bia"}, {"direta", "", "", "Colaborador"},
		{"grupo", "Prazos", "", "Prazos"}, {"grupo", "", "", "Grupo"}, {"canal", "", "", "Canal"},
	}
	for _, c := range casos {
		if got := nomeExibido(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("nomeExibido(%q, %q, %q) = %q, quero %q", c[0], c[1], c[2], got, c[3])
		}
	}
}
