package historico

import (
	"slices"
	"strings"
	"testing"
)

// Nomes e ids inventados: nada do arquivo real.
const (
	fulano      = "Fulano Exemplo"
	fulanoMenc  = "[@Fulano Exemplo](#9001)"
	fulanoMencE = "[@Fulano Exemplo ](#9001)" // espaço antes do "]", como no ClickUp
	fulanoMencG = "[@fulano  exemplo](#9001)" // mesmo id, outra grafia
)

func TestNomeSimplesUneComMencaoDeUmID(t *testing.T) {
	idt := identificar([]string{fulano, fulanoMenc, fulanoMencE, fulanoMencG, "Beto Teste"})
	if got := idt.rotulos(); !slices.Equal(got, []string{"Beto Teste", fulano}) {
		t.Fatalf("rótulos %v", got)
	}
	if got := idt.grafias[fulano]; len(got) != 4 {
		t.Fatalf("grafias do Fulano %v", got)
	}
}

func TestMesmoNomeComDoisIDsNaoUne(t *testing.T) {
	idt := identificar([]string{"Ana Teste", "[@Ana Teste](#11)", "[@Ana Teste](#7)"})
	want := []string{"Ana Teste", "Ana Teste (1)", "Ana Teste (2)"}
	if got := idt.rotulos(); !slices.Equal(got, want) {
		t.Fatalf("rótulos %v, esperado %v", got, want)
	}
	if idt.rotulo["[@Ana Teste](#7)"] != "Ana Teste (1)" || idt.rotulo["Ana Teste"] != "Ana Teste" {
		t.Fatalf("ordem pelo id ou nome simples errado: %v", idt.rotulo)
	}
	for _, r := range idt.rotulos() {
		if strings.Contains(r, "#") {
			t.Fatalf("id cru no rótulo %q", r)
		}
	}
	g, err := idt.resolver([]string{"ana teste"})
	if err != nil || !slices.Equal(g, []string{"Ana Teste"}) {
		t.Fatalf("nome simples ambíguo achou %v (%v)", g, err)
	}
}

func TestFiltroPorQualquerGrafiaAchaAPessoa(t *testing.T) {
	idt := identificar([]string{fulano, fulanoMenc, fulanoMencE})
	for _, pedido := range []string{"fulano exemplo", " FULANO  EXEMPLO ", fulanoMenc, fulanoMencE} {
		g, err := idt.resolver([]string{pedido})
		if err != nil || len(g) != 3 {
			t.Fatalf("%q achou %v (%v)", pedido, g, err)
		}
	}
	if _, err := idt.resolver([]string{"[@Fulano Exemplo](#5)"}); err == nil {
		t.Fatal("menção de id que não está no conjunto não pode casar")
	}
}

// linhasResponsaveis: t1 tem as duas grafias do Fulano, t2 só a menção, t3 só o nome, t4 outra pessoa.
func linhasResponsaveis() []linhaConsulta {
	resp := [][]string{{fulano, fulanoMenc}, {fulanoMencE}, {fulano}, {"Beto Teste"}}
	var l []linhaConsulta
	for k, r := range resp {
		it := registroSintetico(k + 1)
		it.Responsaveis = r
		l = append(l, linhaConsulta{item: it, conteudo: it.HashLinha})
	}
	return l
}

func TestTarefaComAsDuasGrafiasContaUmaVez(t *testing.T) {
	c := Consulta{Entidade: EntidadeTarefa, Base: BaseHistorico, AgruparPor: "responsavel"}
	got, err := contarEmMemoria(c, linhasResponsaveis(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Grupos) != 2 || got.Grupos[1].Rotulo != fulano || got.Grupos[1].Total != 3 || !got.MultiValor {
		t.Fatalf("grupos %+v", got.Grupos)
	}
	c = Consulta{Entidade: EntidadeTarefa, Base: BaseHistorico, Filtros: Filtros{Responsaveis: []string{fulanoMenc}}}
	if got, err = contarEmMemoria(c, linhasResponsaveis(), ""); err != nil || got.Total != 3 {
		t.Fatalf("filtro pela menção: %d (%v)", got.Total, err)
	}
	v := valoresDe(linhasResponsaveis())
	if r := v.Dimensoes["responsaveis"]; len(r) != 2 || *r[1].Valor != fulano || r[1].Total != 3 {
		t.Fatalf("valores %+v", r)
	}
}
