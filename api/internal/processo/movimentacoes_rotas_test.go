package processo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Cenários da parte B da spec 004 pela rota: 401, 404 entre escritórios, sem cliente, ligar e trocar o cliente.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type caixa struct {
	h    http.Handler
	pool *pgxpool.Pool
}

func novaCaixa(t *testing.T, pool *pgxpool.Pool, tokens map[string]pgtype.UUID) caixa {
	t.Helper()
	s := sessoesFalsas{}
	for token, tenant := range tokens {
		s[token] = sessao.Identidade{TenantID: tenant, UsuarioID: novoUsuario(t, pool, tenant), Papel: sessao.Atendente}
	}
	rotas := append(Rotas(s, pool, filaDeTeste(t, pool)), contato.Rotas(s, pool)...)
	return caixa{h: servidor.New(pool, "teste", rotas...), pool: pool}
}

// novoUsuario é o atendente da sessão falsa: a movimentação manual e a correção gravam quem fez.
func novoUsuario(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	email := "atendente-" + tenant.String() + "@exemplo.invalid"
	if err := usuario.Criar(t.Context(), pool, tenant, usuario.Novo{Email: email, Nome: "Atendente", Papel: sessao.Atendente, Senha: "senha-de-teste-123"}); err != nil {
		t.Fatal(err)
	}
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), "SELECT id FROM usuarios WHERE tenant_id = $1 AND email = $2", tenant, email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// filaDeTeste só insere: o job movimentacao.ler fica na fila para o teste conferir.
func filaDeTeste(t *testing.T, pool *pgxpool.Pool) *river.Client[pgx.Tx] {
	t.Helper()
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return fila
}

func (c caixa) pedir(t *testing.T, token, metodo, caminho, corpo string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func novoContato(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome string) string {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(),
		`INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', $2, $3) RETURNING id`,
		tenant, nome, nome).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id.String()
}

func TestRotasMovimentacoes_401(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novaCaixa(t, pool, nil)
	for _, p := range [][2]string{
		{http.MethodGet, "/v1/movimentacoes"}, {http.MethodGet, "/v1/movimentacoes/" + "00000000-0000-0000-0000-000000000000"},
		{http.MethodPut, "/v1/processos/" + "00000000-0000-0000-0000-000000000000" + "/contato"}, {http.MethodGet, "/v1/contatos?busca=ana"},
	} {
		if st, _ := c.pedir(t, "", p[0], p[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", p[0], p[1], st)
		}
	}
}

func TestRotasMovimentacoes_SemClienteLigarETrocar(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	p1, _, err := lerEmail(t, pool, tenant, cnjAleatorio(t), "e1")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := lerEmail(t, pool, tenant, cnjAleatorio(t), "e2"); err != nil {
		t.Fatal(err)
	}
	ana, bia := novoContato(t, pool, tenant, "Ana Souza"), novoContato(t, pool, tenant, "Bia_100%")

	if st, corpo := c.pedir(t, "a", http.MethodGet, "/v1/movimentacoes?semCliente=1", ""); st != 200 || len(corpo["itens"].([]any)) != 2 {
		t.Fatalf("sem cliente = %d %v, quero 2 itens", st, corpo)
	}
	url := "/v1/processos/" + p1.String() + "/contato"
	st, corpo := c.pedir(t, "a", http.MethodPut, url, `{"contatoId":"`+ana+`"}`)
	if st != 200 || corpo["cliente"].(map[string]any)["nome"] != "Ana Souza" {
		t.Fatalf("ligar = %d %v, quero 200 com Ana", st, corpo)
	}
	if st, corpo := c.pedir(t, "a", http.MethodGet, "/v1/movimentacoes?semCliente=1", ""); st != 200 || len(corpo["itens"].([]any)) != 1 {
		t.Errorf("depois de ligar, sem cliente = %d %v, quero 1 item", st, corpo)
	}
	c.pedir(t, "a", http.MethodPut, url, `{"contatoId":"`+bia+`"}`) // trocar o cliente
	_, todas := c.pedir(t, "a", http.MethodGet, "/v1/movimentacoes", "")
	nomes := map[string]bool{}
	for _, it := range todas["itens"].([]any) {
		if cl, ok := it.(map[string]any)["cliente"].(map[string]any); ok {
			nomes[cl["nome"].(string)] = true
		}
	}
	if len(nomes) != 1 || !nomes["Bia_100%"] {
		t.Errorf("depois de trocar, clientes = %v, quero só Bia", nomes)
	}
}

func TestRotasMovimentacoes_CursorEBusca(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	novoContato(t, pool, tenant, "Bia_100%")
	novoContato(t, pool, tenant, "Ana Souza")
	if st, _ := c.pedir(t, "a", http.MethodGet, "/v1/movimentacoes?cursor=adulterado", ""); st != http.StatusBadRequest {
		t.Errorf("cursor adulterado = %d, quero 400", st)
	}
	buscas := map[string]int{"a": 400, "bia": 200, "x": 400, "B_a": 200, "00%25": 200}
	for busca, quero := range buscas {
		if st, _ := c.pedir(t, "a", http.MethodGet, "/v1/contatos?busca="+busca, ""); st != quero {
			t.Errorf("busca %q = %d, quero %d", busca, st, quero)
		}
	}
	if _, corpo := c.pedir(t, "a", http.MethodGet, "/v1/contatos?busca=B_a", ""); len(corpo["itens"].([]any)) != 0 {
		t.Errorf("busca com _ virou curinga: %v", corpo)
	}
	if _, corpo := c.pedir(t, "a", http.MethodGet, "/v1/contatos?busca=00%25", ""); len(corpo["itens"].([]any)) != 1 {
		t.Errorf("busca com %% literal não achou o contato: %v", corpo)
	}
}

func TestRotasMovimentacoes_OutroTenant404(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": a, "b": b})
	proc, _, err := lerEmail(t, pool, a, cnjAleatorio(t), "ea")
	if err != nil {
		t.Fatal(err)
	}
	var mov pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT id FROM movimentacoes WHERE tenant_id = $1`, a).Scan(&mov); err != nil {
		t.Fatal(err)
	}
	contatoB, contatoA := novoContato(t, pool, b, "Bia"), novoContato(t, pool, a, "Ana")
	if st, _ := c.pedir(t, "b", http.MethodGet, "/v1/movimentacoes/"+mov.String(), ""); st != http.StatusNotFound {
		t.Errorf("ver de outro tenant = %d, quero 404", st)
	}
	if st, corpo := c.pedir(t, "b", http.MethodGet, "/v1/movimentacoes", ""); st != 200 || len(corpo["itens"].([]any)) != 0 {
		t.Errorf("lista de outro tenant = %d %v, quero vazia", st, corpo)
	}
	url := "/v1/processos/" + proc.String() + "/contato"
	if st, _ := c.pedir(t, "b", http.MethodPut, url, `{"contatoId":"`+contatoB+`"}`); st != http.StatusNotFound {
		t.Errorf("ligar processo de outro tenant = %d, quero 404", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodPut, url, `{"contatoId":"`+contatoB+`"}`); st != http.StatusNotFound {
		t.Errorf("ligar a contato de outro tenant = %d, quero 404", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodPut, url, `{"contatoId":"`+contatoA+`"}`); st != 200 {
		t.Errorf("ligar ao contato do próprio tenant = %d, quero 200", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodGet, "/v1/movimentacoes/"+mov.String(), ""); st != 200 {
		t.Errorf("ver do próprio tenant = %d, quero 200", st)
	}
}
