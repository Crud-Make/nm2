package contato

import (
	"os"
	"strings"
	"testing"
)

func frases(t *testing.T, arquivo string) []string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + arquivo) //nolint:gosec // nome fixo do próprio teste
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

// O corpus vem do nm-connect (tests/unit/opt-out-deteccao.test.ts): todo pedido bloqueia, nenhuma outra frase.
func TestDetectarCorpusPedidos(t *testing.T) {
	for _, f := range frases(t, "optout_pedem.txt") {
		if Detectar(f) != Inequivoco {
			t.Errorf("deveria bloquear: %q", f)
		}
	}
}

func TestDetectarCorpusSemFalsoPositivo(t *testing.T) {
	for _, f := range frases(t, "optout_nao_pedem.txt") {
		if n := Detectar(f); n != NaoPede {
			t.Errorf("não deveria bloquear nem escalar (nível %d): %q", n, f)
		}
	}
	for _, f := range []string{"", "   ", "chega amanhã?", "quando chega o pedido"} {
		if Detectar(f) != NaoPede {
			t.Errorf("vazio não pede nada: %q", f)
		}
	}
}

func TestDetectarProvavelNaoBloqueia(t *testing.T) {
	for _, f := range []string{"me deixa em paz", "já disse que não quero", "para com isso", "chega", "Chega!", "déjame en paz", "basta ya"} {
		if Detectar(f) != Provavel {
			t.Errorf("deveria ser provável: %q", f)
		}
	}
}
