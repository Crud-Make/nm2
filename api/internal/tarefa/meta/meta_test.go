package meta

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Spec 055-H: quem mexe na meta e a entrada do alvo por tipo.

func TestQuemMexeNaMeta(t *testing.T) {
	id := func(p sessao.Papel) sessao.Identidade { return sessao.Identidade{Papel: p} }
	if !mexeNaMeta(id(sessao.Atendente), true) || mexeNaMeta(id(sessao.Atendente), false) {
		t.Fatal("o atendente mexe só na meta de que é dono ou que criou")
	}
	if !mexeNaMeta(id(sessao.Gestor), false) || !mexeNaMeta(id(sessao.Admin), false) {
		t.Fatal("gestor e admin mexem em qualquer meta que veem")
	}
}

func campoDoErro(err error) string {
	if e, ok := errors.AsType[*tarefa.ErrRegraClickNM](err); ok {
		return e.Detalhe
	}
	return ""
}

func TestEntradaDoAlvoPorTipo(t *testing.T) {
	s := func(v string) *string { return &v }
	f := func(v float64) *float64 { return &v }
	lista := &pgtype.UUID{Valid: true}
	verdade := true
	casos := []struct {
		e     EntradaAlvoMeta
		campo string
	}{
		{EntradaAlvoMeta{Nome: s("Receita"), Tipo: s(tarefa.AlvoNumero)}, "alvo"},
		{EntradaAlvoMeta{Nome: s("Receita"), Tipo: s(tarefa.AlvoNumero), Alvo: f(10), Feito: &verdade}, "feito"},
		{EntradaAlvoMeta{Nome: s("Receita"), Tipo: s(tarefa.AlvoMoeda), Alvo: f(10), Unidade: s("real")}, "unidade"},
		{EntradaAlvoMeta{Nome: s("Contrato"), Tipo: s(tarefa.AlvoSimNao), Alvo: f(1)}, "alvo"},
		{EntradaAlvoMeta{Nome: s("Entregas"), Tipo: s(tarefa.AlvoTarefas)}, "listaId"},
		{EntradaAlvoMeta{Nome: s("Entregas"), Tipo: s(tarefa.AlvoTarefas), ListaID: lista, TarefaIDs: &[]pgtype.UUID{{Valid: true}}}, "tarefaIds"},
		{EntradaAlvoMeta{Nome: s("Entregas"), Tipo: s(tarefa.AlvoTarefas), TarefaIDs: &[]pgtype.UUID{}}, "tarefaIds"},
		{EntradaAlvoMeta{Nome: s(" "), Tipo: s(tarefa.AlvoSimNao)}, "nome"},
		{EntradaAlvoMeta{Nome: s("X"), Tipo: s("outro")}, "tipo"},
	}
	for i, c := range casos {
		if got := campoDoErro(c.e.conferir()); got != c.campo {
			t.Errorf("caso %d: campo %q, quer %q", i, got, c.campo)
		}
	}
	m := EntradaAlvoMeta{Nome: s("Receita"), Tipo: s(tarefa.AlvoMoeda), Inicio: f(3), Alvo: f(10)}
	if err := m.conferir(); err != nil || *m.Atual != 3 || *m.Unidade != moedaPadraoMeta {
		t.Fatalf("padrões da moeda: %+v, %v", m, err)
	}
}

func TestAtualizacaoDoAlvoPorTipo(t *testing.T) {
	f := 3.0
	feito := true
	if campoDoErro((&AtualizacaoAlvoMeta{Atual: &f}).conferir(tarefa.AlvoTarefas)) != "tipo" {
		t.Fatal("alvo Tarefas não se atualiza na mão")
	}
	if campoDoErro((&AtualizacaoAlvoMeta{Feito: &feito}).conferir(tarefa.AlvoNumero)) != "feito" {
		t.Fatal("número não leva feito")
	}
	if campoDoErro((&AtualizacaoAlvoMeta{Atual: &f}).conferir(tarefa.AlvoSimNao)) != "atual" {
		t.Fatal("sim/não não leva atual")
	}
	if err := (&AtualizacaoAlvoMeta{Feito: &feito}).conferir(tarefa.AlvoSimNao); err != nil {
		t.Fatal(err)
	}
}
