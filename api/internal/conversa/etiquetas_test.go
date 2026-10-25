package conversa

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Critério 9 da spec 012: 1 a 40 caracteres, sem espaço nas pontas, até 20, repetida entra uma vez com a primeira grafia.
func TestNormalizarEtiquetas(t *testing.T) {
	quarenta := strings.Repeat("ç", 40)
	vinte := make([]string, 20)
	for i := range vinte {
		vinte[i] = fmt.Sprint("e", i)
	}
	boas := []struct {
		brutas []string
		quero  string
	}{
		{[]string{}, "[]"},
		{[]string{"  Urgente\t"}, "[Urgente]"},
		{[]string{"Urgente", "URGENTE", "urgente "}, "[Urgente]"},
		{[]string{"Cível", "CÍVEL", "Trabalhista"}, "[Cível Trabalhista]"},
		{[]string{" " + quarenta + " "}, "[" + quarenta + "]"},
		{vinte, fmt.Sprint(vinte)},
	}
	for _, c := range boas {
		got, err := normalizarEtiquetas(c.brutas)
		if err != nil || fmt.Sprint(got) != c.quero {
			t.Errorf("normalizar %q = %v %v, quero %s", c.brutas, got, err, c.quero)
		}
	}
	ruins := [][]string{{""}, {"   "}, {quarenta + "a"}, append(vinte, "mais uma")}
	for _, brutas := range ruins {
		if _, err := normalizarEtiquetas(brutas); !errors.Is(err, ErrEtiquetasInvalidas) {
			t.Errorf("normalizar %q = %v, quero ErrEtiquetasInvalidas", brutas, err)
		}
	}
}
