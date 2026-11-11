package marketing

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 037-B pelas rotas: anotar, mover, conferir (quatro olhos), idempotência, evento, 401 e tenant.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type mesa struct {
	h      http.Handler
	pool   *pgxpool.Pool
	sessao sessoesFalsas
}

// novaMesa: no escritório A, ana e bia (atendentes) e chefe (admin); no B, uma atendente.
func novaMesa(t *testing.T) mesa {
	t.Helper()
	pool := testebanco.Pool(t)
	m := mesa{pool: pool, sessao: sessoesFalsas{}}
	tenantA, tenantB := m.inserir(t, `INSERT INTO tenants (nome) VALUES ('A') RETURNING id`), m.inserir(t, `INSERT INTO tenants (nome) VALUES ('B') RETURNING id`)
	for token, d := range map[string]struct {
		tenant pgtype.UUID
		papel  sessao.Papel
	}{"ana": {tenantA, sessao.Atendente}, "bia": {tenantA, sessao.Atendente}, "chefe": {tenantA, sessao.Admin}, "b": {tenantB, sessao.Atendente}} {
		u := m.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@teste.local', 'Pessoa', $2, 'x') RETURNING id`, d.tenant, string(d.papel))
		m.sessao[token] = sessao.Identidade{TenantID: d.tenant, UsuarioID: u, Papel: d.papel}
	}
	m.h = servidor.New(pool, "teste", Rotas(m.sessao, pool)...)
	return m
}

func (m mesa) inserir(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := m.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (m mesa) pedir(t *testing.T, token, metodo, caminho, corpo string, cabecalhos ...string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	for i := 0; i+1 < len(cabecalhos); i += 2 {
		r.Header.Set(cabecalhos[i], cabecalhos[i+1])
	}
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

// anotado cria o conteúdo por quem e o leva até a situação pedida pelo PATCH.
func (m mesa) anotado(t *testing.T, token string, ate ...string) string {
	t.Helper()
	st, d := m.pedir(t, token, http.MethodPost, "/v1/conteudos-marketing", `{"titulo":"Aposentadoria especial"}`)
	if st != http.StatusCreated {
		t.Fatalf("anotar = %d %v", st, d)
	}
	id := d["id"].(string)
	for _, s := range ate {
		if st, d := m.mover(t, token, id, s); st != http.StatusOK {
			t.Fatalf("mover para %s = %d %v", s, st, d)
		}
	}
	return id
}

func (m mesa) mover(t *testing.T, token, id, situacao string) (int, map[string]any) {
	t.Helper()
	return m.pedir(t, token, http.MethodPatch, "/v1/conteudos-marketing/"+id, `{"situacao":"`+situacao+`"}`)
}

func (m mesa) conferir(t *testing.T, token, id, corpo string) (int, map[string]any) {
	t.Helper()
	return m.pedir(t, token, http.MethodPost, "/v1/conteudos-marketing/"+id+"/conferir", corpo)
}

func TestConteudos_401(t *testing.T) {
	m := novaMesa(t)
	for _, c := range [][2]string{{http.MethodGet, "/v1/conteudos-marketing"}, {http.MethodPost, "/v1/conteudos-marketing"},
		{http.MethodPatch, "/v1/conteudos-marketing/" + uuidZero}, {http.MethodPost, "/v1/conteudos-marketing/" + uuidZero + "/conferir"}} {
		if st, _ := m.pedir(t, "", c[0], c[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d", c[0], c[1], st)
		}
	}
}

const uuidZero = "00000000-0000-0000-0000-000000000000"

// Cenário 11: nasce Ideia nos padrões; 15: campo de preço fora do contrato é 400; 22: lista fechada e link.
func TestAnotar(t *testing.T) {
	m := novaMesa(t)
	st, d := m.pedir(t, "ana", http.MethodPost, "/v1/conteudos-marketing", `{"titulo":"  Pensão por morte  ","tema":"INSS"}`)
	if st != http.StatusCreated || d["situacao"] != Ideia || d["canal"] != "instagram" || d["formato"] != "post" || d["titulo"] != "Pensão por morte" {
		t.Fatalf("anotar = %d %v", st, d)
	}
	for corpo, esperado := range map[string]int{
		`{"titulo":""}`:                         http.StatusUnprocessableEntity,
		`{"titulo":"x","canal":"orkut"}`:        http.StatusUnprocessableEntity,
		`{"titulo":"x","link":"javascript:1"}`:  http.StatusUnprocessableEntity,
		`{"titulo":"x","preco":"R$ 100"}`:       http.StatusBadRequest,
		`{"titulo":"x","oferta":"consulta 0"}`:  http.StatusBadRequest,
		`{"titulo":"x","link":"https://a.b/c"}`: http.StatusCreated,
	} {
		if st, d := m.pedir(t, "ana", http.MethodPost, "/v1/conteudos-marketing", corpo); st != esperado {
			t.Errorf("%s = %d %v, esperado %d", corpo, st, d, esperado)
		}
	}
}

// Cenário 21: a mesma Idempotency-Key devolve o mesmo conteúdo.
func TestAnotarIdempotente(t *testing.T) {
	m := novaMesa(t)
	chave := "0190f000-0000-7000-8000-000000000001"
	_, a := m.pedir(t, "ana", http.MethodPost, "/v1/conteudos-marketing", `{"titulo":"Um"}`, "Idempotency-Key", chave)
	_, b := m.pedir(t, "ana", http.MethodPost, "/v1/conteudos-marketing", `{"titulo":"Um"}`, "Idempotency-Key", chave)
	if a["id"] == nil || a["id"] != b["id"] {
		t.Fatalf("repetição criou outro: %v %v", a, b)
	}
	if _, l := m.pedir(t, "ana", http.MethodGet, "/v1/conteudos-marketing", ""); l["total"].(float64) != 1 {
		t.Fatalf("total = %v", l["total"])
	}
}

// Cenário 14: o PATCH nunca leva a publicado, nem de aguardando; transição fora da tabela é 422.
func TestMoverSemAtalho(t *testing.T) {
	m := novaMesa(t)
	id := m.anotado(t, "ana", EmProducao, AguardandoRevisao)
	if st, _ := m.mover(t, "ana", id, Publicado); st != http.StatusUnprocessableEntity {
		t.Fatalf("PATCH publicado = %d", st)
	}
	outro := m.anotado(t, "ana")
	if st, _ := m.mover(t, "ana", outro, AguardandoRevisao); st != http.StatusUnprocessableEntity {
		t.Fatalf("ideia → aguardando = %d", st)
	}
	if st, d := m.mover(t, "ana", outro, "rascunho"); st != http.StatusUnprocessableEntity {
		t.Fatalf("situação fora da lista = %d %v", st, d)
	}
}
