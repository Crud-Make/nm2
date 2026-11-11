package db_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// Spec 023: o gasto soma sem ler antes, o aviso sai uma vez por mês e o tenant A nunca lê nem mexe no do B.

func mes(ano int, m time.Month) pgtype.Date {
	return pgtype.Date{Time: time.Date(ano, m, 1, 0, 0, 0, 0, time.UTC), Valid: true}
}

func somar(t *testing.T, q *db.Queries, tenant pgtype.UUID, m pgtype.Date, centavos float64) float64 {
	t.Helper()
	total, err := q.SomarConsumo(t.Context(), db.SomarConsumoParams{TenantID: tenant, Mes: m, Centavos: centavos})
	if err != nil {
		t.Fatal(err)
	}
	return total
}

func uso(t *testing.T, q *db.Queries, tenant pgtype.UUID, m pgtype.Date) (float64, pgtype.Float8) {
	t.Helper()
	u, err := q.LerUsoDoMes(t.Context(), db.LerUsoDoMesParams{TenantID: tenant, Mes: m})
	if err != nil {
		t.Fatal(err)
	}
	teto, err := u.TetoCentavos.Float64Value()
	if err != nil {
		t.Fatal(err)
	}
	return u.Centavos, teto
}

func TestSomarConsumoAcumulaPorMes(t *testing.T) {
	_, q, a, _ := preparar(t)
	out, nov := mes(2026, time.October), mes(2026, time.November)
	if total := somar(t, q, a, out, 12.5); total != 12.5 {
		t.Fatalf("primeira soma cria a linha: %v", total)
	}
	if total := somar(t, q, a, out, 7.25); total != 19.75 {
		t.Fatalf("segunda soma acumula: %v", total)
	}
	if total := somar(t, q, a, nov, 3); total != 3 {
		t.Fatalf("o mês novo começa do zero: %v", total)
	}
	if centavos, _ := uso(t, q, a, out); centavos != 19.75 {
		t.Fatalf("uso do mês: %v", centavos)
	}
}

func TestAvisoUmaVezPorMes(t *testing.T) {
	_, q, a, _ := preparar(t)
	m := mes(2026, time.October)
	somar(t, q, a, m, 1)
	for _, marcar := range []func() (int64, error){
		func() (int64, error) {
			return q.MarcarAviso80(t.Context(), db.MarcarAviso80Params{TenantID: a, Mes: m})
		},
		func() (int64, error) {
			return q.MarcarAvisoTeto(t.Context(), db.MarcarAvisoTetoParams{TenantID: a, Mes: m})
		},
	} {
		for i, quer := range []int64{1, 0} {
			if n, err := marcar(); err != nil || n != quer {
				t.Fatalf("marcação %d: %d linhas, quer %d (%v)", i+1, n, quer, err)
			}
		}
	}
}

func TestTetoProprioEPadrao(t *testing.T) {
	_, q, a, _ := preparar(t)
	m := mes(2026, time.October)
	if centavos, teto := uso(t, q, a, m); centavos != 0 || teto.Valid {
		t.Fatalf("sem gasto e sem teto próprio: %v %+v", centavos, teto)
	}
	for _, valor := range []float64{10000, 2500} {
		if err := q.DefinirTeto(t.Context(), db.DefinirTetoParams{TenantID: a, TetoCentavos: valor}); err != nil {
			t.Fatal(err)
		}
		if _, teto := uso(t, q, a, m); !teto.Valid || teto.Float64 != valor {
			t.Fatalf("teto próprio %v: %+v", valor, teto)
		}
	}
	if n, err := q.ApagarTeto(t.Context(), a); err != nil || n != 1 {
		t.Fatalf("volta ao padrão: %d %v", n, err)
	}
	if _, teto := uso(t, q, a, m); teto.Valid {
		t.Fatalf("sem teto próprio depois de apagar: %+v", teto)
	}
}

func TestConsumoIsolamentoDeTenant(t *testing.T) {
	_, q, a, b := preparar(t)
	m := mes(2026, time.October)
	somar(t, q, a, m, 40)
	if err := q.DefinirTeto(t.Context(), db.DefinirTetoParams{TenantID: a, TetoCentavos: 100}); err != nil {
		t.Fatal(err)
	}

	if centavos, teto := uso(t, q, b, m); centavos != 0 || teto.Valid {
		t.Fatalf("tenant B não lê o gasto nem o teto do A: %v %+v", centavos, teto)
	}
	if n, err := q.MarcarAviso80(t.Context(), db.MarcarAviso80Params{TenantID: b, Mes: m}); err != nil || n != 0 {
		t.Fatalf("tenant B não marca o aviso do A: %d %v", n, err)
	}
	if n, err := q.ApagarTeto(t.Context(), b); err != nil || n != 0 {
		t.Fatalf("tenant B não apaga o teto do A: %d %v", n, err)
	}
	if total := somar(t, q, b, m, 5); total != 5 {
		t.Fatalf("a soma do B não entra no gasto do A: %v", total)
	}
	if centavos, teto := uso(t, q, a, m); centavos != 40 || !teto.Valid || teto.Float64 != 100 {
		t.Fatalf("o do A ficou como estava: %v %+v", centavos, teto)
	}
}
