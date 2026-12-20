package agente

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const manual = "Você é o assistente do Grupo Novaes Machado; nunca se apresente como o Dr. Carlos e não prometa resultado."

func (a ambiente) identidade(t *testing.T, metodo, caminho, cookie, corpo string, quer int) identidadeJSON {
	t.Helper()
	h := servidor.New(nil, "dev", a.m.RotasIdentidade(a.sessoes)...)
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != quer {
		t.Fatalf("%s %s = %d %s, quero %d", metodo, caminho, resp.Code, resp.Body, quer)
	}
	var j identidadeJSON
	if quer == http.StatusOK {
		if err := json.Unmarshal(resp.Body.Bytes(), &j); err != nil {
			t.Fatal(err)
		}
	}
	return j
}

func textoIdentidade(texto string) string {
	b, _ := json.Marshal(map[string]string{"texto": texto})
	return string(b)
}

// Cenário 1: sem identidade, a rota devolve sem publicada e o prompt fica regras + instruções.
func TestIdentidadeAusente(t *testing.T) {
	a := novoAmbiente(t)
	if j := a.identidade(t, http.MethodGet, "/v1/identidade-escritorio", "atend-a", "", 200); j.Publicada != nil || len(j.Versoes) != 0 {
		t.Fatalf("sem identidade = %+v", j)
	}
	if got := comIdentidade("R", "", "I"); got != "R\n\nI" {
		t.Errorf("prompt sem identidade = %q", got)
	}
}

// Cenário 2: salvar cria versão nova; restaurar publica cópia; régua, papel, 401 e 404.
func TestIdentidadeSalvarERestaurar(t *testing.T) {
	a := novoAmbiente(t)
	a.identidade(t, http.MethodPut, "/v1/identidade-escritorio", "", textoIdentidade(manual), 401)
	a.identidade(t, http.MethodPut, "/v1/identidade-escritorio", "atend-a", textoIdentidade(manual), 403)
	a.identidade(t, http.MethodPut, "/v1/identidade-escritorio", "admin-a", textoIdentidade("curto"), 400)
	a.identidade(t, http.MethodPut, "/v1/identidade-escritorio", "admin-a", textoIdentidade(strings.Repeat("a", 20001)), 400)
	a.identidade(t, http.MethodPut, "/v1/identidade-escritorio", "admin-a", textoIdentidade(manual), 200)
	j := a.identidade(t, http.MethodPut, "/v1/identidade-escritorio", "admin-a", textoIdentidade(manual+" Versão 2."), 200)
	if j.Publicada == nil || j.Publicada.Versao != 2 || len(j.Versoes) != 2 || j.Versoes[1].Texto != manual || j.Publicada.CriadoPor != "Admin A" {
		t.Fatalf("depois de salvar duas = %+v", j)
	}
	j = a.identidade(t, http.MethodPost, "/v1/identidade-escritorio/versoes/1/restaurar", "admin-a", "", 200)
	if j.Publicada == nil || j.Publicada.Versao != 3 || j.Publicada.Texto != manual {
		t.Fatalf("restaurar = %+v", j.Publicada)
	}
	a.identidade(t, http.MethodPost, "/v1/identidade-escritorio/versoes/9/restaurar", "admin-a", "", 404)
	a.identidade(t, http.MethodPost, "/v1/identidade-escritorio/versoes/0/restaurar", "admin-a", "", 400)
	var n int
	if err := a.pool.QueryRow(t.Context(), `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2`,
		a.tenantA, EventoIdentidadePublicada).Scan(&n); err != nil || n != 3 {
		t.Errorf("eventos = %d (%v), quero 3", n, err)
	}
}

// Cenários 3 e 4: a de A entra no prompt de A, na ordem regras → identidade → instruções; B não vê nem recebe.
func TestIdentidadeIsolamentoEPrompt(t *testing.T) {
	a := novoAmbiente(t)
	a.identidade(t, http.MethodPut, "/v1/identidade-escritorio", "admin-a", textoIdentidade(manual), 200)
	if j := a.identidade(t, http.MethodGet, "/v1/identidade-escritorio", "admin-b", "", 200); j.Publicada != nil || len(j.Versoes) != 0 {
		t.Fatalf("B vê a de A: %+v", j)
	}
	a.identidade(t, http.MethodPost, "/v1/identidade-escritorio/versoes/1/restaurar", "admin-b", "", 404)
	if b, err := IdentidadePublicada(t.Context(), a.pool, a.tenantB); err != nil || b != "" {
		t.Fatalf("identidade de B = %q, %v", b, err)
	}
	ia, err := IdentidadePublicada(t.Context(), a.pool, a.tenantA)
	if err != nil || ia != manual {
		t.Fatalf("identidade de A = %q, %v", ia, err)
	}
	e := &execucao{}
	e.papel.Instrucoes = "INSTRUCOES DO PAPEL"
	p := (&Turno{agora: time.Now}).pedido(e, false, ia)
	r, i, s := strings.Index(p.Estavel, InstrucoesPlataforma), strings.Index(p.Estavel, manual), strings.Index(p.Estavel, e.papel.Instrucoes)
	if r != 0 || i <= r || s <= i {
		t.Errorf("ordem no prompt: regras %d, identidade %d, instruções %d", r, i, s)
	}
}

// Cenário 5 (parte sem modelo): a identidade do manual entra no pedido do cliente e no da equipe.
func TestIdentidadeEntraNosPedidos(t *testing.T) {
	if p := (&Turno{agora: time.Now}).pedido(&execucao{}, false, manual); !strings.Contains(p.Estavel, manual) {
		t.Error("pedido do cliente sem a identidade")
	}
	p := equipe.Pedir("PROMPT DA EQUIPE", nil, equipe.Pedido{Agora: time.Now(), Identidade: manual})
	if i, s := strings.Index(p.Estavel, manual), strings.Index(p.Estavel, "PROMPT DA EQUIPE"); i < 0 || s < i {
		t.Errorf("pedido da equipe = %q", p.Estavel)
	}
	// sem identidade, o prompt do agente vem primeiro, sem a do escritório; o bloco "Conteúdo de fora" (spec 092) vem depois
	if p := equipe.Pedir("PROMPT", nil, equipe.Pedido{Agora: time.Now()}); !strings.HasPrefix(p.Estavel, "PROMPT") || strings.Contains(p.Estavel, manual) {
		t.Errorf("equipe sem identidade = %q", p.Estavel)
	}
}
