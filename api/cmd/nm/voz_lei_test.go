package main

import (
	"context"
	"errors"
	"fmt"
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

// recusaAPrimeira é o leis-mcp que não entende a primeira norma e responde comprido à segunda.
type recusaAPrimeira struct{ normas []any }

func (r *recusaAPrimeira) Chamar(_ context.Context, _ string, args map[string]any) (string, error) {
	if r.normas = append(r.normas, args["norma"]); len(r.normas) == 1 {
		return "", fmt.Errorf("%w: Não entendi a referência", mcpleis.ErrFerramenta)
	}
	return strings.Repeat("a", 1600), nil
}

// Como no chat, a norma que o servidor não entendeu vai mais uma vez; o texto cortado diz que há mais.
func TestTextoDaLei_NormaRecusadaECorte(t *testing.T) {
	l := &recusaAPrimeira{}
	got, err := textoDaLei(t.Context(), l, "prazo", "CPC (Lei nº 13.105/2015)", "1015")
	if err != nil || len(l.normas) != 2 || l.normas[1] != "Lei nº 13.105/2015" {
		t.Fatalf("normas pedidas = %q, %v", l.normas, err)
	}
	if texto, aviso, _ := strings.Cut(got, "…"); texto != strings.Repeat("a", 1500) || !strings.Contains(aviso, "cortado") || !strings.Contains(aviso, "Cite a norma") {
		t.Errorf("corte sem aviso: %d letras e %q", len(texto), aviso)
	}
}
