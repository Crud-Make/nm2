package fatos

import (
	"strings"
	"testing"
	"time"
)

func leitura(s string) Interpretacao { return Interpretacao{Tipo: InterpretacaoLeitura, Texto: s} }

func evStatus(valor string) []Evidencia {
	return []Evidencia{{N: 1, Tipo: TipoLista, Itens: []Item{{ID: "c01", Campos: map[string]Campo{"status": preenchido(valor)}}}}}
}

// Achado alto 2: estado que a evidência não trouxe é fato sem evidência; o que ela trouxe passa, em qualquer flexão.
func TestInterpretacaoEstadoForaDaEvidencia(t *testing.T) {
	for _, c := range []struct{ texto, status string }{
		{"a tarefa já está concluída e pode ser arquivada.", "aberta"},
		{"as cobranças pagas pedem conferência.", "em aberto"},
		{"o processo suspenso pede atenção.", "em andamento"},
		{"a proposta encerrada pede revisão.", "pendente"},
	} {
		if ok, m := ConferirInterpretacao(leitura(c.texto), evStatus(c.status)); ok || m != MotivoEstado {
			t.Errorf("%q com status %q: ok=%v motivo=%q, devia reprovar por estado", c.texto, c.status, ok, m)
		}
	}
	for _, c := range []struct{ texto, status string }{
		{"a tarefa em andamento pede atenção.", "em andamento"},
		{"as tarefas concluídas podem ser revisadas.", "concluída"},
		{"vale acompanhar a proposta pendente.", "pendente"},
	} {
		if ok, m := ConferirInterpretacao(leitura(c.texto), evStatus(c.status)); !ok {
			t.Errorf("%q com status %q reprovada (%s), devia passar", c.texto, c.status, m)
		}
	}
}

// Achado médio 1: nome conhecido do tenant fora das evidências reprova em qualquer caixa; o das evidências passa.
func TestInterpretacaoNomeConhecidoEmMinuscula(t *testing.T) {
	evs := evidenciasDeTeste()
	conhecidos := []string{"Ana Souza", "Bruno Lima", "Carla Dias", "Carla Mendes"}
	semBruno := evs[:1]
	for _, c := range []struct {
		texto string
		evs   []Evidencia
	}{
		{"vale passar a tarefa para o bruno lima, que está livre.", semBruno},
		{"vale passar a tarefa para o bruno, que está livre.", semBruno},
		{"a carga pode ir para carla mendes.", evs},
	} {
		if ok, m := ConferirInterpretacao(leitura(c.texto), c.evs, conhecidos...); ok || m != MotivoNomeFora {
			t.Errorf("%q: ok=%v motivo=%q, devia reprovar por nome", c.texto, ok, m)
		}
	}
	for _, texto := range []string{
		"vale passar a tarefa para o bruno lima, que está livre.",
		"a carga de ana souza pode ir para bruno.",
		"a carla pode ajudar na carga.", // "carla" não é único entre os conhecidos
	} {
		if ok, m := ConferirInterpretacao(leitura(texto), evs, conhecidos...); !ok {
			t.Errorf("%q reprovada (%s), devia passar", texto, m)
		}
	}
	args := []byte(`{"ato":"responder","fontes":[1],"interpretacao":{"tipo":"sugestao","texto":"vale passar para o bruno lima."}}`)
	if r, _ := LerResposta(args, evs, conhecidos...); r.Interpretacao != nil {
		t.Error("LerResposta manteve a interpretação com nome conhecido fora da fonte escolhida")
	}
	if r, _ := LerResposta(args, evs); r.Interpretacao == nil {
		t.Error("sem conhecidos, LerResposta devia seguir a regra de antes")
	}
}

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
