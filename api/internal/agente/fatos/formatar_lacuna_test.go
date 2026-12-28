package fatos

import (
	"strings"
	"testing"
)

// As lacunas saem com as frases fixas do CACO (frases.go), o ID, o campo e o nome curto da base no fim.
func TestLacunasTemCampoIDEBase(t *testing.T) {
	casos := []struct {
		l    Lacuna
		base string
		quer string
	}{
		{Lacuna{Classe: LacunaCampoVazio, Campo: "prioridade", ID: "c01"}, "historico",
			"Sem informação: a tarefa c01 não tem o campo prioridade preenchido no registro (base histórica)."},
		{Lacuna{Classe: LacunaCampoInexistente, Campo: "comarca", ID: "c07"}, "historico",
			"Sem informação: o campo comarca não existe nos registros do sistema de tarefas (pedido para a tarefa c07, base histórica)."},
		{Lacuna{Classe: LacunaNaoLocalizado, ID: "c06"}, "historico",
			"Sem informação: a tarefa c06 não foi localizada nos registros que você pode ver (base histórica)."},
	}
	for _, c := range casos {
		e := Evidencia{N: 2, Tipo: TipoLista, Base: c.base, Total: ptr(0), Lacunas: []Lacuna{c.l}}
		fs := Formatar(e, nil, vocabTarefas(), "a")
		if len(fs) != 1 || fs[0].Texto != c.quer || fs[0].Tipo != FatoAusencia || fs[0].Fonte != 2 {
			t.Errorf("%s: veio %+v, queria %q", c.l.Classe, fs, c.quer)
		}
	}
	v := Lacuna{Classe: LacunaValorInexistente, Campo: "lista", Valor: "Trabalhista"}
	for f := range todasAsFormas(t, Evidencia{N: 2, Tipo: TipoLista, Base: "atual", Total: ptr(0), Lacunas: []Lacuna{v}}, nil, vocabTarefas()) {
		if !strings.HasPrefix(f, PrefixoSemInformacao) || !strings.Contains(f, "lista Trabalhista") || !strings.HasSuffix(f, "(base atual).") {
			t.Errorf("valor_inexistente: %q", f)
		}
	}
}

// As frases fixas são as de registros/ausencia.go, letra por letra.
func TestFrasesFixasDoCaco(t *testing.T) {
	casos := map[string]string{
		FraseCampoInexistente("pedido", "do ClickUp"): "Sem informação: o campo pedido não existe nos registros do ClickUp.",
		FraseCampoInexistente("pedido", ""):           "Sem informação: o campo pedido não existe nos registros.",
		FraseCampoVazio("a tarefa c01", "prioridade"): "Sem informação: a tarefa c01 não tem prioridade preenchido no registro.",
		FraseNaoLocalizado("a tarefa abc", true):      "Sem informação: a tarefa abc não foi localizada nos registros que você pode ver.",
		FraseNaoLocalizado("o processo 1", false):     "Sem informação: o processo 1 não foi localizado nos registros que você pode ver.",
		FraseAcervo: "Se esse dado estiver em algum documento, você pode perguntar ao acervo; não sei se ele está lá.",
	}
	for got, quer := range casos {
		if got != quer {
			t.Errorf("veio %q, queria %q", got, quer)
		}
	}
}

// Sem a base, a frase fixa sai sem parênteses; sem o nome curto no vocabulário, a base sai pela chave.
func TestLacunaSemNomeDeBase(t *testing.T) {
	v := vocabTarefas()
	v.NomesBase = nil
	e := Evidencia{N: 1, Tipo: TipoLista, Base: "historico", Total: ptr(0), Lacunas: []Lacuna{{Classe: LacunaNaoLocalizado, ID: "c9"}}}
	if f := um(t, Formatar(e, nil, v, "a")).Texto; !strings.HasSuffix(f, "(base historico).") {
		t.Errorf("veio %q", f)
	}
	e.Base = ""
	if f := um(t, Formatar(e, nil, v, "a")).Texto; strings.Contains(f, "(") {
		t.Errorf("sem base não há parênteses: %q", f)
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
	f := um(t, Formatar(e, nil, vocabProcessos(), "a"))
	if f.Texto != "Sem informação: o processo 0001234-56 não tem o campo audiência preenchido no registro (acervo processual)." {
		t.Fatalf("veio %q", f.Texto)
	}
}

// Campo nulo do item e lacuna do mesmo campo dizem a mesma ausência: sai uma vez só.
func TestLacunaCobertaPeloCampoNaoRepete(t *testing.T) {
	e := evItem(item("c01", nil, map[string]Campo{"prioridade": {Estado: EstadoNulo}}))
	e.Lacunas = []Lacuna{{Classe: LacunaCampoVazio, Campo: "prioridade", ID: "c01"}}
	f := um(t, Formatar(e, []string{"prioridade"}, vocabTarefas(), "a"))
	if f.Texto != "Sem informação: a tarefa c01 não tem o campo prioridade preenchido no registro (base histórica)." {
		t.Fatalf("veio %q", f.Texto)
	}
}
