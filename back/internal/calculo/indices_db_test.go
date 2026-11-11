package calculo

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/calculo/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Cenários da spec 035, "Dados": o job roda duas vezes sem duplicar, a revisão sobrescreve e os meses faltantes
// saem do intervalo. Os meses de 1901 não colidem com dado real; cada teste apaga os seus no fim.

func mes(m time.Month) pgtype.Date {
	return pgtype.Date{Time: time.Date(1901, m, 1, 0, 0, 0, 0, time.UTC), Valid: true}
}

func poolDeIndices(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := testebanco.Pool(t)
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM indices_economicos WHERE mes < '1902-01-01'`); err != nil {
			t.Error(err)
		}
	})
	return pool
}

// salvarInpc grava os valores a partir de janeiro de 1901 e devolve quantas linhas mudaram.
func salvarInpc(t *testing.T, q *db.Queries, valores ...string) int64 {
	t.Helper()
	p := db.SalvarIndicesParams{Indice: "inpc", Fonte: "188"}
	for i, v := range valores {
		var n pgtype.Numeric
		if err := n.Scan(v); err != nil {
			t.Fatal(err)
		}
		p.Meses = append(p.Meses, mes(time.Month(i+1)))
		p.Valores = append(p.Valores, n)
	}
	n, err := q.SalvarIndices(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSalvarIndicesIdempotente(t *testing.T) {
	q := db.New(poolDeIndices(t))
	if n := salvarInpc(t, q, "0.5", "0.25"); n != 2 {
		t.Fatalf("primeira importação gravou %d, quer 2", n)
	}
	if n := salvarInpc(t, q, "0.5", "0.25"); n != 0 {
		t.Fatalf("repetir a importação gravou %d, quer 0", n)
	}
	if n := salvarInpc(t, q, "0.5", "0.3"); n != 1 {
		t.Fatalf("revisão do Bacen gravou %d, quer 1", n)
	}
	serie, err := q.ListarIndices(t.Context(), db.ListarIndicesParams{Indice: "inpc", De: mes(1), Ate: mes(3)})
	if err != nil {
		t.Fatal(err)
	}
	if len(serie) != 2 || serie[0].Mes != mes(1) || serie[1].Mes != mes(2) {
		t.Fatalf("série = %+v", serie)
	}
	if f, _ := serie[1].Valor.Float64Value(); f.Float64 != 0.3 {
		t.Fatalf("valor revisado = %v, quer 0.3", f.Float64)
	}
}

func TestListarMesesFaltantes(t *testing.T) {
	q := db.New(poolDeIndices(t))
	salvarInpc(t, q, "0.5", "0.25")
	faltantes, err := q.ListarMesesFaltantes(t.Context(), db.ListarMesesFaltantesParams{Indice: "inpc", De: mes(1), Ate: mes(4)})
	if err != nil {
		t.Fatal(err)
	}
	if len(faltantes) != 2 || faltantes[0] != mes(3) || faltantes[1] != mes(4) {
		t.Fatalf("faltantes = %+v, quer março e abril", faltantes)
	}
	outro, err := q.ListarMesesFaltantes(t.Context(), db.ListarMesesFaltantesParams{Indice: "selic", De: mes(1), Ate: mes(1)})
	if err != nil {
		t.Fatal(err)
	}
	if len(outro) != 1 {
		t.Fatalf("selic sem dado deveria faltar janeiro, veio %+v", outro)
	}
}

func TestListarUltimosMeses(t *testing.T) {
	q := db.New(poolDeIndices(t))
	salvarInpc(t, q, "0.5")
	ultimos, err := q.ListarUltimosMeses(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range ultimos {
		if u.Indice == "inpc" && u.UltimoMes.Valid {
			return
		}
	}
	t.Fatalf("últimos meses sem inpc: %+v", ultimos)
}

func TestRecusaMesForaDoDiaPrimeiro(t *testing.T) {
	pool := poolDeIndices(t)
	_, err := pool.Exec(t.Context(), `INSERT INTO indices_economicos (indice, mes, valor, fonte) VALUES ('inpc', '1901-05-15', 1, '188')`)
	if err == nil {
		t.Fatal("mês fora do dia 1 deveria ser recusado")
	}
}
