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

func TestCentavosDoUso(t *testing.T) {
	got, ok := CentavosDoUso(UsoAoVivo{EntradaTexto: 1000, CacheTexto: 400, EntradaAudio: 500, CacheAudio: 100, SaidaTexto: 50, SaidaAudio: 300})
	want := 600*4.0/1e4 + 400*32.0/1e4 + 500*0.40/1e4 + 50*24.0/1e4 + 300*64.0/1e4
	if !ok || math.Abs(got-want) > 1e-9 {
		t.Fatalf("centavos = %v %v, queria %v", got, ok, want)
	}
	if _, ok := CentavosDoUso(UsoAoVivo{EntradaTexto: 1, CacheTexto: 2}); ok {
		t.Fatal("cache maior que a entrada passou")
	}
}
