package controladoria

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 031-A pelas rotas: carteira, números do topo, nova pasta e arquivar.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type carteira struct {
	h      http.Handler
	pool   *pgxpool.Pool
	tenant map[string]pgtype.UUID
}

// novaCarteira monta as rotas com os escritórios a e b, cada um com a própria sessão.
func novaCarteira(t *testing.T) carteira {
	t.Helper()
	pool := testebanco.Pool(t)
	c := carteira{pool: pool, tenant: map[string]pgtype.UUID{}}
	s := sessoesFalsas{}
	for _, token := range []string{"a", "b"} {
		c.tenant[token] = c.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		s[token] = sessao.Identidade{TenantID: c.tenant[token], UsuarioID: c.usuario(t, token, "Ana"), Papel: sessao.Atendente}
	}
	c.h = servidor.New(pool, "teste", Rotas(s, pool, usuario.New(pool).Nomes)...)
	return c
}

func (c carteira) inserir(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (c carteira) usuario(t *testing.T, token, nome string) pgtype.UUID {
	t.Helper()
	return c.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', $2, 'atendente', 'x') RETURNING id`, c.tenant[token], nome)
}

func (c carteira) pedir(t *testing.T, token, metodo, caminho, corpo string, cabecalhos ...string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	for i := 0; i+1 < len(cabecalhos); i += 2 {
		r.Header.Set(cabecalhos[i], cabecalhos[i+1])
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func (c carteira) criar(t *testing.T, token, corpo string) string {
	t.Helper()
	st, p := c.pedir(t, token, http.MethodPost, "/v1/clientes", corpo)
	if st != http.StatusCreated {
		t.Fatalf("criar %s = %d %v", corpo, st, p)
	}
	return p["id"].(string)
}

func nomesDa(p map[string]any) []string {
	var nomes []string
	for _, i := range p["itens"].([]any) {
		nomes = append(nomes, i.(map[string]any)["nome"].(string))
	}
	return nomes
}

func TestClientes_401(t *testing.T) {
	c := novaCarteira(t)
	for _, p := range [][2]string{{http.MethodGet, "/v1/clientes"}, {http.MethodPost, "/v1/clientes"},
		{http.MethodGet, "/v1/clientes/resumo"}, {http.MethodDelete, "/v1/clientes/00000000-0000-0000-0000-000000000000"}} {
		if st, _ := c.pedir(t, "", p[0], p[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", p[0], p[1], st)
		}
	}
}

// Cenários 8, 10, 43 e 44: nasce em falta_documento, a mesma chave devolve a mesma pasta, dado errado é 422.
func TestClientes_CriarIdempotenteEValidado(t *testing.T) {
	c := novaCarteira(t)
	adv := c.usuario(t, "a", "Dra. Beatriz")
	corpo := `{"nome":" Maria Souza ","area":"previdenciario","cpfCnpj":"529.982.247-25","advogadoId":"` + adv.String() + `","nascimento":"1980-05-02"}`
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10"
	st, p := c.pedir(t, "a", http.MethodPost, "/v1/clientes", corpo, "Idempotency-Key", chave)
	if st != http.StatusCreated || p["nome"] != "Maria Souza" || p["status"] != "falta_documento" || p["cpfCnpj"] != "52998224725" ||
		p["advogado"].(map[string]any)["nome"] != "Dra. Beatriz" || p["estagiario"] != nil {
		t.Fatalf("criar = %d %v", st, p)
	}
	if st, de := c.pedir(t, "a", http.MethodPost, "/v1/clientes", corpo, "Idempotency-Key", chave); st != http.StatusCreated || de["id"] != p["id"] {
		t.Errorf("mesma chave = %d %v, quero a mesma pasta", st, de)
	}
	if st, de := c.pedir(t, "b", http.MethodPost, "/v1/clientes", `{"nome":"Outra","area":"civel"}`, "Idempotency-Key", chave); st != http.StatusCreated || de["id"] == p["id"] {
		t.Errorf("mesma chave em outro escritório = %d %v, quero pasta nova", st, de)
	}
	outro := c.usuario(t, "b", "Do B")
	for corpo, titulo := range map[string]string{
		`{"nome":"  ","area":"civel"}`:                                      tituloNomeVazio,
		`{"nome":"X","area":"tributario"}`:                                  tituloAreaInvalida,
		`{"nome":"X","area":"civel","cpfCnpj":"529.982.247-26"}`:            tituloDocInvalido,
		`{"nome":"X","area":"civel","nascimento":"02/05/1980"}`:             tituloDataInvalida,
		`{"nome":"X","area":"civel","advogadoId":"` + outro.String() + `"}`: tituloResponsavel,
	} {
		if st, e := c.pedir(t, "a", http.MethodPost, "/v1/clientes", corpo); st != http.StatusUnprocessableEntity || e["title"] != titulo {
			t.Errorf("%s = %d %v, quero 422 %q", corpo, st, e, titulo)
		}
	}
}

// Corpo fora do contrato é 400; grande demais, 413.
func TestClientes_CriarRecusaCorpoForaDoContrato(t *testing.T) {
	c := novaCarteira(t)
	corpo := `{"nome":"Maria","area":"civel"}`
	for _, corpo := range []string{`{`, `{"nome":"X","area":"civel","extra":1}`, `{"nome":"X","area":"civel","advogadoId":"x"}`} {
		if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/clientes", corpo); st != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", corpo, st)
		}
	}
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/clientes", corpo, "Idempotency-Key", "nao-uuid"); st != http.StatusBadRequest {
		t.Errorf("chave malformada = %d, quero 400", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/clientes", `{"nome":"`+strings.Repeat("x", 5000)+`"}`); st != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo grande = %d, quero 413", st)
	}
}

// Cenários 1, 4, 5, 6 e 14: ordem de nome, filtros, busca, página, números do topo e isolamento.
func TestClientes_CarteiraFiltraEIsola(t *testing.T) {
	c := novaCarteira(t)
	adv := c.usuario(t, "a", "Dr. Caio").String()
	c.criar(t, "a", `{"nome":"Carla","area":"civel","email":"CARLA@x.com"}`)
	c.criar(t, "a", `{"nome":"ana","area":"trabalhista","cpfCnpj":"52998224725","advogadoId":"`+adv+`"}`)
	bruno := c.criar(t, "a", `{"nome":"Bruno","area":"civel","numeroContrato":"CT-77"}`)
	if _, err := c.pool.Exec(t.Context(), `UPDATE clientes SET status = 'concluido' WHERE id = $1`, bruno); err != nil {
		t.Fatal(err)
	}
	c.criar(t, "b", `{"nome":"Aaron do B","area":"civel"}`)

	casos := map[string]string{
		"":                      "ana Bruno Carla",
		"?area=civel":           "Bruno Carla",
		"?status=concluido":     "Bruno",
		"?foco=ativas":          "ana Carla",
		"?advogado=" + adv:      "ana",
		"?busca=carla%40X":      "Carla",
		"?busca=529.982":        "ana",
		"?busca=ct-77":          "Bruno",
		"?porPagina=2&pagina=2": "Carla",
	}
	for q, quero := range casos {
		st, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes"+q, "")
		if got := strings.Join(nomesDa(p), " "); st != http.StatusOK || got != quero {
			t.Errorf("GET %q = %d %q, quero %q", q, st, got, quero)
		}
	}
	if _, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes?porPagina=2", ""); p["total"] != float64(3) || p["porPagina"] != float64(2) {
		t.Errorf("total da página = %v", p)
	}
	for _, q := range []string{"?area=" + strings.Repeat("x", 61), "?porPagina=51", "?pagina=0", "?foco=y", "?advogado=x"} {
		if st, _ := c.pedir(t, "a", http.MethodGet, "/v1/clientes"+q, ""); st != http.StatusBadRequest {
			t.Errorf("GET %s = %d, quero 400", q, st)
		}
	}
	if st, r := c.pedir(t, "a", http.MethodGet, "/v1/clientes/resumo", ""); st != http.StatusOK || r["total"] != float64(3) || r["ativas"] != float64(2) {
		t.Errorf("resumo = %d %v", st, r)
	}
}

// Cenário 12: excluir arquiva (some da lista, fica no banco); pasta do outro escritório é 404.
func TestClientes_ArquivarSomeDaCarteira(t *testing.T) {
	c := novaCarteira(t)
	id := c.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	if st, _ := c.pedir(t, "b", http.MethodDelete, "/v1/clientes/"+id, ""); st != http.StatusNotFound {
		t.Errorf("arquivar a do outro = %d, quero 404", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodDelete, "/v1/clientes/"+id, ""); st != http.StatusNoContent {
		t.Fatalf("arquivar = %d", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodDelete, "/v1/clientes/"+id, ""); st != http.StatusNotFound {
		t.Errorf("arquivar de novo = %d, quero 404", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodDelete, "/v1/clientes/nao-e-uuid", ""); st != http.StatusNotFound {
		t.Errorf("id malformado = %d, quero 404", st)
	}
	if _, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes", ""); len(p["itens"].([]any)) != 0 {
		t.Errorf("arquivada continua na carteira: %v", p)
	}
	var ficou bool
	if err := c.pool.QueryRow(t.Context(), `SELECT arquivado_em IS NOT NULL FROM clientes WHERE id = $1`, id).Scan(&ficou); err != nil || !ficou {
		t.Errorf("pasta arquivada no banco = %v %v", ficou, err)
	}
}

// "Valor e medição": pasta_criada sai uma vez por pasta nova, sem nome nem CPF; a repetição pela chave não emite.
func TestClientes_EventoPastaCriadaUmaVez(t *testing.T) {
	c := novaCarteira(t)
	var log bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	corpo := `{"nome":"Maria Souza","area":"civel","cpfCnpj":"52998224725"}`
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11"
	_, p := c.pedir(t, "a", http.MethodPost, "/v1/clientes", corpo, "Idempotency-Key", chave)
	c.pedir(t, "a", http.MethodPost, "/v1/clientes", corpo, "Idempotency-Key", chave)
	saida := log.String()
	if n := strings.Count(saida, EventoPastaCriada); n != 1 || !strings.Contains(saida, "cliente_id="+p["id"].(string)) ||
		!strings.Contains(saida, "tenant_id="+c.tenant["a"].String()) {
		t.Errorf("eventos = %d em %q, quero 1 com tenant e id", n, saida)
	}
	if strings.Contains(saida, "Maria") || strings.Contains(saida, "52998224725") {
		t.Errorf("evento com dado pessoal: %q", saida)
	}
	if n := testebanco.Eventos(t, c.pool, c.tenant["a"], EventoPastaCriada); n != 1 {
		t.Errorf("eventos %s no barramento = %d, quero 1", EventoPastaCriada, n)
	}
}
