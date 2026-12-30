package clickup_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// relogio é um relógio falso: dormir só avança o tempo e anota a espera.
type relogio struct {
	mu      sync.Mutex
	agora   time.Time
	esperas []time.Duration
}

func (r *relogio) Agora() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.agora
}

func (r *relogio) Dormir(_ context.Context, d time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.esperas = append(r.esperas, d)
	r.agora = r.agora.Add(d)
	return nil
}

func novoRelogio() *relogio {
	return &relogio{agora: time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)}
}

func deve[T any](v T, err error) func(t *testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func igual[T comparable](t *testing.T, nome string, obtido, quero T) {
	t.Helper()
	if obtido != quero {
		t.Errorf("%s = %v, quero %v", nome, obtido, quero)
	}
}

// O arquivado vem junto, por último e uma vez só, mesmo se archived=true repetir os ativos.
func TestEstruturaTrazOsArquivados(t *testing.T) {
	srv := clickupteste.Novo(t)
	srv.MudarArquivo(func(arquivado, pedido bool) bool { return pedido || !arquivado })
	const velho = `{"id":"1","name":"Antigo","archived":true},`
	srv.Trocar("spaces_9001.json", `"spaces":[`, `"spaces":[`+velho)
	srv.Trocar("folders_7001.json", `"folders":[`, `"folders":[`+velho)
	srv.Trocar("lists_folder_8001.json", `"lists":[`, `"lists":[`+velho)
	srv.Trocar("lists_space_7001.json", `"lists":[`, `"lists":[`+velho)
	c, ctx := srv.Cliente(clickupteste.Token), t.Context()
	espacos := deve(c.Espacos(ctx, clickupteste.WorkspaceID))(t)
	igual(t, "espaços", fmt.Sprint(len(espacos), espacos[1].Arquivado), "2 true")
	pastas := deve(c.Pastas(ctx, clickupteste.EspacoID))(t)
	igual(t, "pastas", fmt.Sprint(len(pastas), pastas[1].Arquivada), "2 true")
	listas := deve(c.Listas(ctx, clickupteste.PastaID))(t)
	igual(t, "listas", fmt.Sprint(len(listas), listas[1].Arquivada), "2 true")
	soltas := deve(c.ListasSemPasta(ctx, clickupteste.EspacoID))(t)
	igual(t, "listas sem pasta", fmt.Sprint(len(soltas), soltas[1].Arquivada), "2 true")
}

func TestEstruturaDoWorkspace(t *testing.T) {
	srv := clickupteste.Novo(t)
	c := srv.Cliente(clickupteste.Token)
	ctx := t.Context()
	ws := deve(c.Workspaces(ctx))(t)
	igual(t, "workspace", ws[0].ID, clickupteste.WorkspaceID)
	igual(t, "e-mail do membro", ws[0].Membros[0].Usuario.Email, "ana@escritorio.test")
	espacos := deve(c.Espacos(ctx, clickupteste.WorkspaceID))(t)
	igual(t, "espaço privado", espacos[0].Privado, true)
	igual(t, "tipo do status", espacos[0].Status[1].Tipo, "custom")
	pastas := deve(c.Pastas(ctx, clickupteste.EspacoID))(t)
	igual(t, "pasta sobrescreve status", pastas[0].SobrescreveStatus, true)
	igual(t, "status done", pastas[0].Status[2].Tipo, "done")
	listas := deve(c.Listas(ctx, clickupteste.PastaID))(t)
	igual(t, "lista", listas[0].ID, clickupteste.ListaID)
	soltas := deve(c.ListasSemPasta(ctx, clickupteste.EspacoID))(t)
	igual(t, "lista sem pasta", soltas[0].ID, clickupteste.ListaSemPasta)
	igual(t, "tags", len(deve(c.Tags(ctx, clickupteste.EspacoID))(t)), 2)
	campos := deve(c.Campos(ctx, clickupteste.ListaID))(t)
	igual(t, "campos", len(campos), 16)
	igual(t, "tipo do campo", campos[5].Tipo, "drop_down")
	igual(t, "opções do drop_down", len(campos[5].Config.Opcoes), 2)
	igual(t, "rótulo de labels", campos[6].Config.Opcoes[0].Rotulo, "Cível")
}

func todasAsTarefas(t *testing.T, c *clickup.Cliente, listaID string) []clickup.Tarefa {
	t.Helper()
	var todas []clickup.Tarefa
	for pagina := 0; ; pagina++ {
		tarefas, ultima, err := c.Tarefas(t.Context(), listaID, pagina, time.Time{}, false)
		if err != nil {
			t.Fatalf("página %d: %v", pagina, err)
		}
		todas = append(todas, tarefas...)
		if ultima {
			return todas
		}
	}
}

func TestTarefasPaginadas(t *testing.T) {
	srv := clickupteste.Novo(t)
	todas := todasAsTarefas(t, srv.Cliente(clickupteste.Token), clickupteste.ListaID)
	igual(t, "tarefas (t1, t1a, t2, t3)", len(todas), 4)
	t1 := todas[0]
	igual(t, "prioridade", t1.Prioridade.Nome, "urgent")
	igual(t, "prazo com hora", *t1.PrazoComHora, true)
	igual(t, "prazo", t1.Prazo.Hora(), time.UnixMilli(1731000000000).UTC())
	igual(t, "estimativa", *t1.EstimativaMs, 5400000)
	igual(t, "pontos", *t1.Pontos, 3)
	igual(t, "tipo de tarefa", *t1.TipoID, 0)
	igual(t, "item feito", t1.Checklists[0].Itens[0].Feito, true)
	igual(t, "dependência", t1.Dependencias[0].Tipo, clickup.DependenciaEspera)
	igual(t, "ligada", t1.Ligadas[0].LigadaA, "t3")
	igual(t, "anexos (só em GET /task/{id})", len(t1.Anexos), 0)
	igual(t, "valores de campo", len(t1.Campos), 9)
	igual(t, "markdown", strings.HasPrefix(t1.DescricaoMarkdown, "## Petição"), true)
	igual(t, "pai da subtarefa", todas[1].Pai, "t1")
	igual(t, "estimativa em texto", *todas[2].EstimativaMs, 1800000)
	igual(t, "sem prioridade", todas[1].Prioridade == nil, true)
}

func TestComentariosERespostas(t *testing.T) {
	srv := clickupteste.Novo(t)
	c := srv.Cliente(clickupteste.Token)
	comentarios, err := c.Comentarios(t.Context(), "t1")
	if err != nil || len(comentarios) != 1 || comentarios[0].Respostas != 1 || comentarios[0].Autor.Email != "bruno@escritorio.test" {
		t.Fatalf("comentários = %+v, %v", comentarios, err)
	}
	respostas, err := c.Respostas(t.Context(), comentarios[0].ID)
	if err != nil || len(respostas) != 1 || respostas[0].ID != "c2" {
		t.Fatalf("respostas = %+v, %v", respostas, err)
	}
}

func TestErrosTipados(t *testing.T) {
	srv := clickupteste.Novo(t)
	reset := time.Date(2026, 11, 6, 12, 1, 0, 0, time.UTC)
	casos := []struct {
		nome    string
		preparo func()
		token   string
		confere func(error) bool
	}{
		{"token errado dá 401", func() {}, "pk_errado", func(e error) bool { return errors.Is(e, clickup.ErrTokenInvalido) }},
		{"401 forçado", func() { srv.Falhar(http.StatusUnauthorized, 1) }, clickupteste.Token, func(e error) bool { return errors.Is(e, clickup.ErrTokenInvalido) }},
		{"500 é fora do ar", func() { srv.Falhar(http.StatusInternalServerError, 1) }, clickupteste.Token, func(e error) bool { return errors.Is(e, clickup.ErrForaDoAr) }},
		{"429 traz o reset", func() { srv.Limitar(reset) }, clickupteste.Token, func(e error) bool {
			var l *clickup.ErrLimite
			return errors.As(e, &l) && l.Reset.Equal(reset)
		}},
		{"404 é ErrResposta", func() {}, clickupteste.Token, func(e error) bool {
			var r *clickup.ErrResposta
			return errors.As(e, &r) && r.Status == http.StatusNotFound
		}},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			caso.preparo()
			c := srv.Cliente(caso.token)
			workspace := clickupteste.WorkspaceID
			if caso.nome == "404 é ErrResposta" {
				workspace = "nao-existe"
			}
			_, err := c.Espacos(t.Context(), workspace)
			if !caso.confere(err) {
				t.Fatalf("erro = %v", err)
			}
			if strings.Contains(err.Error(), caso.token) {
				t.Fatalf("o token apareceu no erro: %v", err)
			}
		})
	}
}

func TestForaDoArPorRede(t *testing.T) {
	c := clickup.Novo("http://127.0.0.1:1/api/v2", clickupteste.Token)
	_, err := c.Workspaces(t.Context())
	if !errors.Is(err, clickup.ErrForaDoAr) || strings.Contains(err.Error(), clickupteste.Token) {
		t.Fatalf("erro = %v", err)
	}
}
