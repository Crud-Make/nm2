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

// Spec 031-C pelas rotas: modelos iniciais, Gerenciar Baremas só admin, cópia sem duplicar, marcar item e tenant.

// novoBarema é a carteira com os escritórios a e b (atendentes) e o admin "adm" do escritório a.
func novoBarema(t *testing.T) carteira {
	t.Helper()
	pool := testebanco.Pool(t)
	c := carteira{pool: pool, tenant: map[string]pgtype.UUID{}}
	s := sessoesFalsas{}
	for _, token := range []string{"a", "b"} {
		c.tenant[token] = c.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		s[token] = sessao.Identidade{TenantID: c.tenant[token], UsuarioID: c.usuario(t, token, "Ana"), Papel: sessao.Atendente}
	}
	c.tenant["adm"] = c.tenant["a"]
	s["adm"] = sessao.Identidade{TenantID: c.tenant["a"], UsuarioID: c.usuario(t, "a", "Admin"), Papel: sessao.Admin}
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

func TestBarema_401(t *testing.T) {
	c := novoBarema(t)
	zero := "00000000-0000-0000-0000-000000000000"
	for _, p := range [][2]string{{http.MethodGet, "/v1/modelos-barema"}, {http.MethodPost, "/v1/modelos-barema"},
		{http.MethodPatch, "/v1/modelos-barema/" + zero}, {http.MethodDelete, "/v1/modelos-barema/" + zero},
		{http.MethodGet, "/v1/clientes/" + zero + "/barema"}, {http.MethodPost, "/v1/clientes/" + zero + "/barema"},
		{http.MethodPatch, "/v1/itens-barema/" + zero}} {
		if st, _ := c.pedir(t, "", p[0], p[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", p[0], p[1], st)
		}
	}
}

// Cenários 24, 25 e 40: os 6 modelos nascem uma vez; criar, editar e apagar é só do admin.
func TestBarema_ModelosIniciaisEGerenciarSoAdmin(t *testing.T) {
	c := novoBarema(t)
	ms := c.modelos(t, "a")
	if len(ms) != 6 || ms[0].(map[string]any)["nome"] != "Documentação Básica" || ms[0].(map[string]any)["base"] != true ||
		len(ms[0].(map[string]any)["itens"].([]any)) != 4 {
		t.Fatalf("modelos iniciais = %v", ms)
	}
	if len(c.modelos(t, "a")) != 6 {
		t.Fatal("listar de novo semeou outra vez")
	}
	corpo := `{"nome":"Pensão por Morte","area":"previdenciario","itens":["Certidão de óbito"," CNIS "]}`
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/modelos-barema", corpo); st != http.StatusForbidden {
		t.Errorf("atendente criou modelo: %d", st)
	}
	st, m := c.pedir(t, "adm", http.MethodPost, "/v1/modelos-barema", corpo)
	if st != http.StatusCreated || m["itens"].([]any)[1] != "CNIS" {
		t.Fatalf("admin criar = %d %v", st, m)
	}
	if st, _ := c.pedir(t, "adm", http.MethodPost, "/v1/modelos-barema", `{"nome":"X","area":"tributario","itens":[]}`); st != http.StatusUnprocessableEntity {
		t.Errorf("área fora da lista = %d, quero 422", st)
	}
	id := m["id"].(string)
	if st, e := c.pedir(t, "adm", http.MethodPatch, "/v1/modelos-barema/"+id, `{"nome":"Pensão","itens":["A","B","C"]}`); st != http.StatusOK || len(e["itens"].([]any)) != 3 {
		t.Errorf("editar = %d %v", st, e)
	}
	if st, _ := c.pedir(t, "adm", http.MethodDelete, "/v1/modelos-barema/"+id, ""); st != http.StatusNoContent {
		t.Errorf("apagar = %d", st)
	}
	if st, _ := c.pedir(t, "adm", http.MethodDelete, "/v1/modelos-barema/"+id, ""); st != http.StatusNotFound {
		t.Errorf("apagar de novo = %d, quero 404", st)
	}
}

// Cenários 26, 27 e 28: copia em retrato, repetir não duplica, marcar guarda quem e conta recebidos.
func TestBarema_AtribuirEMarcar(t *testing.T) {
	c := novoBarema(t)
	pasta := c.criar(t, "a", `{"nome":"Maria","area":"previdenciario"}`)
	base := c.modelos(t, "a")[0].(map[string]any)["id"].(string)
	corpo := `{"modeloId":"` + base + `"}`
	for range 2 {
		if st, br := c.pedir(t, "a", http.MethodPost, "/v1/clientes/"+pasta+"/barema", corpo); st != http.StatusOK || br["total"] != 4.0 {
			t.Fatalf("atribuir = %d %v, quero 4 itens", st, br)
		}
	}
	if st, _ := c.pedir(t, "adm", http.MethodPatch, "/v1/modelos-barema/"+base, `{"nome":"Mudado","itens":["Só um"]}`); st != http.StatusOK {
		t.Fatalf("editar base = %d", st)
	}
	_, br := c.pedir(t, "a", http.MethodGet, "/v1/clientes/"+pasta+"/barema", "")
	item := br["itens"].([]any)[0].(map[string]any)
	if br["total"] != 4.0 || item["modeloNome"] != "Documentação Básica" || item["status"] != "pendente" {
		t.Fatalf("barema depois de editar o modelo = %v, quero o retrato", br)
	}
	caminho := "/v1/itens-barema/" + item["id"].(string)
	for range 2 {
		if st, _ := c.pedir(t, "a", http.MethodPatch, caminho, `{"status":"recebido"}`); st != http.StatusNoContent {
			t.Fatalf("marcar = %d", st)
		}
	}
	if st, _ := c.pedir(t, "a", http.MethodPatch, caminho, `{"status":"talvez"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("status inválido = %d, quero 422", st)
	}
	_, br = c.pedir(t, "a", http.MethodGet, "/v1/clientes/"+pasta+"/barema", "")
	item = br["itens"].([]any)[0].(map[string]any)
	if br["recebidos"] != 1.0 || item["atualizadoPor"].(map[string]any)["nome"] != "Ana" {
		t.Errorf("depois de marcar = %v", br)
	}
	var eventos int
	if err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2`,
		c.tenant["a"], EventoItemBaremaMarcado).Scan(&eventos); err != nil || eventos != 1 {
		t.Errorf("eventos de item marcado = %d, %v; quero 1 (marcar de novo não publica)", eventos, err)
	}
}

// Tenant B não vê, não atribui e não marca nada do A, nem usa modelo do A.
func TestBarema_TenantBNaoMexeNoA(t *testing.T) {
	c := novoBarema(t)
	pasta := c.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	base := c.modelos(t, "a")[0].(map[string]any)["id"].(string)
	_, br := c.pedir(t, "a", http.MethodPost, "/v1/clientes/"+pasta+"/barema", `{"modeloId":"`+base+`"}`)
	item := br["itens"].([]any)[0].(map[string]any)["id"].(string)
	if st, _ := c.pedir(t, "b", http.MethodGet, "/v1/clientes/"+pasta+"/barema", ""); st != http.StatusNotFound {
		t.Errorf("B leu o barema do A: %d", st)
	}
	if st, _ := c.pedir(t, "b", http.MethodPatch, "/v1/itens-barema/"+item, `{"status":"recebido"}`); st != http.StatusNotFound {
		t.Errorf("B marcou item do A: %d", st)
	}
	pastaB := c.criar(t, "b", `{"nome":"Bruno","area":"civel"}`)
	if st, _ := c.pedir(t, "b", http.MethodPost, "/v1/clientes/"+pastaB+"/barema", `{"modeloId":"`+base+`"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("B usou modelo do A: %d, quero 422", st)
	}
	if len(c.modelos(t, "b")) != 6 {
		t.Error("B não tem os próprios 6 modelos")
	}
}
