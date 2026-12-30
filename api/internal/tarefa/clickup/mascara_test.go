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
	Equipes(ctx context.Context, workspaceID string) ([]clickup.Equipe, error)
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
	s.Trocar("groups.json", `[]`, `[{"id":"g1","name":"Cível","members":[{"id":102,"username":"Bruno Lima","email":"bruno@escritorio.test"}]}]`)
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
		"equipes":     func(l leitor) (any, error) { return l.Equipes(ctx, clickupteste.WorkspaceID) },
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

// O comentário que é só a senha, como quem responde "qual é a senha?", também sai; o que é uma palavra comum fica.
func TestMascaradoComentarioSoComASenha(t *testing.T) {
	for texto, quer := range map[string]string{"ficticia123": fora + "\n", "Ficticia@123": fora + "\n", "Recebido": "Recebido"} {
		s := clickupteste.Novo(t)
		s.Trocar("comments_t1.json", `{"text":"Cliente mandou a procuração "},{"text":"hoje","attributes":{"bold":true}}`, `{"text":"`+texto+`"}`)
		cs, err := mascarado(t, s).Comentarios(t.Context(), "t1")
		if err != nil {
			t.Fatal(err)
		}
		if got := cs[0].Trechos[0].Texto; got != quer || cs[0].TinhaCredencial != (texto != "Recebido") {
			t.Errorf("comentário %q virou %q, tinha %v; quer %q", texto, got, cs[0].TinhaCredencial, quer)
		}
	}
}

// O título diz que a palavra sozinha da descrição, da página, da meta e do tempo é a senha; embaixo de outro título ela fica.
func TestMascaradoCorpoComOTituloPorContexto(t *testing.T) {
	const palavra = "ficticia2030"
	for titulo, quer := range map[string]string{"Senha do INSS": fora, "Protocolo": palavra} {
		s := clickupteste.Novo(t)
		for _, x := range [][3]string{
			{"tasks_9101_0.json", `"name":"Petição inicial — Silva"`, `"name":"` + titulo + `"`},
			{"tasks_9101_0.json", `"description":"Redigir a petição\n"`, `"description":"` + palavra + `"`},
			{"tasks_9101_0.json", `"markdown_description":"## Petição\n\nRedigir`, `"markdown_description":"` + palavra + `\n\nRedigir`},
			{"doc_pages_d1-100.json", `"name": "Fatos"`, `"name": "` + titulo + `"`},
			{"doc_pages_d1-100.json", `"content": "# Fatos\n\nO cliente relata o atraso.\n"`, `"content": "` + palavra + `"`},
			{"goal_g1.json", `"name":"Faturamento 2026"`, `"name":"` + titulo + `"`},
			{"goal_g1.json", `"description":"Metas do ano"`, `"description":"` + palavra + `"`},
			{"time_entries_9001.json", `"name":"Petição inicial — Silva"`, `"name":"` + titulo + `"`},
			{"time_entries_9001.json", `"description":"Preparar audiência"`, `"description":"` + palavra + `"`},
		} {
			s.Trocar(x[0], x[1], x[2])
		}
		m, ctx := mascarado(t, s), t.Context()
		ts, _, erroTarefas := m.Tarefas(ctx, clickupteste.ListaID, 0, time.Time{})
		ps, erroPaginas := m.PaginasDoDoc(ctx, clickupteste.WorkspaceID, "d1-100")
		g, erroMeta := m.Meta(ctx, "g1")
		de := time.UnixMilli(1729800000000)
		ls, erroTempo := m.TimeEntries(ctx, clickupteste.WorkspaceID, []string{"101"}, de, de.Add(clickup.JanelaTempo))
		if err := errors.Join(erroTarefas, erroPaginas, erroMeta, erroTempo); err != nil {
			t.Fatal(err)
		}
		markdown, _, _ := strings.Cut(ts[0].DescricaoMarkdown, "\n")
		for onde, l := range map[string]struct {
			texto string
			tinha bool
		}{"descrição": {ts[0].Descricao, ts[0].TinhaCredencial}, "markdown": {markdown, ts[0].TinhaCredencial},
			"página": {ps[0].Conteudo, ps[0].TinhaCredencial}, "meta": {g.Descricao, g.TinhaCredencial}, "tempo": {ls[0].Descricao, ls[0].TinhaCredencial},
		} {
			if l.texto != quer || l.tinha != (quer != palavra) {
				t.Errorf("%s em %q = %q, tinha %v; quer %q", onde, titulo, l.texto, l.tinha, quer)
			}
		}
	}
}

// O que se escreve embaixo de um título com "senha" ou "gov.br" e não é a senha fica inteiro.
func TestMascararCorpoNaoLevaOResto(t *testing.T) {
	m := mascarado(t, clickupteste.Novo(t))
	for _, titulo := range []string{"Recuperar senha do gov.br:", "Acesso gov.br", "Senhas da cliente"} {
		for _, corpo := range []string{"", "Ligar para o cliente", "Processo 0000000-00.2024.8.05.0001", "Protocolo 2024ABC123", "https://meu.inss.gov.br/abc123",
			"NB 123.456.789-0, DER 10/02/2025", "Reunião dia 15/01/2027 às 14h", "# Passos\n1. Entrar no site\n2. Pedir o código", fora} {
			if limpo, tinha := m.MascararCorpo(titulo, corpo); limpo != corpo || tinha {
				t.Errorf("%s: %q virou %q, tinha %v", titulo, corpo, limpo, tinha)
			}
		}
	}
}

// O nome da checklist e o item de cima dizem que o item é a senha; o que falta fazer numa "Recuperar senha" fica inteiro.
func TestMascaradoChecklistComContexto(t *testing.T) {
	for _, c := range []struct{ nome, um, dois, querUm, querDois string }{
		{"Senha do INSS", "ficticia2030", "Ligar para o cliente", fora, "Ligar para o cliente"},
		{"Acesso gov.br:", "000.000.000-00 / Ficticia-123", "Procuração", "000.000.000-00 / " + fora, "Procuração"},
		{"Dados", "CPF 000.000.000-00", "ficticia2030", "CPF 000.000.000-00", fora},
		{"Dados", "Senha do INSS:", "Ficticia-123", "Senha do INSS:", fora},
		{"Recuperar senha:", "Ligar para o cliente", "INSS", "Ligar para o cliente", "INSS"},
	} {
		s := clickupteste.Novo(t)
		s.Trocar("tasks_9101_0.json", `"name":"Documentos"`, `"name":"`+c.nome+`"`)
		s.Trocar("tasks_9101_0.json", `"name":"Procuração"`, `"name":"`+c.um+`"`)
		s.Trocar("tasks_9101_0.json", `"name":"Comprovante de residência"`, `"name":"`+c.dois+`"`)
		ts, _, err := mascarado(t, s).Tarefas(t.Context(), clickupteste.ListaID, 0, time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		ck := ts[0].Checklists[0]
		if um, dois := ck.Itens[0].Nome, ck.Itens[1].Nome; ck.Nome != c.nome || um != c.querUm || dois != c.querDois ||
			ts[0].TinhaCredencial != (um != c.um || dois != c.dois) {
			t.Errorf("%s: %q e %q viraram %q e %q, tinha %v", c.nome, c.um, c.dois, um, dois, ts[0].TinhaCredencial)
		}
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
		{"Senha do PJe", "Pendente", "Pendente"},
		{"Senha do PJe", "aguardando o cliente mandar", "aguardando o cliente mandar"},
		{"Senha do PJe", "com espaço Ficticia-123", fora},
		{"Senha do PJe", "usar Flor#Azul", fora},
		{"Observação", "token: Ficticia-123 ok", "token: " + fora + " ok"},
		{"PIN do token", "0000", fora},
		{"Acesso gov.br", "000.000.000-00 / Ficticia-123", "000.000.000-00 / " + fora},
		{"Acesso gov.br:", "ficticia2030", fora},
		{"Acesso gov.br", "pendente desde 2024", "pendente desde 2024"},
		{"Acesso gov.br", "https://exemplo.com/meuinss", "https://exemplo.com/meuinss"},
	} {
		if v, tinha := m.MascararValor(c.campo, c.valor); v != c.quer || tinha != (c.valor != c.quer) {
			t.Errorf("MascararValor(%q, %q) = %q, %v; quer %q", c.campo, c.valor, v, tinha, c.quer)
		}
	}
}
