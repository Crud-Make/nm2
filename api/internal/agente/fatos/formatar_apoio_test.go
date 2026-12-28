package fatos

import (
	"strings"
	"testing"
	"time"
)

// vocabTarefas e vocabProcessos são dois domínios de exemplo: o núcleo não conhece nenhum deles.
func vocabTarefas() Vocabulario {
	return Vocabulario{
		Dominio:   "registros",
		Entidade:  Nome{"tarefa", "tarefas"},
		Bases:     map[string]string{"historico": "na fotografia histórica", "atual": "na base atual"},
		NomesBase: map[string]string{"historico": "base histórica", "atual": "base atual"},
		Origem:    "do sistema de tarefas",
		Dimensoes: map[string]Nome{
			"lista": {"lista", "listas"}, "status": {"status", "status"}, "responsavel": {"responsável", "responsáveis"},
		},
		Campos: map[string]Nome{
			"status": {"status", "status"}, "prazo": {"prazo", "prazos"}, "prioridade": {"prioridade", "prioridades"},
			"responsaveis": {"responsável", "responsáveis"}, "inicio": {"início", "inícios"},
		},
		Feminino: map[string]bool{"tarefa": true, "lista": true, "prioridade": true},
		Prazos:   map[string]bool{"prazo": true},
		Pessoas:  map[string]bool{"responsaveis": true},
	}
}

func vocabProcessos() Vocabulario {
	return Vocabulario{
		Dominio:   "juridico",
		Entidade:  Nome{"processo", "processos"},
		Bases:     map[string]string{"acervo": "no acervo processual"},
		NomesBase: map[string]string{"acervo": "acervo processual"},
		Dimensoes: map[string]Nome{"vara": {"vara", "varas"}, "fase": {"fase", "fases"}},
		Campos: map[string]Nome{
			"prazo_processual": {"prazo processual", "prazos processuais"}, "advogados": {"advogado", "advogados"},
			"fase": {"fase", "fases"}, "audiencia": {"audiência", "audiências"},
		},
		Feminino: map[string]bool{"vara": true, "fase": true, "audiencia": true},
		Prazos:   map[string]bool{"prazo_processual": true},
		Pessoas:  map[string]bool{"advogados": true},
	}
}

func ptr[T any](v T) *T { return &v }

func preenchido(s string) Campo { return Campo{Estado: EstadoPreenchido, Texto: &s} }

func emData(t time.Time, comHora bool) Campo {
	return Campo{Estado: EstadoPreenchido, Instante: &t, ComHora: comHora}
}

// todasAsFormas devolve as formas distintas que um formatador produz variando a semente.
func todasAsFormas(t *testing.T, e Evidencia, campos []string, v Vocabulario) map[string]bool {
	t.Helper()
	vistas := map[string]bool{}
	for i := range 200 {
		fs := Formatar(e, campos, v, "pedido-"+string(rune('a'+i%26))+strings.Repeat("x", i/26))
		var ts []string
		for _, f := range fs {
			ts = append(ts, f.Texto)
		}
		vistas[strings.Join(ts, "\n")] = true
	}
	return vistas
}

func um(t *testing.T, fs []Fato) Fato {
	t.Helper()
	if len(fs) != 1 {
		t.Fatalf("esperava 1 fato, veio %d: %+v", len(fs), fs)
	}
	return fs[0]
}

// semente que cai na primeira forma de cada template, para os exemplos da 036 ficarem fixos.
func primeiraForma(t *testing.T, tipo string, n int) string {
	t.Helper()
	formas := make([]string, n)
	for i := range formas {
		formas[i] = string(rune('0' + i))
	}
	for i := range 1000 {
		s := "s" + string(rune('a'+i%26)) + strings.Repeat("y", i/26)
		if escolher(s, tipo, formas...) == "0" {
			return s
		}
	}
	t.Fatal("sem semente para a primeira forma")
	return ""
}
