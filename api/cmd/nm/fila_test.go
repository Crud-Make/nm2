package main

import (
	"testing"

	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
)

// A indexação tem vagas próprias, e a fila dela é trabalhada: job em fila que ninguém trabalha some.
func TestIndexacaoNaoTomaAsVagasDoAtendimento(t *testing.T) {
	fila := conhecimento.IndexarArgs{}.InsertOpts().Queue
	if fila == "" || fila == river.QueueDefault {
		t.Fatalf("a indexação entra na fila do atendimento (%q)", fila)
	}
	if filas[fila].MaxWorkers == 0 {
		t.Errorf("ninguém trabalha a fila %q", fila)
	}
}
