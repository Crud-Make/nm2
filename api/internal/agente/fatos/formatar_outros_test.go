package fatos

import (
	"strings"
	"testing"
)

func TestRecusaUsaAFraseDoDominio(t *testing.T) {
	frase := "Sem permissão: a base atual só pode ser consultada por administradores."
	e := Evidencia{N: 2, Tipo: TipoContagem, Base: "atual", Total: ptr(1),
		Recusa: &Recusa{Classe: RecusaSemPermissao, Escopo: "base atual", Frase: frase}}
	f := um(t, Formatar(e, nil, vocabTarefas(), "a"))
	if f.Texto != frase || f.Tipo != FatoRecusa || f.Fonte != 2 {
		t.Fatalf("veio %+v", f)
	}
	e.Recusa = &Recusa{Classe: RecusaFalhaTecnica}
	if f := um(t, Formatar(e, nil, vocabTarefas(), "a")); strings.ContainsAny(f.Texto, "0123456789") {
		t.Fatalf("recusa com número: %q", f.Texto)
	}
}

func TestValoresSoNomesR3n31(t *testing.T) {
	e := Evidencia{N: 1, Tipo: TipoValores, Base: "historico",
		Valores: []Dimensao{{Nome: "status", Valores: []string{"concluída", "em andamento"}}, {Nome: "lista"}}}
	f := um(t, Formatar(e, nil, vocabTarefas(), primeiraForma(t, FatoValores, 2)))
	if f.Texto != "Na fotografia histórica, nas tarefas que você pode ver, os status são: concluída e em andamento." {
		t.Fatalf("veio %q", f.Texto)
	}
	if n := len(todasAsFormas(t, e, nil, vocabTarefas())); n != 2 {
		t.Errorf("esperava 2 formas, veio %d", n)
	}
	e.Valores = []Dimensao{{Nome: "fase", Valores: []string{"recursal"}}}
	e.Base = "acervo"
	formas := todasAsFormas(t, e, nil, vocabProcessos())
	quer := map[string]bool{
		"No acervo processual, nos processos que você pode ver, a única fase é recursal.":   true,
		"Nos processos que você pode ver no acervo processual, só aparece a fase recursal.": true,
	}
	for f := range formas {
		if !quer[f] {
			t.Errorf("valor único: %q", f)
		}
	}
}

func TestAmbiguidadeExemplo9(t *testing.T) {
	e := Evidencia{N: 1, Tipo: TipoAmbiguidade, Base: "historico",
		Filtros:    []Filtro{{Dimensao: "lista", Valores: []string{"Benefício"}}},
		Candidatos: []string{"Benefício Assistencial", "Benefício Previdenciário"}}
	f := um(t, Formatar(e, nil, vocabTarefas(), primeiraForma(t, FatoAmbiguidade, 2)))
	if f.Texto != "Encontrei mais de uma lista com esse nome: Benefício Assistencial e Benefício Previdenciário. Qual delas você quer?" {
		t.Fatalf("veio %q", f.Texto)
	}
	e = Evidencia{N: 1, Tipo: TipoAmbiguidade, Candidatos: []string{"A", "B"}}
	if f := um(t, Formatar(e, nil, vocabProcessos(), "a")); !strings.Contains(f.Texto, "Qual delas você quer?") {
		t.Fatalf("sem dimensão: %q", f.Texto)
	}
	if fs := Formatar(Evidencia{Tipo: TipoAmbiguidade}, nil, vocabTarefas(), "a"); len(fs) != 0 {
		t.Fatalf("ambiguidade sem candidato escreveu %+v", fs)
	}
}
