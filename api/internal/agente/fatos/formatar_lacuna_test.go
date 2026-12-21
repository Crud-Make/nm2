package fatos

import (
	"strings"
	"testing"
)

func TestLacunasTemCampoIDEBase(t *testing.T) {
	casos := []struct {
		l    Lacuna
		base string
		quer []string
	}{
		{Lacuna{Classe: LacunaCampoVazio, Campo: "prioridade", ID: "c01"}, "historico",
			[]string{"Sem informação: na fotografia histórica, a tarefa c01 ", " prioridade preenchida."}},
		{Lacuna{Classe: LacunaCampoInexistente, Campo: "comarca", ID: "c07"}, "historico",
			[]string{"Sem informação: na fotografia histórica, ", "o campo comarca", "nas tarefas (pedido para a tarefa c07)."}},
		{Lacuna{Classe: LacunaNaoLocalizado, ID: "c06"}, "historico",
			[]string{"Sem informação: na fotografia histórica, ", "a tarefa c06", "entre as tarefas que você pode ver."}},
		{Lacuna{Classe: LacunaValorInexistente, Campo: "lista", Valor: "Trabalhista"}, "atual",
			[]string{"Sem informação: na base atual, ", "lista Trabalhista", "entre as tarefas."}},
	}
	for _, c := range casos {
		e := Evidencia{N: 2, Tipo: TipoLista, Base: c.base, Total: ptr(0), Lacunas: []Lacuna{c.l}}
		formas := todasAsFormas(t, e, nil, vocabTarefas())
		if len(formas) != 2 {
			t.Errorf("%s: esperava 2 formas, veio %v", c.l.Classe, formas)
		}
		for f := range formas {
			for _, p := range c.quer {
				if !strings.Contains(f, p) {
					t.Errorf("%s: faltou %q em %q", c.l.Classe, p, f)
				}
			}
		}
		if fs := Formatar(e, nil, vocabTarefas(), "a"); fs[0].Tipo != FatoAusencia || fs[0].Fonte != 2 {
			t.Errorf("%s: %+v", c.l.Classe, fs[0])
		}
	}
}

// A c06 (restrita) e a c99 (inexistente) saem com a mesma frase: a resposta não revela existência.
func TestNaoLocalizadoInexistenteERestritoIguais(t *testing.T) {
	frase := func(id string) string {
		e := Evidencia{N: 1, Tipo: TipoLista, Base: "historico", Total: ptr(0),
			Lacunas: []Lacuna{{Classe: LacunaNaoLocalizado, ID: id}}}
		return strings.Replace(um(t, Formatar(e, nil, vocabTarefas(), "m")).Texto, id, "ID", 1)
	}
	if a, b := frase("c06"), frase("c99"); a != b {
		t.Fatalf("frases diferentes: %q, %q", a, b)
	}
}

func TestLacunaOutroDominioEClasseDesconhecida(t *testing.T) {
	e := Evidencia{N: 1, Tipo: TipoLista, Base: "acervo", Total: ptr(0), Lacunas: []Lacuna{
		{Classe: LacunaCampoVazio, Campo: "audiencia", ID: "0001234-56"},
		{Classe: "inventada", Campo: "fase", ID: "x"},
	}}
	f := um(t, Formatar(e, nil, vocabProcessos(), primeiraForma(t, LacunaCampoVazio, 2)))
	if f.Texto != "Sem informação: no acervo processual, o processo 0001234-56 não tem audiência preenchida." {
		t.Fatalf("veio %q", f.Texto)
	}
}

// Campo nulo do item e lacuna do mesmo campo dizem a mesma ausência: sai uma vez só.
func TestLacunaCobertaPeloCampoNaoRepete(t *testing.T) {
	e := evItem(item("c01", nil, map[string]Campo{"prioridade": {Estado: EstadoNulo}}))
	e.Lacunas = []Lacuna{{Classe: LacunaCampoVazio, Campo: "prioridade", ID: "c01"}}
	f := um(t, Formatar(e, []string{"prioridade"}, vocabTarefas(), "a"))
	if f.Texto != "Sem informação: na fotografia histórica, a tarefa c01 não tem prioridade preenchida." {
		t.Fatalf("veio %q", f.Texto)
	}
}
