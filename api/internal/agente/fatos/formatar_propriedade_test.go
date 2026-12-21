package fatos

import (
	"strings"
	"testing"
)

var estados = []string{EstadoPreenchido, EstadoNulo, EstadoListaVazia, EstadoTextoNaoData, EstadoInexistente, EstadoNaoRetornado}

// marcasDeAusencia são os pedaços que só uma frase de ausência escreve.
var marcasDeAusencia = []string{"sem informação", "não tem", "não existe", "não há", "não foi localizad", "não encontrei",
	"vazi", "sem "}

func temAusencia(s string) bool {
	s = strings.ToLower(s)
	for _, m := range marcasDeAusencia {
		if strings.Contains(s, m) {
			return true
		}
	}
	return false
}

func campoNoEstado(estado string) Campo {
	switch estado {
	case EstadoPreenchido:
		return preenchido("em análise")
	case EstadoTextoNaoData:
		return Campo{Estado: estado, Texto: ptr("a combinar")}
	}
	return Campo{Estado: estado}
}

func provaAusencia(estado string) bool {
	return estado == EstadoNulo || estado == EstadoListaVazia || estado == EstadoInexistente
}

// Para toda combinação de estados de dois campos, no registro só e na lista, cada campo só fala de ausência quando o
// estado prova a ausência, e texto_nao_data sempre traz o texto.
func TestPropriedadeAusenciaSoComProva(t *testing.T) {
	campos := []string{"prazo", "prioridade"}
	for _, v := range []Vocabulario{vocabTarefas(), vocabProcessos()} {
		for _, a := range estados {
			for _, b := range estados {
				cs := map[string]Campo{"prazo": campoNoEstado(a), "prioridade": campoNoEstado(b)}
				if b == EstadoNaoRetornado {
					delete(cs, "prioridade")
				}
				estadoDe := []string{a, b}
				so := Formatar(evItem(item("r1", ptr("Sem informação: não tem"), cs)), campos, v, a+b)
				for i, f := range so {
					conferirPedaco(t, estadoDe[i], strings.ReplaceAll(f.Texto, "“Sem informação: não tem”", ""))
				}
				e := Evidencia{N: 1, Tipo: TipoLista, Base: "historico", Total: ptr(2),
					Itens: []Item{item("r1", nil, cs), item("r2", nil, cs)}}
				linhas := strings.Split(um(t, Formatar(e, campos, v, a+b)).Texto, "\n")
				for _, l := range linhas[1:3] {
					for i, p := range strings.Split(l, " — ")[1:] {
						conferirPedaco(t, estadoDe[i], p)
					}
				}
			}
		}
	}
}

func conferirPedaco(t *testing.T, estado, texto string) {
	t.Helper()
	if temAusencia(texto) != provaAusencia(estado) {
		t.Errorf("estado %s, ausência %v: %q", estado, temAusencia(texto), texto)
	}
	if estado == EstadoTextoNaoData && !strings.Contains(texto, "“a combinar”") {
		t.Errorf("texto_nao_data sem o texto: %q", texto)
	}
}

// Evidência sem lacuna e sem campo que prove ausência não escreve frase de ausência, em nenhum tipo.
func TestSemLacunaSemAusencia(t *testing.T) {
	evs := []Evidencia{
		{N: 1, Tipo: TipoContagem, Base: "historico", Total: ptr(0)},
		{N: 1, Tipo: TipoLista, Base: "historico", Total: ptr(0)},
		{N: 1, Tipo: TipoValores, Base: "historico", Valores: []Dimensao{{Nome: "status"}}},
		{N: 1, Tipo: TipoAmbiguidade},
		{N: 1, Tipo: TipoRastreio, Base: "historico"},
	}
	for _, e := range evs {
		for _, f := range Formatar(e, nil, vocabTarefas(), "s") {
			if temAusencia(f.Texto) {
				t.Errorf("%s: ausência sem lacuna: %q", e.Tipo, f.Texto)
			}
		}
	}
}
