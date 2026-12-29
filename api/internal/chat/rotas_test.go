package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 041-A pelas rotas, contra o Postgres: 401, tenant, participação, direta, grupo, canal, mensagens e avisos.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

// mesa tem as pessoas ana, bia e caio no escritório A e beto no B; o token é o próprio nome.
type mesa struct {
	h        http.Handler
	pool     *pgxpool.Pool
	usuario  map[string]pgtype.UUID
	presenca *presencaFalsa
	ouvido   *ouvidoFalso
	falante  *falanteFalso
	dir      string // a pasta da mídia
}

func novaMesa(t *testing.T) mesa {
	t.Helper()
	pool := testebanco.Pool(t)
	m := mesa{pool: pool, usuario: map[string]pgtype.UUID{}, presenca: &presencaFalsa{}, ouvido: &ouvidoFalso{}, falante: &falanteFalso{}, dir: t.TempDir()}
	s := sessoesFalsas{}
	tenants := map[string]pgtype.UUID{"A": m.inserir(t, `INSERT INTO tenants (nome) VALUES ('A') RETURNING id`),
		"B": m.inserir(t, `INSERT INTO tenants (nome) VALUES ('B') RETURNING id`)}
	pessoas := [][3]string{{"ana", "Ana Paula", "A"}, {"bia", "Bia Souza", "A"}, {"caio", "Caio Lima", "A"}, {"beto", "Beto", "B"}}
	for _, p := range pessoas {
		m.usuario[p[0]] = m.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@teste.local', $2, 'atendente', 'x') RETURNING id`, tenants[p[2]], p[1])
		s[p[0]] = sessao.Identidade{TenantID: tenants[p[2]], UsuarioID: m.usuario[p[0]], Papel: sessao.Atendente}
	}
	painel := RotasPainel(s, pool, nomesDoBanco(pool), equipeDoBanco(pool), m.presenca) // spec 041-C
	arq, err := midia.New(pool, midia.Config{Dir: m.dir, ChaveURL: []byte("chave-de-teste-da-midia-32-bytes"), URLPublica: "http://teste"})
	if err != nil {
		t.Fatal(err)
	}
	painel = append(painel, RotasCapa(s, pool, nomesDoBanco(pool), arq)...)            // spec 041-B
	painel = append(painel, RotasAnexo(s, pool, nomesDoBanco(pool), arq, m.ouvido)...) // spec 063
	painel = append(painel, RotasVozCaco(s, pool, arq, m.falante)...)                  // spec 079
	painel = append(painel, RotasAgente(s, pool, nomesDoBanco(pool))...)               // spec 057
	m.h = servidor.New(pool, "teste", append(Rotas(s, pool, nomesDoBanco(pool)), painel...)...)
	return m
}

func nomesDoBanco(pool *pgxpool.Pool) Nomes {
	return func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		out := map[pgtype.UUID]string{}
		linhas, err := pool.Query(ctx, `SELECT id, nome FROM usuarios WHERE tenant_id = $1 AND id = ANY($2)`, tenant, ids)
		if err != nil {
			return nil, err
		}
		defer linhas.Close()
		for linhas.Next() {
			var id pgtype.UUID
			var nome string
			if err := linhas.Scan(&id, &nome); err != nil {
				return nil, err
			}
			out[id] = nome
		}
		return out, linhas.Err()
	}
}

func (m mesa) inserir(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := m.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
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

// grupo cria pela rota um grupo de quem com os participantes e devolve o id.
func (m mesa) grupo(t *testing.T, quem string, participantes ...string) string {
	t.Helper()
	ids := make([]string, 0, len(participantes))
	for _, p := range participantes {
		ids = append(ids, `"`+m.usuario[p].String()+`"`)
	}
	st, d := m.pedir(t, quem, http.MethodPost, "/v1/chat/conversas", `{"tipo":"grupo","nome":"Prazos","participantes":[`+strings.Join(ids, ",")+`]}`)
	if st != http.StatusCreated {
		t.Fatalf("criar grupo = %d %v", st, d)
	}
	return d["id"].(string)
}

func (m mesa) enviar(t *testing.T, quem, conversa, texto, idCliente string) (int, map[string]any) {
	t.Helper()
	corpo, _ := json.Marshal(map[string]string{"texto": texto, "idCliente": idCliente})
	return m.pedir(t, quem, http.MethodPost, "/v1/chat/conversas/"+conversa+"/mensagens", string(corpo))
}

// conversas devolve a lista de quem pediu, por id.
func (m mesa) conversas(t *testing.T, quem, consulta string) map[string]map[string]any {
	t.Helper()
	st, d := m.pedir(t, quem, http.MethodGet, "/v1/chat/conversas"+consulta, "")
	if st != http.StatusOK {
		t.Fatalf("listar = %d %v", st, d)
	}
	out := map[string]map[string]any{}
	for _, i := range d["itens"].([]any) {
		c := i.(map[string]any)
		out[c["id"].(string)] = c
	}
	return out
}

func TestChat_401(t *testing.T) {
	m := novaMesa(t)
	zero := "/v1/chat/conversas/00000000-0000-0000-0000-000000000000"
	for _, r := range [][2]string{{"GET", "/v1/chat/conversas"}, {"POST", "/v1/chat/conversas"}, {"GET", "/v1/chat/nao-lidas"}, {"GET", "/v1/chat/mencoes"},
		{"POST", "/v1/chat/diretas"}, {"POST", zero + "/lida"}, {"GET", zero + "/mensagens"}, {"POST", zero + "/mensagens"}} {
		if st, _ := m.pedir(t, "", r[0], r[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

// Riscos da spec: quem não participa (mesmo tenant) e o tenant B recebem 404 em toda rota da conversa.
func TestChat_SoParticipante(t *testing.T) {
	m := novaMesa(t)
	g := m.grupo(t, "ana", "bia")
	if st, d := m.enviar(t, "ana", g, "segredo do caso", "0193a5c0-0000-7000-8000-0000000000f1"); st != http.StatusCreated {
		t.Fatalf("enviar = %d %v", st, d)
	}
	for _, quem := range []string{"caio", "beto"} {
		if _, ok := m.conversas(t, quem, "")[g]; ok {
			t.Errorf("%s vê o grupo na lista", quem)
		}
		for _, r := range [][2]string{{"GET", "/mensagens"}, {"POST", "/lida"}} {
			if st, _ := m.pedir(t, quem, r[0], "/v1/chat/conversas/"+g+r[1], ""); st != http.StatusNotFound {
				t.Errorf("%s %s %s = %d, quero 404", quem, r[0], r[1], st)
			}
		}
		if st, _ := m.enviar(t, quem, g, "entrei?", "0193a5c0-0000-7000-8000-0000000000f2"); st != http.StatusNotFound {
			t.Errorf("%s enviando = %d, quero 404", quem, st)
		}
	}
	if st, d := m.pedir(t, "ana", http.MethodPost, "/v1/chat/diretas", `{"usuarioId":"`+m.usuario["beto"].String()+`"}`); st != http.StatusNotFound {
		t.Errorf("direta com gente do B = %d %v, quero 404", st, d)
	}
	if st, _ := m.pedir(t, "beto", http.MethodGet, "/v1/chat/nao-lidas", ""); st != http.StatusOK {
		t.Errorf("não lidas do B = %d", st)
	}
}
