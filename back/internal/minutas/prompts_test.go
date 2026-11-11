package minutas

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// bancadaPrompts tem no escritório A um atendente (a), um colega (c) e um gestor (g); b é de outro escritório.
type bancadaPrompts struct {
	ambiente
	h http.Handler
}

func novaBancadaPrompts(t *testing.T) bancadaPrompts {
	t.Helper()
	e := novoAmbiente(t)
	usuario := func(papel string) pgtype.UUID {
		var id pgtype.UUID
		err := e.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@x.com', 'u', $2, 'h') RETURNING id`, e.a.tenant, papel).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	v := sessoesFalsas{
		"a": {TenantID: e.a.tenant, UsuarioID: e.a.usuario, Papel: sessao.Atendente},
		"c": {TenantID: e.a.tenant, UsuarioID: usuario("atendente"), Papel: sessao.Atendente},
		"g": {TenantID: e.a.tenant, UsuarioID: usuario("gestor"), Papel: sessao.Gestor},
		"b": {TenantID: e.b.tenant, UsuarioID: e.b.usuario, Papel: sessao.Atendente},
	}
	return bancadaPrompts{ambiente: e, h: servidor.New(nil, "dev", e.m.Rotas(v)...)}
}

func (bp bancadaPrompts) pedir(t *testing.T, token, metodo, caminho, corpo string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	bp.h.ServeHTTP(resp, req)
	var out map[string]any
	_ = json.Unmarshal(resp.Body.Bytes(), &out) // 204 não tem corpo
	return resp.Code, out
}

func corpoPromptTeste(nome, escopo, chave string) string {
	return `{"nome":"` + nome + `","texto":"Escreva a contestação","modo":"minuta","escopo":"` + escopo + `","chaveIdempotencia":"` + chave + `"}`
}

func (bp bancadaPrompts) criar(t *testing.T, token, nome, escopo, chave string, quero int) string {
	t.Helper()
	code, p := bp.pedir(t, token, http.MethodPost, "/v1/prompts-minuta", corpoPromptTeste(nome, escopo, chave))
	if code != quero {
		t.Fatalf("criar %s/%s = %d %v, quero %d", nome, escopo, code, p, quero)
	}
	id, _ := p["id"].(string)
	return id
}

func nomesDaLista(t *testing.T, bp bancadaPrompts, token string) []string {
	t.Helper()
	code, lista := bp.pedir(t, token, http.MethodGet, "/v1/prompts-minuta", "")
	if code != http.StatusOK {
		t.Fatalf("listar = %d", code)
	}
	var nomes []string
	for _, i := range lista["itens"].([]any) {
		nomes = append(nomes, i.(map[string]any)["nome"].(string))
	}
	return nomes
}

// Spec 056, item 20: a lista tem os meus, os compartilhados da equipe e os do escritório, por nome; nunca os de outro
// escritório nem os "meu" dos colegas.
func TestPrompts_ListaPorEscopo(t *testing.T) {
	bp := novaBancadaPrompts(t)
	bp.criar(t, "a", "Zeta meu", EscopoMeu, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9001", http.StatusCreated)
	bp.criar(t, "c", "Beta do colega", EscopoCompartilhado, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9002", http.StatusCreated)
	bp.criar(t, "c", "Oculto do colega", EscopoMeu, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9003", http.StatusCreated)
	bp.criar(t, "g", "Alfa do escritorio", EscopoEscritorio, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9004", http.StatusCreated)
	bp.criar(t, "b", "Do outro escritorio", EscopoCompartilhado, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9005", http.StatusCreated)
	if got := strings.Join(nomesDaLista(t, bp, "a"), ","); got != "Alfa do escritorio,Beta do colega,Zeta meu" {
		t.Fatalf("lista de a = %s", got)
	}
}

// Escopo escritorio só gestor (403); o do escritório só o gestor edita e apaga; o compartilhado do colega dá 403 e o
// "meu" do colega e o do outro escritório dão 404.
func TestPrompts_PermissaoPorEscopo(t *testing.T) {
	bp := novaBancadaPrompts(t)
	bp.criar(t, "a", "Do escritorio", EscopoEscritorio, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9011", http.StatusForbidden)
	escritorio := bp.criar(t, "g", "Do escritorio", EscopoEscritorio, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9012", http.StatusCreated)
	compartilhado := bp.criar(t, "c", "Compartilhado", EscopoCompartilhado, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9013", http.StatusCreated)
	meuDoColega := bp.criar(t, "c", "Meu do colega", EscopoMeu, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9014", http.StatusCreated)
	editar := `{"nome":"Novo","texto":"t","modo":"chat","escopo":"compartilhado"}`
	casos := []struct {
		token, id string
		quero     int
	}{
		{"a", escritorio, http.StatusForbidden}, {"a", compartilhado, http.StatusForbidden},
		{"a", meuDoColega, http.StatusNotFound}, {"b", compartilhado, http.StatusNotFound},
	}
	for _, c := range casos {
		if code, _ := bp.pedir(t, c.token, http.MethodPut, "/v1/prompts-minuta/"+c.id, editar); code != c.quero {
			t.Errorf("PUT %s por %s = %d, quero %d", c.id, c.token, code, c.quero)
		}
		if code, _ := bp.pedir(t, c.token, http.MethodDelete, "/v1/prompts-minuta/"+c.id, ""); code != c.quero {
			t.Errorf("DELETE %s por %s = %d, quero %d", c.id, c.token, code, c.quero)
		}
	}
	code, p := bp.pedir(t, "g", http.MethodPut, "/v1/prompts-minuta/"+escritorio,
		`{"nome":"Do escritorio","texto":"novo texto","modo":"analise","escopo":"escritorio"}`)
	if code != http.StatusOK || p["texto"] != "novo texto" || p["meu"] != true {
		t.Fatalf("gestor editar = %d %v", code, p)
	}
	if code, _ := bp.pedir(t, "g", http.MethodDelete, "/v1/prompts-minuta/"+escritorio, ""); code != http.StatusNoContent {
		t.Fatalf("gestor apagar = %d", code)
	}
	if code, _ := bp.pedir(t, "g", http.MethodDelete, "/v1/prompts-minuta/"+escritorio, ""); code != http.StatusNotFound {
		t.Fatalf("apagar de novo = %d, quero 404", code)
	}
}

// Nome repetido do mesmo dono dá 409; o mesmo nome de outro dono pode; a mesma chave devolve o mesmo prompt.
func TestPrompts_NomeRepetidoEIdempotencia(t *testing.T) {
	bp := novaBancadaPrompts(t)
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9021"
	primeiro := bp.criar(t, "a", "Contestação", EscopoMeu, chave, http.StatusCreated)
	if repetido := bp.criar(t, "a", "Contestação", EscopoMeu, chave, http.StatusCreated); repetido != primeiro {
		t.Fatalf("mesma chave criou outro: %s e %s", primeiro, repetido)
	}
	bp.criar(t, "a", "Contestação", EscopoCompartilhado, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9022", http.StatusConflict)
	bp.criar(t, "c", "Contestação", EscopoMeu, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9023", http.StatusCreated)
	if code, _ := bp.pedir(t, "a", http.MethodPost, "/v1/prompts-minuta", corpoPromptTeste("", EscopoMeu, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9024")); code != http.StatusUnprocessableEntity {
		t.Fatalf("nome vazio = %d, quero 422", code)
	}
	if code, _ := bp.pedir(t, "", http.MethodGet, "/v1/prompts-minuta", ""); code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d, quero 401", code)
	}
}
