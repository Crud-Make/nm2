package tarefa

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-A1, corridas: com a árvore travada por outra transação (um ajuste de status ou a primeira execução no
// meio), o lugar, o concluir da 045, a troca de pasta e a tarefa nova esperam o commit dela.

func TestEscritasDoClickNMEsperamAArvoreTravada(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	st := statusPorNome(t, pool, c, noEspaco, c.espaco)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	outra := naEntrada(t, pool, c, db.CriarTarefaParams{})
	casos := map[string]func() error{
		"lugar": func() error {
			_, err := MudarLugar(t.Context(), pool, c.quem(), tarefa, uuidDe(t, st["Em andamento"]), pgtype.UUID{})
			return err
		},
		"045": func() error { _, err := MudarStatus(t.Context(), pool, c.quem(), outra, "concluida"); return err },
		"lista": func() error {
			_, err := EditarLista(t.Context(), pool, c.quem(), c.lista, corpoLista{Nome: ptr("Entrada 2")})
			return err
		},
		"criar": func() error {
			_, err := Criar(t.Context(), pool, Donos{}, c.quem(), Nova{Descricao: "Ligar", Prioridade: "media"})
			return err
		},
	}
	for nome, escrever := range casos {
		tx, err := pool.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := db.New(tx).TravarArvore(t.Context(), c.tenant); err != nil {
			t.Fatal(err)
		}
		feito := make(chan error, 1)
		go func() { feito <- escrever() }()
		select {
		case err := <-feito:
			t.Fatalf("%s não esperou a árvore travada: %v", nome, err)
		case <-time.After(300 * time.Millisecond):
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err := <-feito; err != nil {
			t.Fatalf("%s depois do commit: %v", nome, err)
		}
	}
}
