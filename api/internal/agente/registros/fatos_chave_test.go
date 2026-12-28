package registros

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestFatosLigado_PelaChave(t *testing.T) {
	var a, b pgtype.UUID
	if a.Scan("0190a3c2-0000-7000-8000-000000000001") != nil || b.Scan("0190a3c2-0000-7000-8000-000000000002") != nil {
		t.Fatal("uuid de teste")
	}
	casos := []struct {
		valor string
		quer  bool
	}{
		{"", false}, {"desligado", false}, {"todos", true}, {" todos ", true},
		{"tenants:" + a.String(), true}, {"tenants:" + b.String(), false}, {"tenants:" + b.String() + ", " + a.String(), true},
		{"tenants:" + a.String() + ",xyz", false}, {"tenants:", false}, {"ligado", false}, {"TODOS", false},
	}
	for _, c := range casos {
		t.Setenv(chaveFatos, c.valor)
		if got := fatosLigado(a); got != c.quer {
			t.Errorf("%q: ligado = %v, quer %v", c.valor, got, c.quer)
		}
	}
	t.Setenv(chaveFatos, "todos")
	if fatosLigado(pgtype.UUID{}) {
		t.Error("todos ligou o tenant sem id: tenant inválido sempre desliga")
	}
	t.Setenv(chaveFatos, "tenants:"+a.String())
	if fatosLigado(pgtype.UUID{}) {
		t.Error("tenant sem id nunca casa com a lista")
	}
}
