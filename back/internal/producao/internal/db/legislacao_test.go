package db_test

import (
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// Spec 056-C3: os textos dos artigos escolhidos, na ordem do pedido. Acervo da plataforma, sem tenant (0113).
func TestArtigosEscolhidos(t *testing.T) {
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	_, err = tx.Exec(t.Context(), `INSERT INTO artigos_legislacao (norma_id, numero, ordem, texto)
		SELECT n.id, a.numero, a.ordem, a.texto FROM normas_legislacao n,
			(VALUES ('CPC', 't1', 900001, 'cpc t1'), ('CLT', 't2', 900002, 'clt t2 a'),
				('CLT', 't2', 900003, 'clt t2 b')) AS a (norma, numero, ordem, texto)
		WHERE n.apelido = a.norma`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := db.New(tx).ArtigosEscolhidos(t.Context(), db.ArtigosEscolhidosParams{
		Normas:  []string{"CLT", "CPC", "CPC", "Inexistente"},
		Numeros: []string{"t2", "t1", "t2", "t1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []db.ArtigosEscolhidosRow{
		{Norma: "CLT", Numero: "t2", Texto: "clt t2 a"},
		{Norma: "CLT", Numero: "t2", Texto: "clt t2 b"},
		{Norma: "CPC", Numero: "t1", Texto: "cpc t1"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("artigos escolhidos:\n got %v\nwant %v", got, want)
	}
}
