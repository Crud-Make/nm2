package main

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

var eventoDoXAgente = regexp.MustCompile(`(?m)^\s*x-agente:.*\bevento:\s*([a-z0-9_.]+)`)

// Spec 043, cenários 7 e 8: todo evento do x-agente é publicado e todo assinante aponta para evento declarado.
func TestEventosDoContratoSaoPublicados(t *testing.T) {
	yaml, err := os.ReadFile("../../../contrato/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	declarados := eventos.Declarados()
	vistos := map[eventos.Nome]bool{}
	for _, m := range eventoDoXAgente.FindAllStringSubmatch(string(yaml), -1) {
		n := eventos.Nome(m[1])
		if n == "nenhum" || vistos[n] {
			continue
		}
		vistos[n] = true
		if !slices.Contains(declarados, n) {
			t.Errorf("%s está no contrato e ninguém publica com eventos.Publicar", n)
		}
	}
	for _, n := range eventos.Assinados() {
		if !slices.Contains(declarados, n) {
			t.Errorf("assinante de %s, que ninguém declara", n)
		}
	}
}
