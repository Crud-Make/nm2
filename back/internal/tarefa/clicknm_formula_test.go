package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestFormulaCalcula(t *testing.T) {
	a := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	b := pgtype.UUID{Bytes: [16]byte{2}, Valid: true}
	dez, dois, zero := 10.0, 2.0, 0.0
	casos := []struct {
		expr    string
		valores map[pgtype.UUID]*float64
		quer    *float64
	}{
		{"1 + 2 * 3", nil, ptr(7.0)},
		{"(1 + 2) * 3", nil, ptr(9.0)},
		{"-{" + a.String() + "} / 4", map[pgtype.UUID]*float64{a: &dez}, ptr(-2.5)},
		{"{" + a.String() + "} - {" + b.String() + "} * 2.5", map[pgtype.UUID]*float64{a: &dez, b: &dois}, ptr(5.0)},
		{"{" + a.String() + "} + 1", map[pgtype.UUID]*float64{}, nil},
		{"{" + a.String() + "} / {" + b.String() + "}", map[pgtype.UUID]*float64{a: &dez, b: &zero}, nil},
		{"10 - 4 - 3", nil, ptr(3.0)},
		{"8 / 4 / 2", nil, ptr(1.0)},
	}
	for _, c := range casos {
		f, err := analisarFormula(c.expr)
		if err != nil {
			t.Fatalf("%q: %v", c.expr, err)
		}
		got := f.calcular(c.valores)
		if (got == nil) != (c.quer == nil) || (got != nil && *got != *c.quer) {
			t.Errorf("%q = %v, quer %v", c.expr, val(got), val(c.quer))
		}
	}
}

func TestFormulaRecusa(t *testing.T) {
	for _, expr := range []string{"", "1 +", "(1 + 2", "1 2", "{abc}", "{" + "00000000-0000-0000-0000-000000000001", "1 % 2", "2 ** 3", "1..2", "()"} {
		_, err := analisarFormula(expr)
		if e, ok := errors.AsType[*ErrRegraClickNM](err); !ok || e.Status != 422 {
			t.Errorf("%q: quer 422, veio %v", expr, err)
		}
	}
}

func TestFormulaCitadosSemRepetir(t *testing.T) {
	a := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	f, err := analisarFormula("{" + a.String() + "} * {" + a.String() + "}")
	if err != nil {
		t.Fatal(err)
	}
	if ids := f.citados(); len(ids) != 1 || ids[0] != a {
		t.Fatalf("citados = %v", ids)
	}
}

func val(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}
