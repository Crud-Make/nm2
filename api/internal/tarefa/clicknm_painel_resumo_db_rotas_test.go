package tarefa

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-I, resumo de IA do painel: o que vai para a IA, o cache, o 429, o 503 sem IA, 401, tenant e não-painel.

// painelDoCenario cria o painel do escritório e põe descrição e comentário na Alfa, que não podem ir para a IA.
func painelDoCenario(t *testing.T, s *cenarioConsulta) pgtype.UUID {
	t.Helper()
	p := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, "Painel", db.CriarVisualizacaoParams{Tipo: tipoPainel})
	alfa := s.tarefas["Alfa"]
	s.exec(t, `UPDATE tarefas SET descricao_rica = '{"texto": "DESCRICAO-SIGILOSA"}'::jsonb WHERE id = $1`, alfa)
	s.exec(t, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto) VALUES ($1, $2, $3, 'COMENTARIO-SIGILOSO')`,
		s.c.tenant, alfa, s.c.usuario)
	return p.ID
}

func TestGerarResumoPainelMandaSoNumerosENomes(t *testing.T) {
	s := novoCenarioConsulta(t)
	painel := painelDoCenario(t, s)
	falso := iateste.Novo(iateste.Texto("  Uma tarefa atrasada pede atenção.  "))
	r, err := GerarResumoPainel(t.Context(), s.pool, Donos{}, ResumoIA{Modelo: falso}, s.atendente, painel)
	if err != nil || r.Texto != "Uma tarefa atrasada pede atenção." {
		t.Fatalf("gerar = %+v %v", r, err)
	}
	ps := falso.Pedidos()
	if len(ps) != 1 || ps[0].MaxTokens != maxTokensResumoIA || len(ps[0].Ferramentas) != 0 {
		t.Fatalf("pedidos = %+v", ps)
	}
	conferirPedido(t, ps[0])
	if _, err := GerarResumoPainel(t.Context(), s.pool, Donos{}, ResumoIA{Modelo: falso}, s.atendente, painel); !errors.As(err, new(*ErrResumoCedo)) {
		t.Fatalf("de novo antes de 5 min = %v, quer ErrResumoCedo", err)
	}
	if len(falso.Pedidos()) != 1 {
		t.Fatal("o 429 chamou a IA")
	}
}

// conferirPedido: no pedido só os números do modelo simples e o nome da atrasada visível.
func conferirPedido(t *testing.T, p ia.Pedido) {
	t.Helper()
	enviado := p.Estavel + p.Volatil + p.Mensagens[0].Texto
	for _, proibido := range []string{"DESCRICAO-SIGILOSA", "COMENTARIO-SIGILOSO", "Privada", "Arquivada", "Bê"} {
		if strings.Contains(enviado, proibido) {
			t.Errorf("foi para a IA: %q", proibido)
		}
	}
	var n numerosPainel
	if err := json.Unmarshal([]byte(strings.TrimPrefix(p.Mensagens[0].Texto, "Números do painel:\n")), &n); err != nil {
		t.Fatal(err)
	}
	c := n.Contadores
	if c["Sem responsável"] != 1 || c["Em andamento"] != 1 || c["Concluídas na semana"] != 1 || c["Vencendo e atrasadas"] != 2 ||
		n.Atrasadas != 1 || len(n.NomesAtrasadas) != 1 || n.NomesAtrasadas[0] != "Alfa" {
		t.Fatalf("números = %+v", n)
	}
	if total(n.Cargas["Carga por status"]) != 4 || len(n.Cargas["Tarefas por responsável"]) != 3 ||
		!temRotulo(n.Cargas["Tarefas por responsável"], "sem valor") {
		t.Fatalf("cargas = %+v", n.Cargas)
	}
}

func total(ps []pontoResumo) float64 {
	var n float64
	for _, p := range ps {
		n += p.Valor
	}
	return n
}

func temRotulo(ps []pontoResumo, r string) bool {
	for _, p := range ps {
		if p.Rotulo == r {
			return true
		}
	}
	return false
}

func pedirResumo(t *testing.T, h http.Handler, token, metodo, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, nil)
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestRotasResumoPainel(t *testing.T) {
	s := novoCenarioConsulta(t)
	painel := painelDoCenario(t, s)
	b := novoClickNM(t, s.pool)
	lista := novaVisualizacao(t, db.New(s.pool), s.c.escritorio, "Lista", db.CriarVisualizacaoParams{})
	sess := sessoesFalsas{"a": s.atendente, "b": gestorDe(b.escritorio)}
	caminho := "/v1/clicknm/visualizacoes/" + painel.String() + "/resumo"
	montar := func(m ia.Modelo) http.Handler {
		return servidor.New(s.pool, "teste", RotasClickNMPaineisResumo(sess, s.pool, Donos{}, ResumoIA{Modelo: m})...)
	}
	h := montar(nil)
	casos := []struct {
		token, metodo, caminho string
		status                 int
	}{
		{"", http.MethodGet, caminho, http.StatusUnauthorized},
		{"", http.MethodPost, caminho, http.StatusUnauthorized},
		{"a", http.MethodGet, caminho, http.StatusNoContent},
		{"a", http.MethodPost, caminho, http.StatusServiceUnavailable},
		{"b", http.MethodGet, caminho, http.StatusNotFound},
		{"b", http.MethodPost, caminho, http.StatusNotFound},
		{"a", http.MethodPost, "/v1/clicknm/visualizacoes/" + lista.ID.String() + "/resumo", http.StatusNotFound},
	}
	for _, c := range casos {
		if w := pedirResumo(t, h, c.token, c.metodo, c.caminho); w.Code != c.status {
			t.Errorf("%s %s (%q) = %d %s, quer %d", c.metodo, c.caminho, c.token, w.Code, w.Body, c.status)
		}
	}
	if w := pedirResumo(t, montar(iateste.Novo(iateste.Falha(ia.ErrIndisponivel))), "a", http.MethodPost, caminho); w.Code != http.StatusServiceUnavailable ||
		!strings.Contains(w.Body.String(), "Resumo indisponível") {
		t.Fatalf("IA fora do ar = %d %s", w.Code, w.Body)
	}
	h = montar(iateste.Novo(iateste.Texto("Tudo em dia.")))
	if w := pedirResumo(t, h, "a", http.MethodPost, caminho); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"texto":"Tudo em dia."`) {
		t.Fatalf("gerar = %d %s", w.Code, w.Body)
	}
	if w := pedirResumo(t, h, "a", http.MethodGet, caminho); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "geradoEm") {
		t.Fatalf("ler o guardado = %d %s", w.Code, w.Body)
	}
	if w := pedirResumo(t, h, "a", http.MethodPost, caminho); w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("gerar de novo = %d %v, quer 429 com Retry-After", w.Code, w.Header())
	}
	if w := pedirResumo(t, h, "b", http.MethodGet, caminho); w.Code != http.StatusNotFound {
		t.Fatalf("tenant B lendo o resumo de A = %d", w.Code)
	}
}
