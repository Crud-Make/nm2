package clickup_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

const (
	valorFicticio = "Ficticia-123"
	fora          = conhecimento.CredencialRemovida
)

// leitor é o que o importador lê com texto, com e sem a máscara.
type leitor interface {
	Tarefas(ctx context.Context, listaID string, pagina int, mudadasDesde time.Time) ([]clickup.Tarefa, bool, error)
	Tarefa(ctx context.Context, id string) (clickup.Tarefa, error)
	Comentarios(ctx context.Context, tarefaID string) ([]clickup.Comentario, error)
	Respostas(ctx context.Context, comentarioID string) ([]clickup.Comentario, error)
	PaginasDoDoc(ctx context.Context, workspaceID, docID string) ([]clickup.PaginaDoc, error)
	Meta(ctx context.Context, metaID string) (clickup.Meta, error)
	Listas(ctx context.Context, pastaID string) ([]clickup.Lista, error)
}

func mascarado(t *testing.T, s *clickupteste.Servidor) *clickup.Mascarado {
	t.Helper()
	m, err := clickup.NovoMascarado(s.Cliente(clickupteste.Token), conhecimento.MascararCredenciais)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestNovoMascaradoRecusaQuemNaoTiraNada(t *testing.T) {
	c := clickupteste.Novo(t).Cliente(clickupteste.Token)
	for nome, m := range map[string]clickup.Mascara{"nil": nil, "identidade": func(s string) string { return s }} {
		if _, err := clickup.NovoMascarado(c, m); !errors.Is(err, clickup.ErrSemMascara) {
			t.Errorf("%s: erro = %v, quer ErrSemMascara", nome, err)
		}
	}
}

// Sem senha no ClickUp, a leitura com a máscara é a mesma: ids, endereços, e-mails, datas, opções e textos.
func TestMascaradoNaoMudaOQueNaoTemSenha(t *testing.T) {
	s := clickupteste.Novo(t)
	c, m, ctx := s.Cliente(clickupteste.Token), mascarado(t, s), t.Context()
	for nome, ler := range map[string]func(l leitor) (any, error){
		"tarefas": func(l leitor) (any, error) {
			ts, _, err := l.Tarefas(ctx, clickupteste.ListaID, 0, time.Time{})
			return ts, err
		},
		"tarefa":      func(l leitor) (any, error) { return l.Tarefa(ctx, "t1") },
		"comentários": func(l leitor) (any, error) { return l.Comentarios(ctx, "t1") },
		"respostas":   func(l leitor) (any, error) { return l.Respostas(ctx, "c1") },
		"páginas":     func(l leitor) (any, error) { return l.PaginasDoDoc(ctx, clickupteste.WorkspaceID, "d1-100") },
		"meta":        func(l leitor) (any, error) { return l.Meta(ctx, "g1") },
		"listas":      func(l leitor) (any, error) { return l.Listas(ctx, clickupteste.PastaID) },
	} {
		cru, err := ler(c)
		if err != nil {
			t.Fatal(nome, err)
		}
		limpo, err := ler(m)
		if err != nil {
			t.Fatal(nome, err)
		}
		if a, b := emJSON(t, cru), emJSON(t, limpo); a != b {
			t.Errorf("%s mudou:\n%s\n%s", nome, a, b)
		}
	}
}

func emJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A senha partida entre dois trechos do comentário só aparece no texto junto.
func TestMascaradoSenhaPartidaEntreTrechos(t *testing.T) {
	s := clickupteste.Novo(t)
	s.Trocar("comments_t1.json", `{"text":"Cliente mandou a procuração "},{"text":"hoje","attributes":{"bold":true}}`,
		`{"text":"Portal, senha: "},{"text":"Ficticia-123","attributes":{"bold":true}},{"text":" desde ontem"}`)
	cs, err := mascarado(t, s).Comentarios(t.Context(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	var trechos []string
	for _, tr := range cs[0].Trechos {
		trechos = append(trechos, tr.Texto)
	}
	if quer := []string{"Portal, senha: " + fora + " desde ontem\n"}; !cs[0].TinhaCredencial || !slices.Equal(trechos, quer) {
		t.Fatalf("trechos = %q, tinha %v; quer %q", trechos, cs[0].TinhaCredencial, quer)
	}
}

// Num campo chamado "Senha do PJe" o valor não traz rótulo: sai inteiro. O número do processo e a opção escolhida ficam.
func TestMascaradoCampoComNomeDeSenha(t *testing.T) {
	s := clickupteste.Novo(t)
	s.Trocar("tasks_9101_0.json", `"name":"Nº do processo"`, `"name":"Senha do PJe"`)
	s.Trocar("tasks_9101_0.json", `"value":"0001234-56.2026.8.26.0100"`, `"value":"Ficticia-123 com espaço"`)
	m := mascarado(t, s)
	ts, _, err := m.Tarefas(t.Context(), clickupteste.ListaID, 0, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(ts[0].Campos, func(c clickup.Campo) bool { return c.ID == "cf-texto" })
	if v := string(ts[0].Campos[i].Valor); v != `"`+fora+`"` || !ts[0].TinhaCredencial {
		t.Fatalf("valor = %s, tinha %v; quer só o marcador", v, ts[0].TinhaCredencial)
	}
	if s := emJSON(t, ts); strings.Contains(s, valorFicticio) {
		t.Fatalf("a senha ficou na tarefa: %s", s)
	}
	for _, c := range []struct{ campo, valor, quer string }{
		{"Nº do processo", "0001234-56.2026.8.26.0100", "0001234-56.2026.8.26.0100"},
		{"Senha do PJe", "", ""},
		{"Senha do PJe", fora, fora},
		{"Observação", "token: Ficticia-123 ok", "token: " + fora + " ok"},
	} {
		if v, tinha := m.MascararValor(c.campo, c.valor); v != c.quer || tinha != (c.valor != c.quer) {
			t.Errorf("MascararValor(%q, %q) = %q, %v; quer %q", c.campo, c.valor, v, tinha, c.quer)
		}
	}
}
