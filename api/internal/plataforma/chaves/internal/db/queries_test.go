package db_test

import (
	"bytes"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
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
		{Provedor: "openai", Cifrada: []byte{1}, Final: "aaaa", TrocadaPor: "a@teste.local"},
		{Provedor: "openai", Cifrada: []byte{2}, Final: "bbbb", TrocadaPor: "b@teste.local"},
	} {
		if err := q.GravarChave(t.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
	chave, err := q.LerChave(t.Context(), "openai")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(chave.Cifrada, []byte{2}) || chave.Final != "bbbb" || chave.TrocadaPor != "b@teste.local" {
		t.Fatalf("última gravação não venceu: %+v", chave)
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
