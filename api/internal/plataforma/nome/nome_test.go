package nome

import (
	"slices"
	"strings"
	"testing"
)

// casam é como a equipe escreve de ouvido e como está no cadastro.
var casam = [][2]string{
	{"Umbuseiro", "Umbuzeiro"}, {"Bras", "Braz"}, {"Luis", "Luiz"}, {"Sousa", "Souza"}, {"Tiago", "Thiago"},
	{"Rafael", "Raphael"}, {"Valter", "Walter"}, {"Mirella", "Mirela"}, {"Yara", "Iara"}, {"Cristina", "Christina"},
	{"Elisabete", "Elizabeth"}, {"Mateus", "Matheus"}, {"Vitor", "Victor"}, {"Batista", "Baptista"}, {"Felipe", "Phelippe"},
	{"Manoel", "Manuel"}, {"Wellington", "Welington"}, {"William", "Willian"}, {"Jackeline", "Jaqueline"}, {"Kauã", "Cauã"},
	{"Helena", "Elena"}, {"Assunção", "Assumpção"}, {"Conceissão", "Conceição"}, {"Gonsalves", "Gonçalves"},
	{"Cavalcante", "Cavalcanti"}, {"Giovane", "Giovani"}, {"Correia", "Corrêa"}, {"Andreia", "Andréa"}, {"Jerson", "Gerson"},
	{"Cheila", "Sheila"}, {"Stela", "Estela"}, {"Queirós", "Queiroz"}, {"Vanderlei", "Wanderley"}, {"Natália", "Nathália"},
	{"Pricila", "Priscila"}, {"Isabel", "Izabel"}, {"Marcus", "Marcos"}, {"Fereira", "Ferreira"}, {"Ubmuzeiro", "Umbuzeiro"},
	{"Figueredo", "Figueiredo"}, {"Olivera", "Oliveira"}, {"Rodriguez", "Rodrigues"}, {"Edvaldo", "Edivaldo"},
	{"Nacimento", "Nascimento"}, {"Kavalcanty", "Cavalcante"}, {"Umbusero", "Umbuzeiro"}, {"Iduardo", "Eduardo"}, {"Joao", "João"}, {"JOSÉ", "jose"}, {"Unbuzeiro", "Umbuzeiro"}, {"Miriam", "Mirian"},
	{"tiago bras", "Thiago de Souza Braz"}, {"Souza Maria", "Maria das Dores Sousa"}, {"Loja 2", "Loja 2 Centro"},
}

// naoCasam são pessoas diferentes de nome quase igual: homem e mulher é o erro mais grave.
var naoCasam = [][2]string{
	{"Ana", "Ane"}, {"Marcos", "Marcelo"}, {"Mario", "Maria"}, {"Silva", "Silveira"}, {"João", "Joana"}, {"Paulo", "Paula"},
	{"Carlos", "Carla"}, {"Fernando", "Fernanda"}, {"Rafael", "Rafaela"}, {"Gabriel", "Gabriela"}, {"Daniel", "Daniela"},
	{"Joaquim", "Joaquina"}, {"Valentim", "Valentina"}, {"Domingos", "Domingas"}, {"Antônio", "Antônia"},
	{"Francisco", "Francisca"}, {"Roberto", "Roberta"}, {"Alexandre", "Alexandra"}, {"Cláudio", "Cláudia"},
	{"Márcio", "Márcia"}, {"Flávio", "Flávia"}, {"Adriano", "Adriana"}, {"Luciano", "Luciana"}, {"Juliano", "Juliana"},
	{"Marcelo", "Marcela"}, {"Giovane", "Giovana"}, {"André", "Andréa"}, {"Michel", "Michele"}, {"Denis", "Denise"},
	{"Luiz", "Luiza"}, {"Luzia", "Luiza"}, {"José", "Josi"}, {"Nilson", "Wilson"}, {"Pereira", "Ferreira"},
	{"Márcia", "Maria"}, {"Márcio", "Mário"}, {"Marques", "Marcos"}, {"Daniel", "Danilo"}, {"Bruno", "Bruna"},
	{"Cristian", "Cristina"}, {"Cristian", "Cristiane"}, {"Marcial", "Márcia"}, {"William", "Vivian"}, {"Adelmar", "Adelma"},
	{"Andrei", "Andreia"}, {"Claudinei", "Claudine"}, {"Franciel", "Franciele"}, {"ssssss", "Fernando"},
	{"Umbuzeiro", "Mandacaru"}, {"5001234", "5001235"}, {"Loja 2", "Loja 3"}, {"Lote 1234567", "Lote 1234568"},
	{"Thiago Braz", "Thiago Souza"}, {"", "Thiago Braz"}, {"de", "Maria de Souza"},
}

func TestEm(t *testing.T) {
	for _, p := range casam {
		if a, ok := Ler(p[0]).Em(p[1]); !ok || a.Escrito == "" {
			t.Errorf("%q deveria achar %q", p[0], p[1])
		}
	}
	for _, p := range naoCasam {
		for _, par := range [][2]string{p, {p[1], p[0]}} {
			if a, ok := Ler(par[0]).Em(par[1]); ok {
				t.Errorf("%q não pode achar %q (achou %+v)", par[0], par[1], a)
			}
		}
	}
	t.Logf("casam %d, não casam %d", len(casam), len(naoCasam))
}

// O que soa igual vem antes do que tem uma letra errada, e o nome volta como está no cadastro.
func TestEm_ComoEstaEscrito(t *testing.T) {
	for _, c := range []struct {
		termo, texto string
		quer         Achado
	}{
		{"umbuseiro", "Pousada UMBUZEIRO Fictícia", Achado{Escrito: "UMBUZEIRO"}},
		{"figueredo", "Rui Figueiredo", Achado{Escrito: "Figueiredo", Letras: 1}},
		{"braz tiago", "Thiago Bras", Achado{Escrito: "Bras Thiago"}},
		{"ferrera", "Ferreira e Ferrera", Achado{Escrito: "Ferrera"}},
	} {
		if a, ok := Ler(c.termo).Em(c.texto); !ok || a != c.quer {
			t.Errorf("%q em %q = %+v, %v; quer %+v", c.termo, c.texto, a, ok, c.quer)
		}
	}
}

func TestAviso(t *testing.T) {
	um := Aviso("Umbuseiro", []string{"Umbuzeiro", "UMBUZEIRO"})
	if um != `Não achei "Umbuseiro"; o nome mais parecido é Umbuzeiro.` {
		t.Error(um)
	}
	dois := Aviso("Luis", []string{"Luiz Um", "Luiz Dois"})
	if !strings.Contains(dois, "são Luiz Um e Luiz Dois") || !strings.Contains(dois, "Qual deles") {
		t.Error("dois parecidos viram pergunta:", dois)
	}
	muitos := Aviso("Luis", slices.Repeat([]string{"Luiz 1", "Luiz 2", "Luiz 3", "Luiz 4", "Luiz 5", "Luiz 6", "Luiz 7"}, 2))
	if !strings.Contains(muitos, "Luiz 5 e mais 2.") || strings.Contains(muitos, "Luiz 6") {
		t.Error("teto da pergunta:", muitos)
	}
	if sem := Aviso("Umbuseiro", nil); !strings.Contains(sem, "nome parecido") {
		t.Error("sem o nome usado:", sem)
	}
}
