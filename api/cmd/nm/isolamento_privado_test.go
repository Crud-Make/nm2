package main

import (
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// routerIsolado monta o router do servir, com o banco de teste, sem fila nem hub no ar. Um por pessoa: há limite de
// pedidos que é do painel ou do escritório, e a primeira pessoa gastaria o das outras.
func routerIsolado(t *testing.T, cfg config.Config, pool *pgxpool.Pool) http.Handler {
	t.Helper()
	e, err := montarEnvio(cfg, pool)
	if err != nil {
		t.Fatal(err)
	}
	m, err := montarModulos(cfg, pool, e)
	if err != nil {
		t.Fatal(err)
	}
	fila, err := montarFila(cfg, pool, e, m)
	if err != nil {
		t.Fatal(err)
	}
	return montarServidor(t.Context(), cfg, pool, fila, e, m).Handler
}

// abrirIsolamento grava o cenário e devolve quem monta o navegador de cada pessoa, com a rede fechada.
func abrirIsolamento(t *testing.T) (*cenarioIsolado, func(*testing.T, quemIsolado) *navegador) {
	t.Helper()
	pool := testebanco.Pool(t)
	rede, transporte, registro := &redeFechada{}, http.DefaultTransport, slog.Default()
	http.DefaultTransport = rede
	slog.SetDefault(slog.New(slog.DiscardHandler))
	t.Cleanup(func() { http.DefaultTransport = transporte; slog.SetDefault(registro) })
	cfg := configDeTeste(t)
	cfg.DatabaseURL = testebanco.URL(t)
	cfg.OpenAIAPIKey, cfg.MinutasAPIKey = "sem-valor", "sem-valor" // com chave, a rota monta o prompt, que a rede fechada confere
	c := novoCenarioIsolado(t, pool, cfg.MidiaDir)
	return c, func(t *testing.T, quem quemIsolado) *navegador {
		return &navegador{c: c, h: routerIsolado(t, cfg, pool), rede: rede, quem: quem, cookie: c.entrar(t, quem)}
	}
}

// Tarefa em lista de espaço privado só é vista por admin, gestor ou membro do espaço (055-A1), em toda rota de
// leitura do contrato: a de fora, o responsável que não é membro e o outro escritório não recebem canário nenhum.
func TestIsolamentoDoEspacoPrivadoEmTodasAsRotas(t *testing.T) {
	c, abrir := abrirIsolamento(t)
	ops := operacoesDoContrato(t)
	for _, quem := range c.pessoas {
		t.Run(quem.nome, func(t *testing.T) {
			n := abrir(t, quem)
			a := n.varrer(t, ops)
			t.Logf("%s: %d pedidos em %d rotas, %d rotas com 2xx, %d rotas com canário", quem.nome, a.pedidos, len(a.rotas), a.com2xx(), len(a.canario))
			for _, rota := range ordenados(a.falhas) {
				t.Errorf("%s: %s", rota, a.falhas[rota])
			}
			for _, rota := range ordenados(a.canario) {
				if !quem.ve {
					campos := ordenados(a.canario[rota])
					t.Errorf("vazou em %s: %s (ex.: %s)", rota, strings.Join(campos, ", "), a.canario[rota][campos[0]])
				}
			}
			if quem.ve {
				c.conferirQueVe(t, a)
			}
			if quem.nome == "responsavel" {
				conferirLinhaSemAcesso(t, n)
			}
		})
	}
}

// rotasQueMostram é o mínimo em que quem tem acesso vê o dado privado; sem isso a varredura passaria vazia.
var rotasQueMostram = []string{
	"GET /v1/tarefas", "GET /v1/tarefas/{id}", "GET /v1/tarefas/{id}/atividade", "GET /v1/tarefas/{id}/comentarios",
	"GET /v1/tarefas/{id}/tempo", "GET /v1/busca", "GET /v1/caco/acoes", "GET /v1/agenda/numeros", "GET /v1/clicknm/arvore",
	"GET /v1/clicknm/tarefas/{id}", "GET /v1/clicknm/listas/{id}/tarefas", "GET /v1/clicknm/pastas/{id}/sprints",
	"GET /v1/clicknm/visualizacoes/{id}/resumo", "GET /v1/clicknm/anexos/{id}", "GET /v1/clicknm/formularios/{id}",
	"GET /v1/clicknm/{donoTipo}/{id}/status", "POST /v1/busca/ia",
	"POST /v1/clicknm/consulta-tarefas", "POST /v1/clicknm/consulta-card", "POST /v1/caco/voz/ferramenta",
}

// conferirQueVe exige canário nas rotas do mínimo e cada campo em alguma rota: campo que ninguém lê não prova nada.
func (c *cenarioIsolado) conferirQueVe(t *testing.T, a *achadosDaPessoa) {
	t.Helper()
	for _, rota := range rotasQueMostram {
		if len(a.canario[rota]) == 0 {
			t.Errorf("%s não mostrou canário a quem tem acesso", rota)
		}
	}
	vistos := map[string]bool{}
	for _, campos := range a.canario {
		for campo := range campos {
			vistos[campo] = true
		}
	}
	for _, campo := range ordenados(c.canarios) {
		if !vistos[campo] {
			t.Errorf("nenhuma rota mostrou %s a quem tem acesso", campo)
		}
	}
}

// conferirLinhaSemAcesso: no painel, a tarefa do responsável que não é membro continua na lista, sem o título.
func conferirLinhaSemAcesso(t *testing.T, n *navegador) {
	t.Helper()
	for _, rota := range []string{"/v1/painel/juridico", "/v1/painel/pendencias-equipe", "/v1/painel/semana"} {
		if r := n.pedir(t, http.MethodGet, rota, ""); !strings.Contains(r.texto, "tarefa de espaço privado: peça acesso ao gestor") {
			t.Errorf("GET %s = %d sem a linha da tarefa de espaço privado", rota, r.status)
		}
	}
}
