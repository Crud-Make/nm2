package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Spec 055-H: progresso de cada tipo (inclusive a meta de reduzir), quem vê e quem mexe, e a entrada do alvo por tipo.

func TestProgressoDeCadaTipo(t *testing.T) {
	casos := []struct {
		nome string
		got  float64
		quer float64
	}{
		{"número no meio", progressoValor(0, 10, 5), 0.5},
		{"número passou do alvo", progressoValor(0, 10, 15), 1},
		{"número abaixo do início", progressoValor(10, 20, 5), 0},
		{"meta de reduzir no meio", progressoValor(100, 60, 80), 0.5},
		{"meta de reduzir passou", progressoValor(100, 60, 50), 1},
		{"meta de reduzir subiu", progressoValor(100, 60, 120), 0},
		{"alvo igual ao início, atingido", progressoValor(5, 5, 5), 1},
		{"alvo igual ao início, longe", progressoValor(5, 5, 7), 0},
		{"sim", progressoFeito(true), 1},
		{"não", progressoFeito(false), 0},
		{"tarefas 1 de 4", progressoTarefas(1, 4), 0.25},
		{"sem tarefa visível", progressoTarefas(0, 0), 0},
		{"meta sem alvo", progressoMeta(nil), 0},
		{"meta média", progressoMeta([]AlvoMeta{{Progresso: 1}, {Progresso: 0.5}, {Progresso: 0}}), 0.5},
	}
	for _, c := range casos {
		if c.got != c.quer {
			t.Errorf("%s = %v, quer %v", c.nome, c.got, c.quer)
		}
	}
}

func TestQuemMexeNaMeta(t *testing.T) {
	id := func(p sessao.Papel) sessao.Identidade { return sessao.Identidade{Papel: p} }
	if !mexeNaMeta(id(sessao.Atendente), true) || mexeNaMeta(id(sessao.Atendente), false) {
		t.Fatal("o atendente mexe só na meta de que é dono ou que criou")
	}
	if !mexeNaMeta(id(sessao.Gestor), false) || !mexeNaMeta(id(sessao.Admin), false) {
		t.Fatal("gestor e admin mexem em qualquer meta que veem")
	}
	if veMetasPrivadas(id(sessao.Gestor)) || !veMetasPrivadas(id(sessao.Admin)) {
		t.Fatal("só o admin vê todas as privadas")
	}
}

func campoDoErro(err error) string {
	if e, ok := errors.AsType[*ErrRegraClickNM](err); ok {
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
		{EntradaAlvoMeta{Nome: s("Receita"), Tipo: s(alvoNumero)}, "alvo"},
		{EntradaAlvoMeta{Nome: s("Receita"), Tipo: s(alvoNumero), Alvo: f(10), Feito: &verdade}, "feito"},
		{EntradaAlvoMeta{Nome: s("Receita"), Tipo: s(alvoMoeda), Alvo: f(10), Unidade: s("real")}, "unidade"},
		{EntradaAlvoMeta{Nome: s("Contrato"), Tipo: s(alvoSimNao), Alvo: f(1)}, "alvo"},
		{EntradaAlvoMeta{Nome: s("Entregas"), Tipo: s(alvoTarefas)}, "listaId"},
		{EntradaAlvoMeta{Nome: s("Entregas"), Tipo: s(alvoTarefas), ListaID: lista, TarefaIDs: &[]pgtype.UUID{{Valid: true}}}, "tarefaIds"},
		{EntradaAlvoMeta{Nome: s("Entregas"), Tipo: s(alvoTarefas), TarefaIDs: &[]pgtype.UUID{}}, "tarefaIds"},
		{EntradaAlvoMeta{Nome: s(" "), Tipo: s(alvoSimNao)}, "nome"},
		{EntradaAlvoMeta{Nome: s("X"), Tipo: s("outro")}, "tipo"},
	}
	for i, c := range casos {
		if got := campoDoErro(c.e.conferir()); got != c.campo {
			t.Errorf("caso %d: campo %q, quer %q", i, got, c.campo)
		}
	}
	m := EntradaAlvoMeta{Nome: s("Receita"), Tipo: s(alvoMoeda), Inicio: f(3), Alvo: f(10)}
	if err := m.conferir(); err != nil || *m.Atual != 3 || *m.Unidade != moedaPadraoMeta {
		t.Fatalf("padrões da moeda: %+v, %v", m, err)
	}
}

func TestAtualizacaoDoAlvoPorTipo(t *testing.T) {
	f := 3.0
	feito := true
	if campoDoErro((&AtualizacaoAlvoMeta{Atual: &f}).conferir(alvoTarefas)) != "tipo" {
		t.Fatal("alvo Tarefas não se atualiza na mão")
	}
	if campoDoErro((&AtualizacaoAlvoMeta{Feito: &feito}).conferir(alvoNumero)) != "feito" {
		t.Fatal("número não leva feito")
	}
	if campoDoErro((&AtualizacaoAlvoMeta{Atual: &f}).conferir(alvoSimNao)) != "atual" {
		t.Fatal("sim/não não leva atual")
	}
	if err := (&AtualizacaoAlvoMeta{Feito: &feito}).conferir(alvoSimNao); err != nil {
		t.Fatal(err)
	}
}
