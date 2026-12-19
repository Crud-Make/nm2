package controladoria

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 092: pastas de clientes da Controladoria, o cliente dentro da pasta e o isolamento entre escritórios.

// comAdmin troca as rotas por outras em que "adm" é o admin do escritório a.
func (c *carteira) comAdmin(t *testing.T) {
	t.Helper()
	s := sessoesFalsas{}
	for _, token := range []string{"a", "b"} {
		s[token] = sessao.Identidade{TenantID: c.tenant[token], UsuarioID: c.usuario(t, token, "Bia"), Papel: sessao.Atendente}
	}
	s["adm"] = sessao.Identidade{TenantID: c.tenant["a"], UsuarioID: c.usuario(t, "a", "Caio"), Papel: sessao.Admin}
	c.tenant["adm"] = c.tenant["a"]
	c.h = servidor.New(c.pool, "teste", Rotas(s, c.pool, usuario.New(c.pool).Nomes)...)
}

func (c carteira) grupo(t *testing.T, token, nome string) string {
	t.Helper()
	st, g := c.pedir(t, token, http.MethodPost, "/v1/grupos-clientes", `{"nome":"`+nome+`"}`)
	if st != http.StatusCreated {
		t.Fatalf("criar pasta %s = %d %v", nome, st, g)
	}
	return g["id"].(string)
}

func contagemDe(t *testing.T, c carteira, token, id string) float64 {
	t.Helper()
	_, r := c.pedir(t, token, http.MethodGet, "/v1/grupos-clientes", "")
	for _, i := range r["itens"].([]any) {
		if g := i.(map[string]any); g["id"] == id {
			return g["clientes"].(float64)
		}
	}
	return -1
}

func TestGrupos092_CriarRepetidoEFiltrar(t *testing.T) {
	c := novaCarteira(t)
	prev := c.grupo(t, "a", "Previdenciários")
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/grupos-clientes", `{"nome":"previdenciários"}`); st != http.StatusConflict {
		t.Errorf("nome repetido = %d, quero 409", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/grupos-clientes", `{"nome":"  "}`); st != http.StatusUnprocessableEntity {
		t.Errorf("nome vazio = %d, quero 422", st)
	}
	c.grupo(t, "b", "Previdenciários") // outro escritório pode repetir o nome
	c.criar(t, "a", `{"nome":"Ana","area":"civel","grupoId":"`+prev+`"}`)
	c.criar(t, "a", `{"nome":"Bia","area":"civel"}`)
	st, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes?grupo="+prev, "")
	if st != http.StatusOK || !slices.Equal(nomesDa(p), []string{"Ana"}) || p["itens"].([]any)[0].(map[string]any)["grupoId"] != prev {
		t.Errorf("grupo=%s = %d %v, quero só Ana com grupoId", prev, st, p)
	}
	if n := contagemDe(t, c, "a", prev); n != 1 {
		t.Errorf("contagem da pasta = %v, quero 1", n)
	}
}

func TestGrupos092_OutroEscritorio(t *testing.T) {
	c := novaCarteira(t)
	doB := c.grupo(t, "b", "Do B")
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/clientes", `{"nome":"Ana","area":"civel","grupoId":"`+doB+`"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("criar cliente na pasta do B = %d, quero 422", st)
	}
	ana := c.criar(t, "a", `{"nome":"Ana","area":"civel"}`)
	if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+ana, `{"grupoId":"`+doB+`"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("mover para a pasta do B = %d, quero 422", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/grupos-clientes/"+doB, `{"nome":"X"}`); st != http.StatusNotFound {
		t.Errorf("renomear pasta do B = %d, quero 404", st)
	}
	if _, r := c.pedir(t, "a", http.MethodGet, "/v1/grupos-clientes", ""); len(r["itens"].([]any)) != 0 {
		t.Errorf("A vê pasta do B: %v", r)
	}
}

func TestGrupos092_RenomearMoverEApagar(t *testing.T) {
	c := novaCarteira(t)
	c.comAdmin(t)
	prev := c.grupo(t, "a", "Prev")
	ana := c.criar(t, "a", `{"nome":"Ana","area":"civel"}`)
	if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+ana, `{"grupoId":"`+prev+`"}`); st != http.StatusOK {
		t.Fatalf("mover = %d, quero 200", st)
	}
	if st, g := c.pedir(t, "a", http.MethodPatch, "/v1/grupos-clientes/"+prev, `{"nome":"Previdenciários"}`); st != http.StatusOK || g["nome"] != "Previdenciários" {
		t.Errorf("renomear = %d %v", st, g)
	}
	if n := contagemDe(t, c, "a", prev); n != 1 {
		t.Errorf("renomear tirou o cliente: contagem %v", n)
	}
	if st, _ := c.pedir(t, "a", http.MethodDelete, "/v1/grupos-clientes/"+prev, ""); st != http.StatusForbidden {
		t.Errorf("atendente apagando = %d, quero 403", st)
	}
	if st, _ := c.pedir(t, "b", http.MethodDelete, "/v1/grupos-clientes/"+prev, ""); st != http.StatusForbidden {
		t.Errorf("atendente do B apagando = %d, quero 403", st)
	}
	if st, _ := c.pedir(t, "adm", http.MethodDelete, "/v1/grupos-clientes/"+prev, ""); st != http.StatusNoContent {
		t.Fatalf("admin apagando = %d, quero 204", st)
	}
	st, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes", "")
	if st != http.StatusOK || !slices.Equal(nomesDa(p), []string{"Ana"}) || p["itens"].([]any)[0].(map[string]any)["grupoId"] != nil {
		t.Errorf("depois de apagar a pasta = %d %v, quero Ana sem pasta", st, p)
	}
}
