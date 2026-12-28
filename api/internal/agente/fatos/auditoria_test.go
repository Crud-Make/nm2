package fatos

import (
	"strings"
	"testing"
	"time"
)

// Achado alto 3: a contagem e a lista sem filtro dizem que são da base inteira; com filtro, não.
func TestSemFiltroDizTotalGeral(t *testing.T) {
	v := vocabTarefas()
	c := um(t, Formatar(Evidencia{N: 1, Tipo: TipoContagem, Base: "historico", Total: ptr(12)}, nil, v, "s"))
	if c.Texto != "Na fotografia histórica, com a base inteira e nenhum filtro aplicado, o total geral é de 12 tarefas." {
		t.Errorf("contagem sem filtro: %q", c.Texto)
	}
	l := um(t, Formatar(Evidencia{N: 1, Tipo: TipoLista, Base: "historico", Total: ptr(12),
		Itens: []Item{item("c01", nil, nil)}}, nil, v, "s"))
	if !strings.HasPrefix(l.Texto, "Na fotografia histórica, com a base inteira e nenhum filtro aplicado, a lista geral") ||
		!strings.HasSuffix(l.Texto, "Total geral: 12 tarefas; aqui aparecem 1 tarefa.") {
		t.Errorf("lista sem filtro:\n%s", l.Texto)
	}
	filtro := []Filtro{{Dimensao: "status", Valores: []string{"aberta"}}}
	for _, tipo := range []string{TipoContagem, TipoLista} {
		e := Evidencia{N: 1, Tipo: tipo, Base: "historico", Total: ptr(3), Filtros: filtro, Itens: []Item{item("c01", nil, nil)}}
		if f := um(t, Formatar(e, nil, v, "s")); strings.Contains(f.Texto, "geral") || strings.Contains(f.Texto, "base inteira") {
			t.Errorf("%s com filtro diz total geral: %q", tipo, f.Texto)
		}
	}
}

// Achado baixo: prazo e pessoa vêm do vocabulário, não do nome do campo.
func TestTipoDoCampoPeloVocabulario(t *testing.T) {
	v := vocabTarefas()
	v.Campos["prazo_extra"] = Nome{"prazo extra", "prazos extras"}
	v.Campos["etiquetas"] = Nome{"etiqueta", "etiquetas"}
	d := emData(time.Date(2026, 3, 10, 3, 0, 0, 0, time.UTC), false)
	casos := []struct {
		chave, quer string
		c           Campo
	}{
		{"prazo", FatoPrazo, d},
		{"prazo_extra", FatoData, d}, // começa com "prazo", mas não está declarado
		{"responsaveis", FatoResponsavel, Campo{Estado: EstadoPreenchido, Lista: []string{"Ana Souza"}}},
		{"etiquetas", FatoListaCampo, Campo{Estado: EstadoPreenchido, Lista: []string{"urgente"}}},
	}
	for _, c := range casos {
		f := um(t, Formatar(evItem(item("c01", nil, map[string]Campo{c.chave: c.c})), []string{c.chave}, v, "s"))
		if f.Tipo != c.quer {
			t.Errorf("%s: tipo %q, queria %q", c.chave, f.Tipo, c.quer)
		}
	}
}
