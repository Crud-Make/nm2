package orquestrador

import (
	"strings"
	"testing"
)

func TestLerResumoDeLigacao(t *testing.T) {
	r, err := lerResumoDeLigacao(`ok {"resumo":" **Assuntos**\n- prazo ","pendencias":["Ana protocola até sexta"," ","` +
		strings.Repeat("a", textoMaxMemoria+1) + `","2","3","4","5"]}`)
	if err != nil || r.Resumo != "**Assuntos**\n- prazo" {
		t.Fatalf("resumo = %q, %v", r.Resumo, err)
	}
	if len(r.Pendencias) != memoriasPorTroca || r.Pendencias[0] != "Ana protocola até sexta" {
		t.Fatalf("pendencias = %v", r.Pendencias)
	}
	if _, err := lerResumoDeLigacao(`{"resumo":"","pendencias":[]}`); err == nil {
		t.Fatal("resumo vazio passou")
	}
}
