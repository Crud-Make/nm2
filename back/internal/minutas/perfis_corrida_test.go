package minutas

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// A peça apagada por outra transação enquanto o PUT grava as peças estoura a FK (23503): vira 422, não 500.
func TestPerfilPecaApagadaNoMeioDoPut422(t *testing.T) {
	e := novoAmbiente(t)
	peca := e.estiloDe(t, e.a, e.a.usuario, "pronto", "a")
	p := e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Corrida", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb180"), http.StatusCreated)
	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), "DELETE FROM arquivos_minuta WHERE id = $1", peca); err != nil {
		t.Fatal(err)
	}
	var id = e.uuid(t, "SELECT $1::uuid", p.ID)
	quem := Quem{TenantID: e.a.tenant, UsuarioID: e.a.usuario}
	entrada := EntradaPerfil{Nome: "Corrida", Campos: CamposPerfil{Tom: "a", Formalidade: "formal", Extensao: "media"}, PecaIDs: []pgtype.UUID{peca}}
	feito := make(chan error, 1)
	go func() {
		_, err := e.m.EditarPerfil(t.Context(), quem, id, entrada)
		feito <- err
	}()
	// O INSERT das peças vê a peça (o DELETE não commitou) e espera a trava da FK; o commit faz a FK falhar.
	for e.contar(t, "SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock' AND query LIKE '%perfis_escrita_pecas%'") == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	err = <-feito
	if peca, ok := errors.AsType[PecaInvalida](err); !ok || peca.ID.Valid {
		t.Errorf("erro = %v, quero PecaInvalida sem id", err)
	}
}
