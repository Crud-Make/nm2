package conhecimento

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// bateriaDaMascara são textos inventados no jeito em que o escritório anota: os que têm senha e os que só parecem ter.
type bateriaDaMascara struct {
	ComSenha []struct {
		Texto      string
		Some, Fica []string
	}
	SemSenha []string
}

func lerBateria(t *testing.T) bateriaDaMascara {
	t.Helper()
	bruto, err := os.ReadFile("testdata/mascara.json")
	if err != nil {
		t.Fatal(err)
	}
	var b bateriaDaMascara
	if err := json.Unmarshal(bruto, &b); err != nil {
		t.Fatal(err)
	}
	return b
}

// Spec 115, item 18: a senha some em qualquer jeito de anotar, e o resto do texto fica.
func TestMascaraBateria_ComSenha(t *testing.T) {
	for _, c := range lerBateria(t).ComSenha {
		got := MascararCredenciais(c.Texto)
		for _, v := range c.Some {
			if strings.Contains(got, v) {
				t.Errorf("sobrou %q em %q", v, got)
			}
		}
		for _, v := range c.Fica {
			if !strings.Contains(got, v) {
				t.Errorf("sumiu %q: %q virou %q", v, c.Texto, got)
			}
		}
		if MascararCredenciais(got) != got || TemCredencial(got) {
			t.Errorf("máscara não idempotente em %q: %q", got, MascararCredenciais(got))
		}
	}
}

// Spec 115, item 18: texto sem senha não perde uma letra, mesmo falando de senha ou com palavra parecida.
func TestMascaraBateria_SemSenha(t *testing.T) {
	for _, texto := range lerBateria(t).SemSenha {
		if got := MascararCredenciais(texto); got != texto {
			t.Errorf("mudou %q para %q", texto, got)
		}
	}
}
