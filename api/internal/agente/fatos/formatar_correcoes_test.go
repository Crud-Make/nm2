package fatos

import (
	"strings"
	"testing"
)

// Correções do P2 (replay das rodadas 2 e 3): campos do fallback, cabeçalho sem ID, grupos especiais, reconciliação,
// rodapé e aviso.

func TestFallbackSemCamposMostraOsCamposPresentes(t *testing.T) {
	cs := map[string]Campo{
		"status":       {Estado: EstadoPreenchido, Texto: ptr("aguardando perícia")},
		"responsaveis": {Estado: EstadoPreenchido, Lista: []string{"Ana Souza"}},
		"prioridade":   {Estado: EstadoNulo},
		"causa":        {Estado: EstadoNaoRetornado},
		"comarca":      {Estado: EstadoInexistente},
	}
	if got := camposPresentes([]Item{item("c01", nil, cs)}, vocabTarefas()); strings.Join(got, ",") != "responsaveis,status" {
		t.Fatalf("ordem ou filtro errados: %v", got)
	}
	fs := Formatar(evItem(item("c01", nil, cs)), nil, vocabTarefas(), "a")
	texto := juntarTextos(fs)
	for _, p := range []string{"Ana Souza", "aguardando perícia"} {
		if !strings.Contains(texto, p) {
			t.Errorf("faltou %q:\n%s", p, texto)
		}
	}
	if strings.Contains(texto, "comarca") || strings.Contains(texto, "causa") || strings.Contains(texto, PrefixoSemInformacao) {
		t.Errorf("campo não trazido ou ausência não pedida entrou:\n%s", texto)
	}
	e := evItem(item("c01", nil, cs))
	e.Itens = append(e.Itens, item("c02", nil, map[string]Campo{"status": preenchido("concluída")}))
	e.Filtros = []Filtro{{Dimensao: "ids", Valores: []string{"c01", "c02"}}}
	linhas := strings.Split(um0(t, Formatar(e, nil, vocabTarefas(), "a")), "\n")
	if strings.Contains(linhas[0], "c01") || !strings.Contains(linhas[1], "c01") || !strings.Contains(linhas[1], "Ana Souza") {
		t.Errorf("o cabeçalho repetiu o ID ou a linha perdeu o campo:\n%s", strings.Join(linhas, "\n"))
	}
	e.Filtros = []Filtro{{Dimensao: "ids", Valores: []string{"c01", "c99"}}}
	if l := strings.Split(um0(t, Formatar(e, nil, vocabTarefas(), "a")), "\n")[0]; !strings.Contains(l, "c99") {
		t.Errorf("filtro com ID fora dos itens sumiu do cabeçalho: %q", l)
	}
}

func TestGrupoEspecialUsaORotuloDoDominio(t *testing.T) {
	g := Grupo{Rotulo: "(nulo)", Total: 2, Especial: EstadoNulo}
	if r := rotuloGrupo(g, termo{Nome: Nome{Singular: "prazo"}}); r != "(nulo)" {
		t.Errorf("veio %q", r)
	}
	g.Rotulo = ""
	if r := rotuloGrupo(g, termo{Nome: Nome{Singular: "prazo"}}); r != "sem prazo (campo nulo)" {
		t.Errorf("sem rótulo, o nome pelo estado: %q", r)
	}
}

func TestReconciliacaoCadaClasseNaLinha(t *testing.T) {
	e := Evidencia{N: 1, Tipo: TipoReconcilia, Base: "historico", Grupos: []Grupo{
		{Rotulo: "em_todos", Total: 1}, {Rotulo: "so_historico", Total: 11}, {Rotulo: "metadado_divergente", Total: 0}}}
	texto := um0(t, Formatar(e, nil, vocabTarefas(), "a"))
	for _, l := range []string{"- em_todos: 1", "- so_historico: 11", "- metadado_divergente: 0"} {
		if !strings.Contains(texto, l+"\n") && !strings.HasSuffix(texto, l) {
			t.Errorf("faltou %q:\n%s", l, texto)
		}
	}
	e.Grupos = nil
	if fs := Formatar(e, nil, vocabTarefas(), "a"); len(fs) != 0 {
		t.Errorf("reconciliação sem resumo não vira fato: %+v", fs)
	}
}

func TestRodapeComNomeCurtoEAvisoComFonte(t *testing.T) {
	o := Opcoes{Formatar: func(e Evidencia, c []string) []Fato { return Formatar(e, c, vocabTarefas(), "a") }}
	e := Evidencia{N: 2, Tipo: TipoContagem, Ferramenta: "contar_registros", Base: "atual", Total: ptr(1),
		Avisos: []string{"base atual: não reproduzível com o tempo"}, Fotografia: &Fotografia{Sha256: "abcdef0123456789"}}
	got, _ := Compor([]Evidencia{e}, nil, vocabTarefas(), o)
	if !strings.Contains(got, "\n[2] contar_registros · base atual · ") {
		t.Errorf("rodapé sem o nome curto da base:\n%s", got)
	}
	if !strings.Contains(got, "\nBase atual: não reproduzível com o tempo [2].\n") {
		t.Errorf("aviso sem o [n] da evidência:\n%s", got)
	}
	if strings.Contains(got, "abcdef") {
		t.Errorf("sha para quem não é admin:\n%s", got)
	}
	o.Admin = true
	if got, _ = Compor([]Evidencia{e}, nil, vocabTarefas(), o); !strings.Contains(got, "fotografia abcdef012345") {
		t.Errorf("admin vê o sha:\n%s", got)
	}
}

func um0(t *testing.T, fs []Fato) string {
	t.Helper()
	return um(t, fs).Texto
}

func juntarTextos(fs []Fato) string {
	var ts []string
	for _, f := range fs {
		ts = append(ts, f.Texto)
	}
	return strings.Join(ts, "\n")
}

func TestListaFiltradaDeUmItemMantemOTotal(t *testing.T) {
	um := 1
	item := Item{ID: "c10", Campos: map[string]Campo{"status": preenchido("concluída")}}
	base := Evidencia{N: 1, Tipo: TipoLista, Base: "historico", Total: &um, Itens: []Item{item}}
	filtrada := base
	filtrada.Filtros = []Filtro{{Dimensao: "lista", Valores: []string{"Trabalhista"}}}
	if txt := textoDosFatos(Formatar(filtrada, []string{"status"}, vocabTarefas(), "s")); !strings.Contains(txt, "Total: 1") {
		t.Fatalf("lista filtrada de um item perdeu o total:\n%s", txt)
	}
	porID := base
	porID.Filtros = []Filtro{{Dimensao: "ids", Valores: []string{"c10"}}}
	if txt := textoDosFatos(Formatar(porID, []string{"status"}, vocabTarefas(), "s")); strings.Contains(txt, "Total:") {
		t.Fatalf("pedido pelo ID saiu como lista:\n%s", txt)
	}
}

func textoDosFatos(fs []Fato) string {
	var b strings.Builder
	for _, f := range fs {
		b.WriteString(f.Texto + "\n")
	}
	return b.String()
}
