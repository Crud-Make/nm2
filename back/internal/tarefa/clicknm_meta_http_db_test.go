package tarefa

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 055-H pelas rotas: 401, criar e ver (201/200 com o histórico), 403 de quem não é dono, 422 com o campo no
// detail, 400 do filtro e do corpo vazio, pasta solta as metas e o tenant B (404).

type cenaMetas struct {
	h                 http.Handler
	c                 clicknm
	pool              *pgxpool.Pool
	pasta, meta, alvo string
}

// novaCenaMetas cria pela rota uma pasta, uma meta nela com um alvo número e uma atualização desse alvo.
func novaCenaMetas(t *testing.T) cenaMetas {
	t.Helper()
	pool := testebanco.Pool(t)
	c, b := novoClickNM(t, pool), novoClickNM(t, pool)
	s := sessoesFalsas{"admin": c.quem(), "outro": pessoa(t, pool, c.tenant, sessao.Atendente), "b": b.quem(),
		"gestor": pessoa(t, pool, c.tenant, sessao.Gestor)}
	k := cenaMetas{h: servidor.New(pool, "teste", RotasClickNMMetas(s, pool, equipeDoPool(pool))...), c: c, pool: pool}
	st, p := pedirCampos(t, k.h, "admin", http.MethodPost, "/v1/clicknm/metas/pastas", `{"nome": "2026"}`)
	if st != http.StatusCreated || p["ordem"] != float64(0) {
		t.Fatalf("criar pasta = %d %v", st, p)
	}
	k.pasta = p["id"].(string)
	st, m := pedirCampos(t, k.h, "admin", http.MethodPost, "/v1/clicknm/metas", `{"nome": "Receita", "pastaId": "`+k.pasta+`", "prazo": "2026-12-31"}`)
	if st != http.StatusCreated || m["prazo"] != "2026-12-31" || m["progresso"] != float64(0) {
		t.Fatalf("criar meta = %d %v", st, m)
	}
	k.meta = "/v1/clicknm/metas/" + m["id"].(string)
	st, a := pedirCampos(t, k.h, "admin", http.MethodPost, k.meta+"/alvos", `{"nome": "Faturar", "tipo": "numero", "alvo": 10}`)
	if st != http.StatusCreated || a["atual"] != float64(0) || a["historico"] != nil {
		t.Fatalf("criar alvo = %d %v", st, a)
	}
	k.alvo = "/v1/clicknm/metas/alvos/" + a["id"].(string)
	if st, a = pedirCampos(t, k.h, "admin", http.MethodPost, k.alvo+"/atualizar", `{"atual": 5}`); st != http.StatusOK || a["progresso"] != 0.5 {
		t.Fatalf("atualizar = %d %v", st, a)
	}
	return k
}

func TestRotasDasMetasCriarEVer(t *testing.T) {
	k := novaCenaMetas(t)
	if st, _ := pedirCampos(t, k.h, "", http.MethodGet, "/v1/clicknm/metas", ""); st != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d, quer 401", st)
	}
	st, v := pedirCampos(t, k.h, "admin", http.MethodGet, k.meta, "")
	if st != http.StatusOK || v["progresso"] != 0.5 || len(v["alvos"].([]any)[0].(map[string]any)["historico"].([]any)) != 1 {
		t.Fatalf("ver = %d %v", st, v)
	}
	if st, _ := pedirCampos(t, k.h, "admin", http.MethodDelete, "/v1/clicknm/metas/pastas/"+k.pasta, ""); st != http.StatusNoContent {
		t.Fatalf("apagar pasta = %d", st)
	}
	if _, l := pedirCampos(t, k.h, "admin", http.MethodGet, "/v1/clicknm/metas?semPasta=true", ""); len(l["itens"].([]any)) != 1 {
		t.Fatalf("a pasta apagada solta a meta: %v", l)
	}
}

func TestRotasDasMetasQuemMexeETenant(t *testing.T) {
	k := novaCenaMetas(t)
	for _, r := range [][3]string{
		{http.MethodPatch, k.meta, `{"nome": "X"}`}, {http.MethodDelete, k.meta, ""}, {http.MethodPost, k.alvo + "/atualizar", `{"atual": 1}`},
		{http.MethodPatch, k.alvo, `{"nome": "X"}`}, {http.MethodDelete, k.alvo, ""}, {http.MethodPost, k.meta + "/alvos", `{"nome": "A", "tipo": "sim_nao"}`},
	} {
		if st, _ := pedirCampos(t, k.h, "outro", r[0], r[1], r[2]); st != http.StatusForbidden {
			t.Errorf("outro em %s %s = %d, quer 403", r[0], r[1], st)
		}
		if st, _ := pedirCampos(t, k.h, "b", r[0], r[1], r[2]); st != http.StatusNotFound {
			t.Errorf("tenant B em %s %s = %d, quer 404", r[0], r[1], st)
		}
	}
}

func TestRotasDasMetasRecusam(t *testing.T) {
	k := novaCenaMetas(t)
	if st, e := pedirCampos(t, k.h, "admin", http.MethodPatch, k.alvo, `{"listaId": "`+k.c.lista.String()+`"}`); st != http.StatusUnprocessableEntity || e["detail"] != "listaId" {
		t.Fatalf("lista no alvo número = %d %v, quer 422 com listaId", st, e)
	}
	if st, _ := pedirCampos(t, k.h, "admin", http.MethodPatch, k.meta, `{}`); st != http.StatusBadRequest {
		t.Fatalf("PATCH vazio = %d, quer 400", st)
	}
	if st, _ := pedirCampos(t, k.h, "admin", http.MethodGet, "/v1/clicknm/metas?semPasta=true&pastaId="+k.pasta, ""); st != http.StatusBadRequest {
		t.Fatalf("semPasta com pastaId = %d, quer 400", st)
	}
}

// Pasta de metas: o atendente não muda nem apaga (403); o gestor muda.
func TestPastaDeMetasSoGestorEAdminMexem(t *testing.T) {
	k := novaCenaMetas(t)
	pasta := "/v1/clicknm/metas/pastas/" + k.pasta
	if st, _ := pedirCampos(t, k.h, "outro", http.MethodPatch, pasta, `{"nome": "X"}`); st != http.StatusForbidden {
		t.Errorf("atendente no PATCH da pasta = %d, quer 403", st)
	}
	if st, _ := pedirCampos(t, k.h, "outro", http.MethodDelete, pasta, ""); st != http.StatusForbidden {
		t.Errorf("atendente no DELETE da pasta = %d, quer 403", st)
	}
	if st, p := pedirCampos(t, k.h, "gestor", http.MethodPatch, pasta, `{"nome": "2027"}`); st != http.StatusOK || p["nome"] != "2027" {
		t.Errorf("gestor no PATCH da pasta = %d %v, quer 200", st, p)
	}
}

// O mesmo envio do atualizar com a mesma Idempotency-Key grava uma linha só no histórico.
func TestAtualizarAlvoComAMesmaChaveGravaUmaVez(t *testing.T) {
	k := novaCenaMetas(t)
	for range 2 {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, k.alvo+"/atualizar", strings.NewReader(`{"atual": 7}`))
		r.Header.Set("Cookie", sessao.NomeCookie+"=admin")
		r.Header.Set("Idempotency-Key", "0192f0c4-0000-7000-8000-0000000000aa")
		w := httptest.NewRecorder()
		k.h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("atualizar com chave = %d %s", w.Code, w.Body)
		}
	}
	var n int
	if err := k.pool.QueryRow(t.Context(), `SELECT count(*) FROM metas_alvos_historico WHERE tenant_id = $1 AND chave_idempotencia IS NOT NULL`,
		k.c.tenant).Scan(&n); err != nil || n != 1 {
		t.Fatalf("linhas com a chave = %d, %v; quer 1", n, err)
	}
}
