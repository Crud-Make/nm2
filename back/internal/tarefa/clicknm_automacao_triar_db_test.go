package tarefa

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Teste que prova (spec 055-L1): a média mandada de propósito na criação fica; só a média padrão (ninguém escolheu)
// recebe a prioridade da triagem.
func TestTriarMantemMediaEscolhida(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	quem := sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Admin}
	criar := func(prioridade *string) pgtype.UUID {
		t.Helper()
		n, _, titulo := corpoCriar{Descricao: "Ligar", Prioridade: prioridade}.nova()
		if titulo != "" {
			t.Fatal(titulo)
		}
		tf, err := Criar(t.Context(), pool, Donos{}, quem, n)
		if err != nil {
			t.Fatal(err)
		}
		var id pgtype.UUID
		if err := id.Scan(tf.ID); err != nil {
			t.Fatal(err)
		}
		return id
	}
	tr := Triagem{Candidatos: []pgtype.UUID{e.usuario}, Criterio: CriterioMenosCarga, Prioridade: "alta", Hoje: time.Now()}
	for _, c := range []struct {
		prioridade *string
		quer       string
	}{{ptr("media"), "media"}, {nil, "alta"}} {
		id := criar(c.prioridade)
		if _, err := TriarPelaAutomacao(eventos.PorRegra(t.Context()), pool, e.tenant, id, tr); err != nil {
			t.Fatal(err)
		}
		var prio string
		if err := pool.QueryRow(t.Context(), `SELECT prioridade FROM tarefas WHERE id = $1`, id).Scan(&prio); err != nil {
			t.Fatal(err)
		}
		if prio != c.quer {
			t.Fatalf("prioridade mandada %v: ficou %s, quero %s", c.prioridade, prio, c.quer)
		}
	}
}
