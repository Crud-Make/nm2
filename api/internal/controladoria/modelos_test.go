package controladoria

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 031-C, parte 1, pelas rotas: modelos iniciais, Gerenciar Baremas só admin, tenant e cópia do base na pasta nova.

// novoBarema é a carteira com os escritórios a e b (atendentes) e os admins "adm" (de a) e "admb" (de b).
func novoBarema(t *testing.T) carteira {
	t.Helper()
	pool := testebanco.Pool(t)
	c := carteira{pool: pool, tenant: map[string]pgtype.UUID{}}
	s := sessoesFalsas{}
	for _, token := range []string{"a", "b"} {
		c.tenant[token] = c.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		s[token] = sessao.Identidade{TenantID: c.tenant[token], UsuarioID: c.usuario(t, token, "Ana"), Papel: sessao.Atendente}
		s["adm"+token] = sessao.Identidade{TenantID: c.tenant[token], UsuarioID: c.usuario(t, token, "Admin"), Papel: sessao.Admin}
	}
	c.h = servidor.New(pool, "teste", Rotas(s, pool, usuario.New(pool).Nomes)...)
	return c
}

func (c carteira) modelos(t *testing.T, token string) []any {
	t.Helper()
	st, p := c.pedir(t, token, http.MethodGet, "/v1/modelos-barema", "")
	if st != http.StatusOK {
		t.Fatalf("listar modelos = %d %v", st, p)
	}
	return p["modelos"].([]any)
}

func TestModelos_401(t *testing.T) {
	c := novoBarema(t)
	zero := "/v1/modelos-barema/00000000-0000-0000-0000-000000000000"
	for _, p := range [][2]string{{http.MethodGet, "/v1/modelos-barema"}, {http.MethodPost, "/v1/modelos-barema"},
		{http.MethodPatch, zero}, {http.MethodDelete, zero}} {
		if st, _ := c.pedir(t, "", p[0], p[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", p[0], p[1], st)
		}
	}
}

// Cenários 25 e 40: o escritório nasce com os 6 modelos; listar não semeia e a função não semeia duas vezes.
func TestModelos_SemeadosUmaVez(t *testing.T) {
	c := novoBarema(t)
	ms := c.modelos(t, "a")
	base := ms[0].(map[string]any)
	if len(ms) != 6 || base["nome"] != "Documentação Básica" || base["base"] != true || len(base["itens"].([]any)) != 4 {
		t.Fatalf("modelos iniciais = %v", ms)
	}
	if _, err := c.pool.Exec(t.Context(), `SELECT semear_modelos_barema($1)`, c.tenant["a"]); err != nil {
		t.Fatal(err)
	}
	if len(c.modelos(t, "a")) != 6 {
		t.Fatal("semear de novo duplicou os modelos")
	}
}

// Cenário 24: atendente lê e não escreve; o admin faz o CRUD; nome vazio é 400; a chave repetida devolve o mesmo.
const corpoPensao = `{"nome":"Pensão por Morte","area":"previdenciario","itens":["Certidão de óbito"," CNIS "]}`

func TestModelos_AtendenteNaoEscreve(t *testing.T) {
	c := novoBarema(t)
	for _, p := range [][3]string{{http.MethodPost, "/v1/modelos-barema", corpoPensao},
		{http.MethodPatch, "/v1/modelos-barema/00000000-0000-0000-0000-000000000000", corpoPensao},
		{http.MethodDelete, "/v1/modelos-barema/00000000-0000-0000-0000-000000000000", ""}} {
		if st, _ := c.pedir(t, "a", p[0], p[1], p[2]); st != http.StatusForbidden {
			t.Errorf("atendente %s = %d, quero 403", p[0], st)
		}
	}
}

func TestModelos_CorpoInvalido400(t *testing.T) {
	c := novoBarema(t)
	for _, ruim := range []string{`{"nome":"  ","itens":[]}`, `{"nome":"X","area":"tributario","itens":[]}`, `{"nome":"X","itens":[""]}`} {
		if st, _ := c.pedir(t, "adma", http.MethodPost, "/v1/modelos-barema", ruim); st != http.StatusBadRequest {
			t.Errorf("corpo %s = %d, quero 400", ruim, st)
		}
	}
}

func TestModelos_CRUDSoAdmin(t *testing.T) {
	c := novoBarema(t)
	corpo := corpoPensao
	chave := "0190a0b0-0000-7000-8000-000000000001"
	st, m := c.pedir(t, "adma", http.MethodPost, "/v1/modelos-barema", corpo, "Idempotency-Key", chave)
	if st != http.StatusCreated || m["itens"].([]any)[1] != "CNIS" || m["base"] != false {
		t.Fatalf("admin criar = %d %v", st, m)
	}
	if st, de := c.pedir(t, "adma", http.MethodPost, "/v1/modelos-barema", corpo, "Idempotency-Key", chave); st != http.StatusCreated || de["id"] != m["id"] {
		t.Errorf("repetir a chave = %d %v, quero o mesmo modelo", st, de)
	}
	id := m["id"].(string)
	if st, e := c.pedir(t, "adma", http.MethodPatch, "/v1/modelos-barema/"+id, `{"nome":"Pensão","itens":["A","B","C"]}`); st != http.StatusOK || len(e["itens"].([]any)) != 3 || e["base"] != false {
		t.Errorf("editar = %d %v", st, e)
	}
	baseID := c.modelos(t, "a")[0].(map[string]any)["id"].(string)
	if st, e := c.pedir(t, "adma", http.MethodPatch, "/v1/modelos-barema/"+baseID, `{"nome":"Básica","itens":["RG"]}`); st != http.StatusOK || e["base"] != true {
		t.Errorf("editar o base = %d %v, quero base true na resposta", st, e)
	}
	if st, _ := c.pedir(t, "adma", http.MethodDelete, "/v1/modelos-barema/"+id, ""); st != http.StatusNoContent {
		t.Errorf("apagar = %d", st)
	}
	if st, _ := c.pedir(t, "adma", http.MethodDelete, "/v1/modelos-barema/"+id, ""); st != http.StatusNotFound {
		t.Errorf("apagar de novo = %d, quero 404", st)
	}
	if len(c.modelos(t, "a")) != 6 {
		t.Error("apagar não tirou o modelo da lista")
	}
}

// Cenário 26: modelo sem itens é válido e lista com itens vazios.
func TestModelos_SemItens(t *testing.T) {
	c := novoBarema(t)
	st, m := c.pedir(t, "adma", http.MethodPost, "/v1/modelos-barema", `{"nome":"Vazio","itens":[]}`)
	if st != http.StatusCreated || len(m["itens"].([]any)) != 0 {
		t.Fatalf("modelo sem itens = %d %v", st, m)
	}
}

// Isolamento: o B não lê, não edita nem apaga modelo do A.
func TestModelos_TenantBNaoMexeNoA(t *testing.T) {
	c := novoBarema(t)
	_, m := c.pedir(t, "adma", http.MethodPost, "/v1/modelos-barema", `{"nome":"Só do A","itens":["X"]}`)
	id := m["id"].(string)
	for _, x := range c.modelos(t, "b") {
		if x.(map[string]any)["id"] == id {
			t.Fatal("tenant B listou modelo do A")
		}
	}
	if st, _ := c.pedir(t, "admb", http.MethodPatch, "/v1/modelos-barema/"+id, `{"nome":"Invadido","itens":[]}`); st != http.StatusNotFound {
		t.Errorf("B editou modelo do A: %d", st)
	}
	if st, _ := c.pedir(t, "admb", http.MethodDelete, "/v1/modelos-barema/"+id, ""); st != http.StatusNotFound {
		t.Errorf("B apagou modelo do A: %d", st)
	}
	if len(c.modelos(t, "a")) != 7 {
		t.Error("o modelo do A sumiu")
	}
}

// Cenário 11: a pasta nova nasce com os itens do base, só uma vez, e só no escritório dela.
func TestModelos_PastaNovaCopiaOBase(t *testing.T) {
	c := novoBarema(t)
	chave := "0190a0b0-0000-7000-8000-000000000002"
	st, p := c.pedir(t, "a", http.MethodPost, "/v1/clientes", `{"nome":"Maria","area":"civel"}`, "Idempotency-Key", chave)
	if st != http.StatusCreated {
		t.Fatalf("criar pasta = %d %v", st, p)
	}
	c.pedir(t, "a", http.MethodPost, "/v1/clientes", `{"nome":"Maria","area":"civel"}`, "Idempotency-Key", chave)
	var n, nb int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE tenant_id = $1 AND cliente_id = $2 AND modelo_nome = 'Documentação Básica'),
		count(*) FILTER (WHERE tenant_id <> $1) FROM itens_barema`, c.tenant["a"], p["id"]).Scan(&n, &nb)
	if err != nil || n != 4 || nb != 0 {
		t.Fatalf("itens copiados = %d, de outro escritório = %d, %v", n, nb, err)
	}
}
