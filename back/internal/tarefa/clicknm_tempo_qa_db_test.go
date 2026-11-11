package tarefa

import (
	"net/http"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Achados do QA da 055-G: a faixa não mostra o nome da tarefa que a pessoa não vê mais, e a Idempotency-Key de outra
// pessoa na mesma tarefa não devolve o lançamento dela.

func TestCronometroDeTarefaSemAcessoMascaraONome(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	sigilo := naEntrada(t, pool, c, db.CriarTarefaParams{Descricao: "Fusão secreta"})
	bia := atendenteNovo(t, pool, c.escritorio)
	if _, err := IniciarCronometro(ctx, pool, d, bia, sigilo); err != nil {
		t.Fatal(err)
	}
	_, lista, st := privado(t, pool, c)
	paraLista(t, pool, c, sigilo, lista, uuidDe(t, st["A fazer"]))
	v, err := VerCronometro(ctx, pool, bia)
	if err != nil || v.LancamentoID == "" || v.Tarefa.Descricao != descricaoSemAcesso || v.Tarefa.ListaID != "" {
		t.Fatalf("cronômetro sem acesso = %+v, %v", v, err)
	}
	if g, err := VerCronometro(ctx, pool, c.quem()); err == nil {
		t.Fatalf("o gestor não tem cronômetro: %+v", g)
	}
	if p, err := PararCronometro(ctx, pool, d, bia); err != nil || p.Fim == nil {
		t.Fatalf("parar sem acesso = %+v, %v", p, err)
	}
}

func TestIdempotencyKeyDeOutraPessoaNaoDevolveOLancamento(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	bia, caio := atendenteNovo(t, pool, c.escritorio), atendenteNovo(t, pool, c.escritorio)
	n := NovoTempo{Inicio: time.Now().Add(-time.Hour), Fim: time.Now(), DuracaoSeg: 3600,
		Chave: uuidDe(t, "0199a000-0000-7000-8000-0000000000aa")}
	l, err := LancarTempo(ctx, pool, d, bia, tarefa, n)
	if err != nil {
		t.Fatal(err)
	}
	if de, err := LancarTempo(ctx, pool, d, caio, tarefa, n); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("chave de Bia usada por Caio = %+v, %v; quer 422", de, err)
	}
	if de, err := LancarTempo(ctx, pool, d, bia, tarefa, n); err != nil || de.ID != l.ID {
		t.Fatalf("a mesma pessoa repete a chave = %+v, %v", de, err)
	}
}
