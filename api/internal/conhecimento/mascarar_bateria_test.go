package conhecimento

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// moldes são os lugares em que a mesma anotação chega à base: export em JSON, página, tabela, conversa colada.
var moldes = map[string]func(string) string{
	"json":        func(s string) string { return `{"texto":` + emJSON(s) + `,"autor":"Ana"}` },
	"json dentro": func(s string) string { return `{"cru":` + emJSON(`{"texto":`+emJSON(s)+`}`) + `,"autor":"Ana"}` },
	"html":        func(s string) string { return "<p>" + strings.ReplaceAll(s, "\n", "<br/>") + "</p>" },
	"célula":      func(s string) string { return "| Ana | " + strings.ReplaceAll(s, "\n", " ") + " | ok |" },
	"citação":     func(s string) string { return "> " + strings.ReplaceAll(s, "\n", "\n> ") },
	"negrito":     func(s string) string { return "**" + s + "**" },
	"parênteses":  func(s string) string { return "(" + s + ")" },
	"comentário":  func(s string) string { return "```text\n" + s + "\n```\n\nComentário · 01/02/2026 10:00 · Ana" },
	"windows":     func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") + "\r\nfim" },
	"colado":      func(s string) string { return strings.ReplaceAll(s, " ", "\u00a0") },
	"tabulado":    func(s string) string { return strings.ReplaceAll(s, " ", "\t") },
	"maiúsculas":  strings.ToUpper,
}

func emJSON(s string) string {
	b, _ := json.Marshal(s) // texto sempre vira JSON
	return string(b)
}

// bateriaDaMascara são textos inventados no jeito em que o escritório anota: os que têm senha e os que só parecem ter.
type bateriaDaMascara struct {
	ComSenha []struct {
		Texto      string
		Some, Fica []string
	}
	SemSenha []string
}

func lerBateria(t *testing.T) bateriaDaMascara { return lerTextos(t, "testdata/mascara.json") }

// lerTudo junta os textos escritos às cegas, por quem não viu a regra, como o escritório anotaria num dia comum.
func lerTudo(t *testing.T) bateriaDaMascara {
	b, cegas := lerBateria(t), lerTextos(t, "testdata/mascara_as_cegas.json")
	return bateriaDaMascara{ComSenha: append(b.ComSenha, cegas.ComSenha...), SemSenha: append(b.SemSenha, cegas.SemSenha...)}
}

func lerTextos(t *testing.T, arquivo string) bateriaDaMascara {
	t.Helper()
	bruto, err := os.ReadFile(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	var b bateriaDaMascara
	if err := json.Unmarshal(bruto, &b); err != nil {
		t.Fatal(err)
	}
	return b
}

// Spec 115, item 18: a senha some em qualquer jeito de anotar, e o resto do texto fica.
func TestMascaraBateria_ComSenha(t *testing.T) {
	for _, c := range lerTudo(t).ComSenha {
		got := MascararCredenciais(c.Texto)
		for _, v := range c.Some {
			if strings.Contains(got, v) {
				t.Errorf("sobrou %q em %q", v, got)
			}
		}
		for _, v := range c.Fica {
			if !strings.Contains(got, v) {
				t.Errorf("sumiu %q: %q virou %q", v, c.Texto, got)
			}
		}
		if MascararCredenciais(got) != got || TemCredencial(got) {
			t.Errorf("máscara não idempotente em %q: %q", got, MascararCredenciais(got))
		}
	}
}

// Spec 115, item 18: texto sem senha não perde uma letra, mesmo falando de senha ou com palavra parecida.
func TestMascaraBateria_SemSenha(t *testing.T) {
	for _, texto := range lerTudo(t).SemSenha {
		if got := MascararCredenciais(texto); got != texto {
			t.Errorf("mudou %q para %q", texto, got)
		}
	}
}

// Spec 115, item 18a: a senha some, e o texto sem senha não muda, em qualquer lugar em que a anotação chegue.
func TestMascaraBateria_EmCadaMolde(t *testing.T) {
	for nome, molde := range moldes {
		emCadaMolde(t, nome, molde, lerBateria(t))
		if nome != "maiúsculas" { // sem rótulo, a senha toda em maiúscula é igual a um código qualquer
			emCadaMolde(t, nome, molde, lerTextos(t, "testdata/mascara_as_cegas.json"))
		}
	}
}

func emCadaMolde(t *testing.T, nome string, molde func(string) string, b bateriaDaMascara) {
	for _, c := range b.ComSenha {
		if !cabe(nome, c.Texto) {
			continue
		}
		got := MascararCredenciais(molde(c.Texto))
		for _, v := range c.Some {
			if strings.Contains(strings.ToUpper(got), strings.ToUpper(v)) {
				t.Errorf("%s: sobrou %q em %q", nome, v, got)
			}
		}
		if strings.HasPrefix(nome, "json") && !strings.HasSuffix(got, `,"autor":"Ana"}`) {
			t.Errorf("%s: levou o campo seguinte: %q", nome, got)
		}
	}
	for _, texto := range b.SemSenha {
		if x := molde(texto); cabe(nome, texto) && MascararCredenciais(x) != x {
			t.Errorf("%s: mudou %q para %q", nome, x, MascararCredenciais(x))
		}
	}
}

// cabe deixa de fora o molde que desmancha o texto: a tabela sem as linhas dela, a conversa numa linha só, o JSON em maiúscula.
func cabe(molde, texto string) bool {
	linhas, tabela := strings.Contains(texto, "\n"), strings.ContainsAny(texto, ";\t|{") || strings.Contains(texto, `","`)
	switch molde {
	case "célula", "tabulado":
		return !linhas
	case "html", "citação", "negrito", "parênteses":
		return !linhas || !tabela
	case "maiúsculas":
		return !strings.HasPrefix(texto, "{")
	}
	return true
}

// Spec 115, item 18a: a linha de cima não esconde a senha da de baixo ("Senha GOV" vazia seguida de outra anotação) nem
// faz a palavra comum da de baixo passar por senha.
func TestMascaraBateria_LinhasVizinhas(t *testing.T) {
	b := lerBateria(t)
	for _, cima := range b.SemSenha {
		for _, c := range b.ComSenha {
			got := MascararCredenciais(cima + "\n" + c.Texto)
			for _, v := range c.Some {
				if strings.Contains(got, v) {
					t.Errorf("sobrou %q em %q", v, got)
				}
			}
		}
		for _, baixo := range b.SemSenha {
			if x := cima + "\n" + baixo; MascararCredenciais(x) != x {
				t.Errorf("mudou %q para %q", x, MascararCredenciais(x))
			}
		}
	}
}
