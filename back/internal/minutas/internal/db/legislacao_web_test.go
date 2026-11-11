package db_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Spec 056-C3: artigos e pesquisa web no pedido; fontes e pesquisa indisponível na conclusão.

func paramsWeb(e escritorio, artigos string, pesquisaWeb bool) db.CriarMinutaParams {
	p := paramsAderencia(e, "rigoroso")
	if artigos != "" {
		p.Artigos = []byte(artigos)
	}
	p.PesquisaWeb = pesquisaWeb
	return p
}

func gravarWeb(t *testing.T, q *db.Queries, tenant, id pgtype.UUID, fontes string) int64 {
	t.Helper()
	n, err := q.GravarPesquisaWeb(t.Context(), db.GravarPesquisaWebParams{
		TenantID: tenant, ID: id, Fontes: []byte(fontes), PesquisaWebIndisponivel: true})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPedidoGuardaArtigosEPesquisaWeb(t *testing.T) {
	tx, a, _ := prepararTx(t)
	q := db.New(tx)
	m, err := q.CriarMinuta(t.Context(), paramsWeb(a, `[{"norma": "CPC", "numero": "300"}]`, true))
	if err != nil {
		t.Fatal(err)
	}
	if m.Artigos == nil || !m.PesquisaWeb || m.PesquisaWebIndisponivel || m.Fontes != nil {
		t.Errorf("pedido: artigos %s, web %v, indisponível %v, fontes %s", m.Artigos, m.PesquisaWeb,
			m.PesquisaWebIndisponivel, m.Fontes)
	}
	sem, err := q.CriarMinuta(t.Context(), paramsWeb(a, "", false))
	if err != nil {
		t.Fatal(err)
	}
	if sem.Artigos != nil || sem.PesquisaWeb {
		t.Errorf("sem legislação nem web: artigos %s, web %v", sem.Artigos, sem.PesquisaWeb)
	}
	for _, valor := range []string{`{"norma": "CPC"}`, `"300"`, `null`} {
		cod := violacao(t, tx, func(q *db.Queries) error {
			_, err := q.CriarMinuta(t.Context(), paramsWeb(a, valor, false))
			return err
		})
		if cod != "23514" {
			t.Errorf("artigos %s: CHECK barra (23514), veio %q", valor, cod)
		}
	}
}

func TestGravarPesquisaWeb(t *testing.T) {
	tx, a, _ := prepararTx(t)
	q := db.New(tx)
	m, err := q.CriarMinuta(t.Context(), paramsWeb(a, "", true))
	if err != nil {
		t.Fatal(err)
	}
	for _, valor := range []string{`{"url": "https://x"}`, `"x"`, `null`} {
		cod := violacao(t, tx, func(q *db.Queries) error {
			_, err := q.GravarPesquisaWeb(t.Context(), db.GravarPesquisaWebParams{
				TenantID: a.tenant, ID: m.ID, Fontes: []byte(valor)})
			return err
		})
		if cod != "23514" {
			t.Errorf("fontes %s: CHECK barra (23514), veio %q", valor, cod)
		}
	}
	if n := gravarWeb(t, q, a.tenant, m.ID, `[{"url": "https://x", "titulo": "X", "trecho": "y"}]`); n != 1 {
		t.Fatalf("gravar fontes na minuta gerando com pesquisa web: %d linhas", n)
	}
	got, err := q.AcharMinuta(t.Context(), db.AcharMinutaParams{TenantID: a.tenant, ID: m.ID})
	if err != nil || got.Fontes == nil || !got.PesquisaWebIndisponivel {
		t.Errorf("fontes não voltaram: %s %v %v", got.Fontes, got.PesquisaWebIndisponivel, err)
	}
	semWeb, err := q.CriarMinuta(t.Context(), paramsWeb(a, "", false))
	if err != nil {
		t.Fatal(err)
	}
	if n := gravarWeb(t, q, a.tenant, semWeb.ID, `[]`); n != 0 {
		t.Errorf("sem pesquisa web não grava fontes: %d linhas", n)
	}
}

func TestPesquisaWebIsolaTenant(t *testing.T) {
	tx, a, b := prepararTx(t)
	q := db.New(tx)
	m, err := q.CriarMinuta(t.Context(), paramsWeb(a, "", true))
	if err != nil {
		t.Fatal(err)
	}
	if n := gravarWeb(t, q, b.tenant, m.ID, `[]`); n != 0 {
		t.Errorf("tenant B gravou fontes na minuta de A: %d linhas", n)
	}
	got, err := q.AcharMinuta(t.Context(), db.AcharMinutaParams{TenantID: a.tenant, ID: m.ID})
	if err != nil || got.Fontes != nil || got.PesquisaWebIndisponivel {
		t.Errorf("minuta de A mudou: %s %v %v", got.Fontes, got.PesquisaWebIndisponivel, err)
	}
}
