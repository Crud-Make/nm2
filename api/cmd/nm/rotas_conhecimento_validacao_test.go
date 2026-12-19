package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// validadorComPapel aceita qualquer sessão com o papel e o escritório dados.
type validadorComPapel struct {
	papel  sessao.Papel
	tenant pgtype.UUID
}

func (v validadorComPapel) Validar(context.Context, []byte) (sessao.Identidade, error) {
	return sessao.Identidade{Papel: v.papel, TenantID: v.tenant}, nil
}

// chamar monta as duas rotas com o validador e faz o GET com cookie (sem cookie quando comCookie é falso).
func chamar(t *testing.T, v sessao.Validador, base *conhecimento.Servico, caminho string, comCookie bool) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	for _, r := range rotasConhecimentoValidacao(v, nil, base) {
		mux.Handle(r.Metodo+" "+r.Caminho, r.Handler)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, caminho, nil)
	if comCookie {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "x", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// Security Gate da spec 091 (2ª rodada): sem sessão 401, papel abaixo de admin 403, ID fora do pattern do contrato e
// arquivo acima de 500 caracteres 400, sem detalhe interno no corpo. Nada disso chega ao banco.
func TestConhecimentoValidacao_SemSessaoPapelEEntrada(t *testing.T) {
	gestor, admin := validadorComPapel{papel: sessao.Gestor}, validadorComPapel{papel: sessao.Admin}
	casos := []struct {
		nome    string
		v       sessao.Validador
		caminho string
		cookie  bool
		status  int
	}{
		{"raio-x sem cookie", admin, "/v1/conhecimento/tarefas/86adx58y4", false, http.StatusUnauthorized},
		{"raio-x sessão inválida", validadorRecusa{}, "/v1/conhecimento/tarefas/86adx58y4", true, http.StatusUnauthorized},
		{"validação sem cookie", admin, "/v1/conhecimento/validacao", false, http.StatusUnauthorized},
		{"raio-x gestor", gestor, "/v1/conhecimento/tarefas/86adx58y4", true, http.StatusForbidden},
		{"validação gestor", gestor, "/v1/conhecimento/validacao", true, http.StatusForbidden},
		{"maiúscula", admin, "/v1/conhecimento/tarefas/86ADX58Y4", true, http.StatusBadRequest},
		{"curto", admin, "/v1/conhecimento/tarefas/86adx5", true, http.StatusBadRequest},
		{"longo", admin, "/v1/conhecimento/tarefas/86adx58y4abcd", true, http.StatusBadRequest},
		{"aspas", admin, "/v1/conhecimento/tarefas/86adx58y4'", true, http.StatusBadRequest},
		{"arquivo longo", admin, "/v1/conhecimento/validacao?arquivo=" + strings.Repeat("a", 501), true, http.StatusBadRequest},
	}
	for _, c := range casos {
		rec := chamar(t, c.v, nil, c.caminho, c.cookie)
		if rec.Code != c.status || strings.Contains(rec.Body.String(), "pgx") || strings.Contains(rec.Body.String(), "SELECT") {
			t.Errorf("%s: status %d, corpo %s", c.nome, rec.Code, rec.Body.String())
		}
	}
}

// O admin de um escritório sem nada no acervo recebe 200 com as listas vazias como [] (contrato), mesmo com a tarefa
// e os trechos gravados em outro escritório.
func TestConhecimentoValidacao_RaioXVazioEIsolado(t *testing.T) {
	pool := testebanco.Pool(t)
	escritorioDoAcervo(t, pool, map[string]string{"86adx58y4": "Pedir documentos"},
		[2]string{"[Tarefa 86adx58y4] Pedir documentos\ncorpo", "86adx58y4"})
	vazio, _ := escritorioDoAcervo(t, pool, nil)
	base, err := conhecimento.New(pool, nil, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	for _, r := range rotasConhecimentoValidacao(validadorComPapel{papel: sessao.Admin, tenant: vazio}, pool, base) {
		mux.Handle(r.Metodo+" "+r.Caminho, r.Handler)
	}
	for caminho, quero := range map[string]string{
		"/v1/conhecimento/tarefas/86adx58y4": `{"tarefa":"86adx58y4","fontes":0,"trechos":[],"mencoes":[],"problemas":[]}`,
		"/v1/conhecimento/validacao": `"exemplos":[],"parcial":false,"duplicidades":{"tarefasEmVariasFontes":0,` +
			`"trechosRepetidos":0,"exemplos":[]},"titulos":{"conferidos":0,"diferentes":0,"semTarefaNoNM":0}}`,
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, caminho, nil)
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "x", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), quero) {
			t.Errorf("%s: %d %s", caminho, rec.Code, rec.Body.String())
		}
	}
}
