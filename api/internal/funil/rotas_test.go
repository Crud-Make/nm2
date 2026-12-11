package funil

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 036-A pelas rotas: etapas de fábrica, quadro, busca, mover com corrida, ajuste das etapas, 401 e tenant.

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
	h       http.Handler
	pool    *pgxpool.Pool
	sessoes sessoesFalsas
	tenant  map[string]pgtype.UUID
}

// novaMesa monta as rotas com os escritórios a e b; "admin" é o admin do a.
func novaMesa(t *testing.T) mesa {
	t.Helper()
	pool := testebanco.Pool(t)
	m := mesa{pool: pool, tenant: map[string]pgtype.UUID{}}
	s := sessoesFalsas{}
	for _, token := range []string{"a", "b"} {
		m.tenant[token] = m.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		s[token] = sessao.Identidade{TenantID: m.tenant[token], UsuarioID: m.usuarioNovo(t, token), Papel: sessao.Atendente}
	}
	s["admin"] = sessao.Identidade{TenantID: m.tenant["a"], UsuarioID: m.usuarioNovo(t, "a"), Papel: sessao.Admin}
	m.sessoes = s
	m.h = servidor.New(pool, "teste", Rotas(s, pool, semRetornos)...)
	return m
}

func (m mesa) usuarioNovo(t *testing.T, token string) pgtype.UUID {
	t.Helper()
	return m.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Dra. Ana', 'atendente', 'x') RETURNING id`, m.tenant[token])
}

func (m mesa) inserir(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := m.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// lead grava um contato com conversa já triado como lead na etapa da chave.
func (m mesa) lead(t *testing.T, token, nome, telefone, chave string) string {
	t.Helper()
	m.pedir(t, token, http.MethodGet, "/v1/etapas-funil", "") // semeia as de fábrica
	c := m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', $2, $3) RETURNING id`,
		m.tenant[token], telefone, nome)
	m.inserir(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) VALUES ($1, $2, 'whatsapp', now()) RETURNING id`,
		m.tenant[token], c)
	m.inserir(t, `INSERT INTO contatos_funil (tenant_id, contato_id, triagem, etapa_id, etapa_desde)
		SELECT $1, $2, 'lead', id, now() FROM etapas_funil WHERE tenant_id = $1 AND chave = $3 RETURNING id`, m.tenant[token], c, chave)
	return c.String()
}

func (m mesa) etapa(t *testing.T, token, chave string) string {
	t.Helper()
	var id pgtype.UUID
	if err := m.pool.QueryRow(t.Context(), `SELECT id FROM etapas_funil WHERE tenant_id = $1 AND chave = $2`, m.tenant[token], chave).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id.String()
}

func (m mesa) pedir(t *testing.T, token, metodo, caminho, corpo string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func (m mesa) eventos(t *testing.T, token string) int {
	t.Helper()
	return testebanco.Eventos(t, m.pool, m.tenant[token], string(EventoEtapaMudou))
}

// colunas devolve, por chave da etapa, o total e os contatos dos cartões.
func (m mesa) colunas(t *testing.T, token, query string) map[string][2]any {
	t.Helper()
	st, d := m.pedir(t, token, http.MethodGet, "/v1/funil"+query, "")
	if st != http.StatusOK {
		t.Fatalf("quadro = %d %v", st, d)
	}
	out := map[string][2]any{}
	for _, c := range d["colunas"].([]any) {
		col := c.(map[string]any)
		var ids []string
		for _, k := range col["cartoes"].([]any) {
			ids = append(ids, k.(map[string]any)["contatoId"].(string))
		}
		out[col["etapa"].(map[string]any)["chave"].(string)] = [2]any{col["total"], ids}
	}
	return out
}

func TestFunil_401(t *testing.T) {
	m := novaMesa(t)
	for _, r := range [][2]string{{"GET", "/v1/etapas-funil"}, {"PUT", "/v1/etapas-funil"}, {"GET", "/v1/funil"},
		{"POST", "/v1/contatos/00000000-0000-0000-0000-000000000000/etapa-funil"}} {
		if st, _ := m.pedir(t, "", r[0], r[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

// Itens 1, 2 e 4: escritório novo vê as 5 de fábrica vazias, na ordem (cenário 32).
func TestFunil_PrimeiraExecucao(t *testing.T) {
	m := novaMesa(t)
	st, d := m.pedir(t, "a", http.MethodGet, "/v1/funil", "")
	if st != http.StatusOK || len(d["colunas"].([]any)) != 5 {
		t.Fatalf("quadro novo = %d %v, quero 5 colunas", st, d)
	}
	primeira := d["colunas"].([]any)[0].(map[string]any)
	if primeira["etapa"].(map[string]any)["rotulo"] != "Lead novo" || primeira["total"].(float64) != 0 {
		t.Errorf("primeira coluna = %v", primeira)
	}
}
