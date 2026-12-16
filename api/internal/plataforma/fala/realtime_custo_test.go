package fala

import (
	"math"
	"strings"
	"testing"
)

func TestCentavosAoVivo(t *testing.T) {
	// 150 caracteres = 10 s: pessoa 100 tokens a US$ 32/M; Caco 200 tokens a US$ 64/M mais os 100 de antes em cache.
	texto := strings.Repeat("a", 150)
	got := CentavosAoVivo([]FalaDaSessao{{Texto: texto}, {DoModelo: true, Texto: texto}})
	want := 100*32.0/1e4 + 200*64.0/1e4 + 100*0.40/1e4
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("centavos = %v, queria %v", got, want)
	}
}
