package fatos

import (
	"strings"
	"testing"
)

func TestContagemPluralBaseEFiltros(t *testing.T) {
	s := primeiraForma(t, FatoContagem, 3)
	casos := []struct {
		total int
		quer  string
	}{
		{0, "Na fotografia histórica, há 0 tarefas com lista Trabalhista."},
		{1, "Na fotografia histórica, há 1 tarefa com lista Trabalhista."},
		{2, "Na fotografia histórica, há 2 tarefas com lista Trabalhista."},
	}
	for _, c := range casos {
		e := Evidencia{N: 1, Tipo: TipoContagem, Base: "historico", Total: ptr(c.total),
			Filtros: []Filtro{{Dimensao: "lista", Valores: []string{"Trabalhista"}}}}
		f := um(t, Formatar(e, nil, vocabTarefas(), s))
		if f.Texto != c.quer || f.Fonte != 1 || f.Tipo != FatoContagem {
			t.Errorf("total %d: %+v", c.total, f)
		}
	}
}

func TestContagemTodasAsFormasTemBaseETotal(t *testing.T) {
	e := Evidencia{N: 2, Tipo: TipoContagem, Base: "atual", Total: ptr(5),
		Filtros: []Filtro{{Dimensao: "status", Valores: []string{"em andamento", "concluída"}}}}
	formas := todasAsFormas(t, e, nil, vocabTarefas())
	if len(formas) != 3 {
		t.Fatalf("esperava 3 formas, veio %d: %v", len(formas), formas)
	}
	for f := range formas {
		if !strings.Contains(f, "na base atual") && !strings.Contains(f, "Na base atual") {
			t.Errorf("sem base: %q", f)
		}
		if !strings.Contains(f, "5 tarefas com status em andamento ou concluída") {
			t.Errorf("sem total e filtro: %q", f)
		}
	}
}

func TestContagemSemTotalNaoEscreve(t *testing.T) {
	if fs := Formatar(Evidencia{N: 1, Tipo: TipoContagem}, nil, vocabTarefas(), "x"); len(fs) != 0 {
		t.Fatalf("contagem sem total escreveu %+v", fs)
	}
}

func TestGruposExemplo8(t *testing.T) {
	e := Evidencia{N: 1, Tipo: TipoContagem, Base: "historico", Agrupamento: "responsavel", Total: ptr(7), MultiValor: true,
		Filtros: []Filtro{{Dimensao: "status", Valores: []string{"em andamento"}}},
		Grupos: []Grupo{{Rotulo: "Ana Souza", Total: 4}, {Rotulo: "Carla Dias", Total: 1},
			{Total: 1, Especial: EstadoListaVazia}, {Total: 1, Especial: EstadoNulo}}}
	f := um(t, Formatar(e, nil, vocabTarefas(), primeiraForma(t, FatoGrupos, 2)))
	quer := "Tarefas com status em andamento na fotografia histórica, por responsável:\n" +
		"- Ana Souza: 4\n- Carla Dias: 1\n- sem responsável (lista vazia): 1\n- sem responsável (campo nulo): 1\n" +
		"Total: 7 tarefas distintas. Uma tarefa com mais de um responsável conta em cada um."
	if f.Texto != quer || f.Tipo != FatoGrupos {
		t.Fatalf("veio:\n%s", f.Texto)
	}
	if n := len(todasAsFormas(t, e, nil, vocabTarefas())); n != 2 {
		t.Errorf("esperava 2 formas, veio %d", n)
	}
}

func TestGruposOutroDominioConcordancia(t *testing.T) {
	e := Evidencia{N: 3, Tipo: TipoContagem, Base: "acervo", Agrupamento: "vara", Total: ptr(1), MultiValor: true,
		Grupos: []Grupo{{Rotulo: "1ª Vara Cível", Total: 1}, {Total: 0, Especial: EstadoTextoNaoData}}}
	f := um(t, Formatar(e, nil, vocabProcessos(), "q"))
	for _, p := range []string{"cervo processual", "- 1ª Vara Cível: 1", "- vara em texto que não é data: 0",
		"Total: 1 processo distinto.", "Um processo com mais de uma vara conta em cada uma."} {
		if !strings.Contains(f.Texto, p) {
			t.Errorf("faltou %q em:\n%s", p, f.Texto)
		}
	}
}

func TestDeterminismo(t *testing.T) {
	e := Evidencia{N: 1, Tipo: TipoContagem, Base: "historico", Total: ptr(3)}
	a := Formatar(e, nil, vocabTarefas(), "mesmo")
	for range 20 {
		if b := Formatar(e, nil, vocabTarefas(), "mesmo"); b[0] != a[0] {
			t.Fatalf("mesma entrada, textos diferentes: %q, %q", a[0].Texto, b[0].Texto)
		}
	}
}
