package financeiro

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
	h                        http.Handler
	pool                     *pgxpool.Pool
	tenant, contato, cliente map[string]pgtype.UUID
	carteiro                 *carteiroFalso // a Meta da cobrança (038-D)
}

// novaMesa monta as rotas com os escritórios a e b; cada um tem atendente (a, b), admin (a-admin, b-admin),
// um contato do WhatsApp ligado a uma pasta de cliente.
func novaMesa(t *testing.T) mesa {
	t.Helper()
	pool := testebanco.Pool(t)
	m := mesa{pool: pool, tenant: map[string]pgtype.UUID{}, contato: map[string]pgtype.UUID{}, cliente: map[string]pgtype.UUID{},
		carteiro: &carteiroFalso{}}
	s := sessoesFalsas{}
	for _, e := range []string{"a", "b"} {
		m.tenant[e] = m.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		for token, papel := range map[string]sessao.Papel{e: sessao.Atendente, e + "-admin": sessao.Admin} {
			u := m.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
				VALUES ($1, uuidv7()::text || '@teste.local', 'Dra. Ana', $2, 'x') RETURNING id`, m.tenant[e], string(papel))
			s[token] = sessao.Identidade{TenantID: m.tenant[e], UsuarioID: u, Papel: papel}
		}
		m.contato[e] = m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
			VALUES ($1, 'whatsapp', '5511999990000', 'Maria Souza') RETURNING id`, m.tenant[e])
		m.cliente[e] = m.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Maria Souza') RETURNING id`, m.tenant[e])
		m.inserir(t, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`,
			m.tenant[e], m.cliente[e], m.contato[e])
	}
	m.h = servidor.New(pool, "teste", append(append(Rotas(s, pool), RotasCobranca(s, pool, m.carteiro)...), RotasComprovantes(s, pool, imagensFalsas{})...)...)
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

// novo cria um honorário no escritório do token e devolve a resposta.
func (m mesa) novo(t *testing.T, token, corpo string, cabecalhos ...string) map[string]any {
	t.Helper()
	escritorio := strings.TrimSuffix(token, "-admin")
	corpo = strings.Replace(corpo, "CONTATO", m.contato[escritorio].String(), 1)
	st, d := m.pedir(t, token, http.MethodPost, "/v1/honorarios", corpo, cabecalhos...)
	if st != http.StatusCreated {
		t.Fatalf("criar %s = %d %v", corpo, st, d)
	}
	return d
}

func parcelas(d map[string]any) []map[string]any {
	var out []map[string]any
	for _, p := range d["parcelas"].([]any) {
		out = append(out, p.(map[string]any))
	}
	return out
}

func (m mesa) eventos(t *testing.T, escritorio, nome string) int {
	t.Helper()
	return testebanco.Eventos(t, m.pool, m.tenant[escritorio], nome)
}
