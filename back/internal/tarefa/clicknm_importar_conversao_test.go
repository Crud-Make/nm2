package tarefa

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup"
)

// Spec 055-K: conversões da tarefa do ClickUp (descrição, prioridade, estimativa, valores, dependência, comentário).

func TestDescricaoDoMarkdown(t *testing.T) {
	md := "## Petição\n\nRedigir a petição\ninicial.\n\n- juntar procuração\n* calcular custas\n1. protocolar\n> nota\n\n```\nart. 319 CPC\n```\n"
	d, cortada := descricaoDoMarkdown(md)
	if cortada || d == nil {
		t.Fatalf("descrição: %+v cortada %v", d, cortada)
	}
	quer := []BlocoDescricao{
		{"b1", "titulo", "Petição"}, {"b2", "paragrafo", "Redigir a petição\ninicial."}, {"b3", "lista", "juntar procuração"},
		{"b4", "lista", "calcular custas"}, {"b5", "lista_numerada", "protocolar"}, {"b6", "citacao", "nota"},
		{"b7", "codigo", "art. 319 CPC"},
	}
	if len(d.Blocos) != len(quer) {
		t.Fatalf("blocos: %+v", d.Blocos)
	}
	for i, b := range quer {
		if d.Blocos[i] != b {
			t.Errorf("bloco %d: %+v, quer %+v", i, d.Blocos[i], b)
		}
	}
	if _, titulo := d.valida(); titulo != "" {
		t.Fatalf("a descrição convertida não passa na 055-B: %s", titulo)
	}
	if v, _ := descricaoDoMarkdown("  \n\n"); v != nil {
		t.Fatalf("markdown vazio virou %+v", v)
	}
}

func TestDescricaoDoMarkdownCortaNosLimites(t *testing.T) {
	d, cortada := descricaoDoMarkdown(strings.Repeat("a", maxTextoBloco+5))
	if !cortada || len([]rune(d.Blocos[0].Texto)) != maxTextoBloco {
		t.Fatalf("bloco grande não cortou: %v", cortada)
	}
	d, cortada = descricaoDoMarkdown(strings.Repeat("- item\n", maxBlocos+3))
	if !cortada || len(d.Blocos) != maxBlocos {
		t.Fatalf("blocos demais: %d, cortada %v", len(d.Blocos), cortada)
	}
	if _, titulo := d.valida(); titulo != "" {
		t.Fatalf("cortada não passa na 055-B: %s", titulo)
	}
}

func TestConversoesDaTarefa(t *testing.T) {
	for clickUp, nm := range map[string]string{"urgent": "urgente", "high": "alta", "normal": "media", "low": "baixa"} {
		if p := prioridadeDoClickUp(&clickup.Prioridade{Nome: clickUp}); p != nm {
			t.Errorf("prioridade %s = %s", clickUp, p)
		}
	}
	if prioridadeDoClickUp(nil) != "media" {
		t.Error("sem prioridade")
	}
	ms := clickup.Numero(5400000)
	if e := estimativaDoClickUp(&ms); e.Int32 != 90 || !e.Valid {
		t.Errorf("estimativa: %+v", e)
	}
	prazo, inicio := clickup.Numero(1731000000000), clickup.Numero(1732000000000)
	tr := clickup.Tarefa{Prazo: &prazo, Inicio: &inicio}
	if i, p := datasDoClickUp(tr); i.Valid || !p.Valid {
		t.Errorf("início depois do prazo devia sair: %+v %+v", i, p)
	}
	if h := prazoComHoraDoClickUp(tr); !h.Valid || h.Bool {
		t.Errorf("due_date_time nulo = sem hora: %+v", h)
	}
	espera, esperaPor, _ := esperaDaDependencia(clickup.Dependencia{TarefaID: "t1", DependeDe: "t2", Tipo: clickup.DependenciaBloqueia})
	if espera != "t2" || esperaPor != "t1" {
		t.Errorf("bloqueia: %s espera %s", espera, esperaPor)
	}
	c := clickup.Comentario{Texto: "Ótimo\n", Autor: clickup.Usuario{Nome: "Carla Externa"}}
	if s := textoDoComentario(c, false); s != "(do ClickUp: Carla Externa) Ótimo" {
		t.Errorf("sem par: %q", s)
	}
}

func TestValorDoClickUp(t *testing.T) {
	opcao := pgtype.UUID{Bytes: [16]byte{9}, Valid: true}
	bruno := pgtype.UUID{Bytes: [16]byte{2}, Valid: true}
	ids := idsImportados{opcoes: map[string]string{"op-1": opcao.String(), "lb-1": "lb-nm"},
		equipe: map[string]pgtype.UUID{"bruno@escritorio.test": bruno}}
	casos := []struct{ tipo, config, valor, quer string }{
		{"currency", `{}`, `"15000.5"`, `1500050`},
		{"drop_down", `{"options":[{"id":"op-1","orderindex":0}]}`, `0`, `"` + opcao.String() + `"`},
		{"labels", `{}`, `["lb-1"]`, `["lb-nm"]`},
		{"checkbox", `{}`, `"true"`, `true`},
		{"date", `{}`, `"1732000000000"`, `{"data":"2024-11-19T07:06:40Z","comHora":true}`},
		{"users", `{}`, `[{"email":"Bruno@escritorio.test"},{"email":"carla@fora.test"}]`, `["` + bruno.String() + `"]`},
		{"manual_progress", `{}`, `{"percent_complete":40}`, `40`},
		{"phone", `{}`, `"+55 11 98888-7777"`, `"+5511988887777"`},
		{"tasks", `{}`, `[{"id":"t3"}]`, ``},
	}
	for _, c := range casos {
		var cp clickup.Campo
		bruto := `{"id":"x","type":"` + c.tipo + `","type_config":` + c.config + `,"value":` + c.valor + `}`
		if err := json.Unmarshal([]byte(bruto), &cp); err != nil {
			t.Fatal(err)
		}
		v, ok := valorDoClickUp(cp, ids)
		if !ok || string(v) != c.quer {
			t.Errorf("%s: %s (%v), quer %s", c.tipo, v, ok, c.quer)
		}
	}
}
