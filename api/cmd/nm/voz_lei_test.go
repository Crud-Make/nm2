package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	mcpleis "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
)

type leisFalsas struct {
	txt   string
	err   error
	pediu *string
}

func (l leisFalsas) Chamar(_ context.Context, f string, _ map[string]any) (string, error) {
	*l.pediu = f
	return l.txt, l.err
}

func TestTextoDaLei(t *testing.T) {
	ctx, pediu := t.Context(), ""
	got, _ := textoDaLei(ctx, leisFalsas{txt: "CLT art. 477 ... https://normas.leg.br/x", pediu: &pediu}, "multa", "CLT", "477")
	if pediu != "ler_artigo" || !strings.Contains(got, "normas.leg.br") {
		t.Errorf("artigo: %s %q", pediu, got)
	}
	if textoDaLei(ctx, leisFalsas{txt: "x", pediu: &pediu}, "aviso prévio", "", ""); pediu != "buscar_texto" {
		t.Errorf("pergunta foi para %s", pediu)
	}
	if got, _ = textoDaLei(ctx, leisFalsas{err: mcpleis.ErrFerramenta, pediu: &pediu}, "x", "", ""); got != leiNaoAchada {
		t.Errorf("não achou = %q", got)
	}
	if got, _ = textoDaLei(ctx, leisFalsas{err: errors.New("timeout"), pediu: &pediu}, "x", "", ""); !strings.Contains(got, "não respondeu") {
		t.Errorf("fora do ar = %q", got)
	}
}
