package drive

import (
	"context"
	"errors"
	"testing"
)

func TestDentroDasPermitidasSobePelasPastasMae(t *testing.T) {
	maes := map[string][]string{"neta": {"filha"}, "filha": {"clickup"}, "clickup": {"raiz"}, "outra": {"raiz"}, "raiz": nil}
	pai := func(_ context.Context, id string) (string, []string, error) {
		ps, ok := maes[id]
		if !ok {
			return "", nil, errors.New("sem acesso")
		}
		return id, ps, nil
	}
	permitidas := []PastaPermitida{{ID: "clickup", Nome: "ClickUp"}}
	casos := []struct {
		pasta string
		quer  error
	}{
		{"clickup", nil},
		{"neta", nil},
		{"outra", ErrForaDasPermitidas},
		{"raiz", ErrForaDasPermitidas},
	}
	for _, c := range casos {
		if err := dentroDasPermitidas(context.Background(), permitidas, pai, c.pasta); !errors.Is(err, c.quer) {
			t.Errorf("%s: erro = %v, quer %v", c.pasta, err, c.quer)
		}
	}
	if err := dentroDasPermitidas(context.Background(), nil, pai, "outra"); err != nil {
		t.Errorf("sem permitidas, qualquer pasta: %v", err)
	}
	if err := dentroDasPermitidas(context.Background(), permitidas, pai, "sumida"); err == nil || errors.Is(err, ErrForaDasPermitidas) {
		t.Errorf("falha do Drive deve vir como erro, veio %v", err)
	}
}
