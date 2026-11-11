package tarefa

import (
	"fmt"
	"strings"
	"testing"
)

// Spec 055-C, tabela "Tipos e valor" e cenário 71: cada tipo com um valor válido e os inválidos, sem banco.

func TestValorDoCampoPorTipo(t *testing.T) {
	opcao := "0190a0b0-0000-7000-8000-000000000001"
	outra := "0190a0b0-0000-7000-8000-000000000002"
	cfg := ConfigCampo{Opcoes: []OpcaoCampo{{ID: opcao, Nome: "A", Cor: "#112233"}}, Maximo: ptr(3)}
	varias := ConfigCampo{Varias: ptr(true)}
	casos := []struct {
		tipo     string
		cfg      ConfigCampo
		valido   string
		invalido []string
	}{
		{tipoCampoTexto, cfg, `"Ligar"`, []string{`""`, `"   "`, `1`, `"` + strings.Repeat("a", 2001) + `"`, `"a\u0000"`}},
		{tipoCampoTextoLongo, cfg, `"` + strings.Repeat("a", 100000) + `"`, []string{`"` + strings.Repeat("a", 100001) + `"`, `true`}},
		{tipoCampoNumero, cfg, `12.5`, []string{`"12"`, `{}`}},
		{tipoCampoMoeda, cfg, `150000`, []string{`1.5`, `1e3`, `"10"`, `9007199254740993`}},
		{tipoCampoData, cfg, `{"data":"2026-11-06T10:00:00Z","comHora":true}`,
			[]string{`{"data":"06/11/2026","comHora":true}`, `{"data":"2026-11-06T10:00:00Z"}`, `{"data":"2026-11-06T10:00:00Z","comHora":true,"x":1}`}},
		{tipoCampoListaSuspensa, cfg, `"` + opcao + `"`, []string{`"` + outra + `"`, `["` + opcao + `"]`}},
		{tipoCampoEtiquetas, cfg, `["` + opcao + `"]`, []string{`["` + outra + `"]`, `["` + opcao + `","` + opcao + `"]`, `"` + opcao + `"`}},
		{tipoCampoCaixa, cfg, `true`, []string{`"sim"`, `1`}},
		{tipoCampoEmail, cfg, `"ana@escritorio.com.br"`, []string{`"ana"`, `"Ana <ana@x.com>"`, `"` + strings.Repeat("a", 250) + `@x.com"`}},
		{tipoCampoTelefone, cfg, `"+5511999998888"`, []string{`"11999998888"`, `"+55 11 99999"`, `"+1234567"`}},
		{tipoCampoURL, cfg, `"https://nm.com.br/a"`, []string{`"ftp://nm.com.br"`, `"nm.com.br"`, `"https://"`}},
		{tipoCampoPessoas, cfg, `["` + opcao + `"]`, []string{`["` + opcao + `","` + outra + `"]`, `["x"]`}},
		{tipoCampoPessoas, varias, `["` + opcao + `","` + outra + `"]`, []string{`["` + opcao + `","` + opcao + `"]`}},
		{tipoCampoArquivos, cfg, `["` + opcao + `"]`, []string{`"` + opcao + `"`, idsJSON(21)}},
		{tipoCampoAvaliacao, cfg, `3`, []string{`4`, `-1`, `2.5`}},
		{tipoCampoProgresso, cfg, `100`, []string{`101`, `-1`, `"50"`}},
		{tipoCampoLocal, cfg, `{"endereco":"Rua A, 10","lat":-23.5,"lng":-46.6}`,
			[]string{`{"endereco":""}`, `{"lat":1}`, `{"endereco":"x","lat":91}`, `{"endereco":"x","rua":"y"}`}},
		{tipoCampoRelacao, cfg, `["` + opcao + `"]`, []string{idsJSON(51), `[1]`}},
	}
	for _, c := range casos {
		conferir := conferidores[c.tipo]
		if _, ok := conferir(c.cfg, []byte(c.valido)); !ok {
			t.Errorf("%s: o válido %.60s foi recusado", c.tipo, c.valido)
		}
		for _, inv := range c.invalido {
			if _, ok := conferir(c.cfg, []byte(inv)); ok {
				t.Errorf("%s: o inválido %.60s passou", c.tipo, inv)
			}
		}
	}
}

func idsJSON(n int) string {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf(`"0190a0b0-0000-7000-8000-%012x"`, i+1)
	}
	return "[" + strings.Join(ids, ",") + "]"
}

func TestListaVaziaLimpaECalculadoNaoAceitaValor(t *testing.T) {
	if v, ok := conferidores[tipoCampoEtiquetas](ConfigCampo{}, []byte(`[]`)); !ok || v != nil {
		t.Fatalf("etiquetas vazias devem limpar: %v %v", v, ok)
	}
	for _, c := range []CampoPersonalizado{
		{Tipo: tipoCampoFormula}, {Tipo: tipoCampoVotacao}, {Tipo: tipoCampoProgresso, Config: ConfigCampo{Modo: "subtarefas"}},
	} {
		if !calculado(c) {
			t.Errorf("%s/%s deveria ser calculado", c.Tipo, c.Config.Modo)
		}
	}
	if calculado(CampoPersonalizado{Tipo: tipoCampoProgresso}) {
		t.Error("progresso sem modo é manual")
	}
	if !ehNulo([]byte(" null ")) || ehNulo([]byte(`0`)) {
		t.Error("null limpa; zero é valor")
	}
}

func TestProgressoAutomatico(t *testing.T) {
	tf := Tarefa{Subtarefas: ContagemSubtarefas{Total: 3, Fechadas: 1}, Checklist: ContagemChecklist{Total: 4, Feitos: 4}}
	if p := progressoAutomatico("subtarefas", tf); p == nil || *p != 33 {
		t.Fatalf("subtarefas 1 de 3 = %v, quero 33", p)
	}
	if p := progressoAutomatico("checklist", tf); p == nil || *p != 100 {
		t.Fatalf("checklist 4 de 4 = %v, quero 100", p)
	}
	if p := progressoAutomatico("checklist", Tarefa{}); p != nil {
		t.Fatalf("sem item = %v, quero sem valor", *p)
	}
}
