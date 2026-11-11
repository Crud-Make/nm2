package db_test

import (
	"bytes"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/chaves/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Tudo numa transação desfeita no fim: a tabela é global e o teste não deixa rastro.
func TestGravarChaveUltimaVence(t *testing.T) {
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	q := db.New(tx)

	for _, p := range []db.GravarChaveParams{
		{Provedor: "openai", Cifrada: []byte{1}, TrocadaPor: "a@teste.local"},
		{Provedor: "openai", Cifrada: []byte{2}, TrocadaPor: "b@teste.local"},
	} {
		if err := q.GravarChave(t.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
	gravadas, err := q.ListarChaves(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var achou bool
	for _, c := range gravadas {
		if c.Provedor == "openai" {
			achou = true
			if !bytes.Equal(c.Cifrada, []byte{2}) || c.TrocadaPor != "b@teste.local" {
				t.Fatalf("última gravação não venceu: %+v", c)
			}
		}
	}
	if !achou {
		t.Fatal("chave gravada não está na lista")
	}
	n, err := q.RemoverChave(t.Context(), "openai")
	if err != nil || n != 1 {
		t.Fatalf("remover: n=%d err=%v", n, err)
	}
	lista, err := q.ListarChaves(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range lista {
		if c.Provedor == "openai" {
			t.Fatal("chave removida continua na lista")
		}
	}
}
