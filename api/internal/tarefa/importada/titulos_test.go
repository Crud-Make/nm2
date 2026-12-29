package importada

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// Spec 091, 2ª rodada: o título do cabeçalho é conferido com o da tarefa importada (o JSON do ClickUp); a formatação do
// Markdown não acusa, o título de outra tarefa acusa, a tarefa sem importação é contada, e só no escritório dela.
func TestConferirTitulos_ContraATarefaImportada(t *testing.T) {
	pool := testebanco.Pool(t)
	a, _ := importadateste.EscritorioDoAcervo(t, pool, map[string]string{"86adx58y4": "Pedir documentos", "86akgu78y": "Segunda tarefa"},
		[2]string{"[Tarefa 86adx58y4] **Pedir documentos** (86adx58y4)\nLista: Cliente\ncorpo", "86adx58y4"},
		[2]string{"[Tarefa 86adx58y4] **Pedir documentos** (86adx58y4)\nLista: Cliente\nparte 2", "86adx58y4"},
		[2]string{"[Tarefa 86akgu78y] Outra coisa\ncorpo", "86akgu78y"},
		[2]string{"[Tarefa x1y2z3w45] Sem importação\ncorpo", "x1y2z3w45"})
	b, _ := importadateste.EscritorioDoAcervo(t, pool, map[string]string{"86akgu78y": "Outra coisa"})
	c, ps, err := conferirTitulos(t.Context(), pool, a)
	if err != nil {
		t.Fatal(err)
	}
	if c != (conhecimento.ConferenciaDeTitulos{Conferidos: 2, Diferentes: 1, SemTarefaNoNM: 1}) || len(ps) != 1 {
		t.Fatalf("conferência = %+v, problemas = %+v", c, ps)
	}
	quero := conhecimento.ProblemaFragmento{Fonte: "Drive · espacos/12/006.md", Parte: 3, Tarefa: "86akgu78y",
		Tipo: conhecimento.ProblemaTituloDiferente, TituloEsperado: "Segunda tarefa", TituloNoTrecho: "Outra coisa"}
	if p := ps[0]; p.Fonte != quero.Fonte || p.Parte != quero.Parte || p.Tarefa != quero.Tarefa || p.Tipo != quero.Tipo ||
		p.TituloEsperado != quero.TituloEsperado || p.TituloNoTrecho != quero.TituloNoTrecho {
		t.Fatalf("problema = %+v", p)
	}
	if c, ps, err := conferirTitulos(t.Context(), pool, b); err != nil || c != (conhecimento.ConferenciaDeTitulos{}) || len(ps) != 0 {
		t.Fatalf("outro escritório: %+v %+v %v", c, ps, err)
	}
}

// O raio-X traz a tarefa do NM com o link da tela de tarefas e o titulo_diferente; sem importação, sem tarefaLigadaNoNM.
func TestRaioXDaTarefa_TarefaNoNMETitulo(t *testing.T) {
	pool := testebanco.Pool(t)
	a, ids := importadateste.EscritorioDoAcervo(t, pool, map[string]string{"86akgu78y": "Segunda tarefa"},
		[2]string{"[Tarefa 86akgu78y] Outra coisa\ncorpo", "86akgu78y"},
		[2]string{"[Tarefa x1y2z3w45] Sem importação\ncorpo", "x1y2z3w45"})
	base, err := conhecimento.New(pool, nil, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	x, err := RaioXDaTarefa(t.Context(), pool, base, a, "86akgu78y")
	if err != nil {
		t.Fatal(err)
	}
	if x.TarefaNoNM == nil || *x.TarefaNoNM != (tarefaLigadaNoNM{ID: ids["86akgu78y"], Titulo: "Segunda tarefa", Link: "/tarefas?aberto=" + ids["86akgu78y"]}) {
		t.Fatalf("tarefa no NM = %+v", x.TarefaNoNM)
	}
	if len(x.Problemas) != 1 || x.Problemas[0].Tipo != conhecimento.ProblemaTituloDiferente || x.Problemas[0].TituloNoTrecho != "Outra coisa" {
		t.Fatalf("problemas = %+v", x.Problemas)
	}
	solta, err := RaioXDaTarefa(t.Context(), pool, base, a, "x1y2z3w45")
	if err != nil || solta.TarefaNoNM != nil || len(solta.Trechos) != 1 || len(solta.Problemas) != 0 {
		t.Fatalf("tarefa sem importação = %+v %v", solta, err)
	}
	conferirRelatorioComTituloDiferente(t, pool, base, a)
}

// conferirRelatorioComTituloDiferente: a fonte passou limpa na conferência por fonte (só o aviso de refragmentar) e o
// título diferente a tira de fontesOk.
func conferirRelatorioComTituloDiferente(t *testing.T, pool *pgxpool.Pool, base *conhecimento.Servico, tenant pgtype.UUID) {
	t.Helper()
	v, err := Validar(t.Context(), pool, base, tenant, "")
	if err != nil {
		t.Fatal(err)
	}
	if v.FontesConferidas != 1 || len(v.Fontes) != 1 || v.Titulos.Diferentes != 1 || v.Titulos.SemTarefaNoNM != 1 || v.FontesOK != 0 ||
		v.Problemas[conhecimento.ProblemaTituloDiferente] != 1 || v.Fontes[0].Problemas[conhecimento.ProblemaTituloDiferente] != 1 ||
		len(v.Problemas) != 2 || v.Problemas[conhecimento.AvisoRefragmentar] != 1 {
		t.Fatalf("validação = %+v", v)
	}
}

func TestTituloComparavel_FormatacaoNaoAcusa(t *testing.T) {
	iguais := [][2]string{
		{"**Pedir documentos** (86adx58y4)", "Pedir documentos"},
		{"[Pedir documentos](https://app.clickup.com/t/86adx58y4)", "Pedir documentos"},
		{"Pedir documentos — **ID:** `86adx58y4`", "Pedir  documentos"},
		{"Pedir documentos [86adx58y4]", "pedir DOCUMENTOS"},
		{"Processo_123 *urgente*", "Processo_123 *urgente*"},
		{strings.Repeat("a", 200), strings.Repeat("a", 230)}, // cabeçalho cortado em 200 caracteres
	}
	for _, c := range iguais {
		if !mesmoTitulo(c[0], c[1], "86adx58y4") {
			t.Errorf("%q x %q: acusou diferença", c[0], c[1])
		}
	}
	for _, c := range [][2]string{{"Outra coisa", "Segunda tarefa"}, {"Pedir documentos 86akgu78y", "Pedir documentos"}} {
		if mesmoTitulo(c[0], c[1], "86adx58y4") {
			t.Errorf("%q x %q: não acusou", c[0], c[1])
		}
	}
	if got := tituloComparavel("Revisão (17tkhj545cb) — ID: 17tkhj545cb", "17tkhj545cb"); got != "revisão" {
		t.Errorf("tituloComparavel = %q", got)
	}
}
