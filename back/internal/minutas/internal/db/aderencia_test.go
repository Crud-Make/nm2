package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

func paramsAderencia(e escritorio, aderencia string) db.CriarMinutaParams {
	return db.CriarMinutaParams{
		Esforco: "equilibrado", Tamanho: "longo", Planejamento: "instantanea", Modo: "minuta", Aderencia: aderencia,
		TenantID: e.tenant, ContatoID: e.contato, Titulo: "Molde", DocumentoIds: []pgtype.UUID{},
		ChaveIdempotencia: novaChave(), CriadaPor: e.usuario,
	}
}

func minutaAderencia(t *testing.T, q *db.Queries, e escritorio, aderencia string) db.CriarMinutaRow {
	t.Helper()
	m, err := q.CriarMinuta(t.Context(), paramsAderencia(e, aderencia))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func gravarAlteracoes(t *testing.T, q *db.Queries, tenant, id pgtype.UUID, lista string) int64 {
	t.Helper()
	n, err := q.GravarAlteracoesMolde(t.Context(), db.GravarAlteracoesMoldeParams{
		TenantID: tenant, ID: id, MoldeAlteracoes: []byte(lista)})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAderenciaForaDaListaBarra(t *testing.T) {
	tx, a, _ := prepararTx(t)
	for _, valor := range []string{"", "livre", "Molde"} {
		cod := violacao(t, tx, func(q *db.Queries) error {
			_, err := q.CriarMinuta(t.Context(), paramsAderencia(a, valor))
			return err
		})
		if cod != "23514" {
			t.Errorf("aderência %q: CHECK barra (23514), veio %q", valor, cod)
		}
	}
	if m := minutaAderencia(t, db.New(tx), a, "molde"); m.Aderencia != "molde" || m.MoldeAlteracoes != nil {
		t.Errorf("molde nasce sem alterações: %q %s", m.Aderencia, m.MoldeAlteracoes)
	}
}

func TestMoldeAlteracoesSoLista(t *testing.T) {
	tx, a, _ := prepararTx(t)
	q := db.New(tx)
	m := minutaAderencia(t, q, a, "molde")
	for _, valor := range []string{`{"paragrafo": 1}`, `"troca"`, `null`} {
		cod := violacao(t, tx, func(q *db.Queries) error {
			_, err := q.GravarAlteracoesMolde(t.Context(), db.GravarAlteracoesMoldeParams{
				TenantID: a.tenant, ID: m.ID, MoldeAlteracoes: []byte(valor)})
			return err
		})
		if cod != "23514" {
			t.Errorf("molde_alteracoes %s: CHECK barra (23514), veio %q", valor, cod)
		}
	}
	lista := `[{"paragrafo": 3, "trecho": "Fulano", "novo": "Beltrano", "conferir": false}]`
	if n := gravarAlteracoes(t, q, a.tenant, m.ID, lista); n != 1 {
		t.Fatalf("gravar a lista no molde gerando: %d linhas", n)
	}
	got, err := q.AcharMinuta(t.Context(), db.AcharMinutaParams{TenantID: a.tenant, ID: m.ID})
	if err != nil || got.MoldeAlteracoes == nil {
		t.Errorf("lista não voltou: %s %v", got.MoldeAlteracoes, err)
	}
	if n := gravarAlteracoes(t, q, a.tenant, minutaAderencia(t, q, a, "rigoroso").ID, `[]`); n != 0 {
		t.Errorf("rigoroso não grava alterações do molde: %d linhas", n)
	}
}

func TestAlteracoesMoldeIsolaTenant(t *testing.T) {
	tx, a, b := prepararTx(t)
	q := db.New(tx)
	m := minutaAderencia(t, q, a, "molde")
	if n := gravarAlteracoes(t, q, b.tenant, m.ID, `[]`); n != 0 {
		t.Errorf("tenant B gravou alterações na minuta de A: %d linhas", n)
	}
	got, err := q.AcharMinuta(t.Context(), db.AcharMinutaParams{TenantID: a.tenant, ID: m.ID})
	if err != nil || got.MoldeAlteracoes != nil {
		t.Errorf("minuta de A mudou: %s %v", got.MoldeAlteracoes, err)
	}
	if _, err := q.AcharMinuta(t.Context(), db.AcharMinutaParams{TenantID: b.tenant, ID: m.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou minuta de A: %v", err)
	}
}
