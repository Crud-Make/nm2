package campo

import (
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// QA da 055-C contra o Postgres: opção removida durante a gravação do valor.

func TestOpcaoRemovidaAoMesmoTempoNaoEntraNoValor(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefaID := tarefaNaEntrada(t, pool, c, tarefa.Nova{})
	sai, fica := "a0000000-0000-4000-8000-0000000000a1", "a0000000-0000-4000-8000-0000000000a2"
	fase := campoDoEspaco(t, pool, c, "Fase", tarefa.TipoCampoListaSuspensa, `{"opcoes":[{"id":"`+sai+`","nome":"Inicial","cor":"#112233"},
		{"id":"`+fica+`","nome":"Recurso","cor":"#112233"}]}`, false)
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	so := tarefa.ConfigCampo{Opcoes: []tarefa.OpcaoCampo{{ID: fica, Nome: "Recurso", Cor: "#112233"}}}
	if _, err := gravarEdicaoCampo(t.Context(), tx, c.quem(), fase, corpoEditarCampo{Config: &so}); err != nil {
		t.Fatal(err)
	}
	feito := make(chan error, 1)
	go func() {
		_, err := tarefa.PreencherCampo(t.Context(), pool, d, c.quem(), tarefaID, fase, []byte(`"`+sai+`"`))
		feito <- err
	}()
	select {
	case err := <-feito:
		t.Fatalf("o valor foi conferido sem esperar a edição do campo: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	regraComCampo(t, <-feito, fase)
	if g := valorDe(t, pool, c.escritorio, tarefaID, fase); g != "" {
		t.Fatalf("a opção removida foi gravada: %s", g)
	}
}
