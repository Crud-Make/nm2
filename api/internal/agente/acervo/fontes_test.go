package acervo

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

func TestComFontes(t *testing.T) {
	drive := Trecho{Fonte: "Drive · ClickUp/Espaço/a.md", Nota: 0.9, Caminho: "ClickUp/Espaço/a.md",
		Link: "https://drive.google.com/file/d/X1/view"}
	lei := Trecho{Fonte: "Legislação oficial", Nota: 0.5}
	casos := []struct {
		nome, texto, quer string
		trechos           []Trecho
	}{
		{"sem trecho fica igual", "resposta", "resposta", nil},
		{"ordem por nota, caminho e link", "resposta", "resposta\n\n**Fontes consultadas**\n- ClickUp/Espaço/a.md — " +
			"https://drive.google.com/file/d/X1/view\n- Legislação oficial", []Trecho{lei, drive}},
		{"sem duplicar", "resposta", "resposta\n\n**Fontes consultadas**\n- b.pdf",
			[]Trecho{{Fonte: "b.pdf", Nota: 0.4}, {Fonte: "b.pdf", Nota: 0.8}}},
		{"tira o bloco do modelo", "resposta\n\n**Fontes:**\n- inventada.pdf\n- outra.pdf\n",
			"resposta\n\n**Fontes consultadas**\n- b.pdf", []Trecho{{Fonte: "b.pdf"}}},
		{"fonte no meio fica", "Fontes do direito são muitas.\nE mais isto.",
			"Fontes do direito são muitas.\nE mais isto.\n\n**Fontes consultadas**\n- b.pdf", []Trecho{{Fonte: "b.pdf"}}},
	}
	for _, c := range casos {
		if got := comFontes(c.texto, c.trechos); got != c.quer {
			t.Errorf("%s:\n got %q\nquer %q", c.nome, got, c.quer)
		}
	}
}

func TestComFontesNoMaximoCinco(t *testing.T) {
	var ts []Trecho
	for _, n := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		ts = append(ts, Trecho{Fonte: n + ".md"})
	}
	got := comFontes("r", ts)
	if n := strings.Count(got, "\n- "); n != maxFontes || strings.Contains(got, "f.md") {
		t.Fatalf("fontes=%d texto=%q", n, got)
	}
}

// O rodapé sai do que o registro mostra que voltou: a prévia é gravada como consultar_acervo com as fontes, e a
// fonte que o modelo inventou no próprio bloco some.
func TestRodapeVemDasConsultasRegistradas(t *testing.T) {
	var mu sync.Mutex
	var regs []equipe.Registro
	ctx := equipe.ComRegistro(context.Background(), func(_ context.Context, r equipe.Registro) {
		mu.Lock()
		defer mu.Unlock()
		regs = append(regs, r)
	})
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) {
		return []Trecho{{Conteudo: "INSS", Fonte: "a.pdf", Nota: 0.7}}, nil
	}
	m := modeloFixo{texto: "Pelo acervo: INSS.\n\nFontes:\n- inventada.pdf"}
	r, err := New(buscar, m).ResponderEquipe(ctx, equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "inss"}}})
	if err != nil || r.Texto != "Pelo acervo: INSS.\n\n**Fontes consultadas**\n- a.pdf" {
		t.Fatalf("texto=%q err=%v", r.Texto, err)
	}
	if len(regs) != 1 || regs[0].Ferramenta != ConsultarAcervo.Nome || regs[0].Resultado != equipe.ResultadoOk ||
		regs[0].Itens != 1 || len(regs[0].Fontes) != 1 || regs[0].Fontes[0] != "a.pdf" {
		t.Fatalf("registros=%+v", regs)
	}
}

func TestSemAcervoSemRodape(t *testing.T) {
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) { return nil, nil }
	r, err := New(buscar, modeloFixo{texto: "Inventei.\n\nFontes:\n- x.pdf"}).ResponderEquipe(context.Background(),
		equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "x"}}})
	if err != nil || r.Texto != SemAcervo {
		t.Fatalf("texto=%q err=%v", r.Texto, err)
	}
}

type modeloFixo struct{ texto string }

func (m modeloFixo) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	return ia.Resposta{Texto: m.texto}, nil
}

func TestTarefaDe(t *testing.T) {
	casos := map[string]string{
		"[Tarefa 86adx58y4] Recurso do cliente\nComentário": "86adx58y4",
		"texto com [Tarefa 86adx58y4] no meio":              "",
		"[Tarefa NM-123] id customizado":                    "NM-123", // marcador do export aceita [A-Za-z0-9_-] (controladoria/clickup_ler.go:21)
		"sem cabeçalho":                                     "",
	}
	for conteudo, quer := range casos {
		if got := tarefaDe(conteudo); got != quer {
			t.Errorf("%q: %q, quer %q", conteudo, got, quer)
		}
	}
}

// Spec 091, item 5: o rodapé traz o ID da tarefa de cada trecho que voltou, uma linha por tarefa do mesmo arquivo,
// e nada do que não voltou.
func TestRodapeComTarefaSoDoQueVoltou(t *testing.T) {
	link := "https://drive.google.com/file/d/X1/view"
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) {
		return []Trecho{
			{Conteudo: "[Tarefa 86adx58y4] Recurso\nprazo", Fonte: "Drive · 006.md", Caminho: "espacos/12/006.md", Link: link, Nota: 1},
			{Conteudo: "[Tarefa 86akgu78y] Perícia\nlaudo", Fonte: "Drive · 006.md", Caminho: "espacos/12/006.md", Link: link, Nota: 0.5},
		}, nil
	}
	r, err := New(buscar, modeloFixo{texto: "Resposta.\n\nFontes:\n- espacos/99/inventada.md"}).ResponderEquipe(context.Background(),
		equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "o que houve na 86adx58y4?"}}})
	quer := "Resposta.\n\n**Fontes consultadas**\n- espacos/12/006.md · tarefa 86adx58y4 ([abrir no ClickUp](https://app.clickup.com/t/86adx58y4)) — " + link +
		"\n- espacos/12/006.md · tarefa 86akgu78y ([abrir no ClickUp](https://app.clickup.com/t/86akgu78y)) — " + link
	if err != nil || r.Texto != quer {
		t.Fatalf("texto=%q err=%v", r.Texto, err)
	}
}

func TestRodapeLevaLinkDaTarefaNoNM(t *testing.T) {
	ts := []Trecho{{Conteudo: "[Tarefa 86adx58y4] Audiência", Nota: 0.9, Fonte: "Drive · espacos/12/006.md",
		Tarefa: "86adx58y4", LinkTarefa: "/tarefas?aberto=abc"}}
	got := comFontes("Resposta.", ts)
	if !strings.Contains(got, "tarefa 86adx58y4 ([abrir no NM](/tarefas?aberto=abc))") {
		t.Fatalf("rodapé sem link da tarefa: %q", got)
	}
}

func TestPrepararLinkDoClickUp(t *testing.T) {
	ts := preparar([]Trecho{{Conteudo: "[Tarefa 86adx58y4] Audiência\ntexto", Fonte: "a.md"}, {Conteudo: "[Tarefa NM-12] x", Fonte: "b.md"}})
	if ts[0].LinkClickUp != "https://app.clickup.com/t/86adx58y4" || ts[1].LinkClickUp != "" {
		t.Fatalf("links = %q, %q", ts[0].LinkClickUp, ts[1].LinkClickUp)
	}
	if r := comFontes("ok", ts); !strings.Contains(r, "(https://app.clickup.com/t/86adx58y4)") {
		t.Fatalf("rodapé sem o link do ClickUp: %s", r)
	}
}
