package controladoria

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Cliente travado: nada se vincula nem se lê; autorizado pelo gestor, o que aguardava é vinculado e fica no histórico.
func TestProcessamento_TravadoNaoProcessaAutorizadoProcessa(t *testing.T) {
	c := novaCarteira(t)
	a := c.tenant["a"]
	cli := c.criar(t, "a", `{"nome":"Josefa Pereira Castro","area":"civel"}`)
	var id pgtype.UUID
	_ = id.Scan(cli)
	u := c.usuario(t, "a", "Gestora")
	fonte := c.inserir(t, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por)
		VALUES ($1, 'Drive · JOSEFA PEREIRA CASTRO/rg.pdf', 'documento', 'h1', $2) RETURNING id`, a, u)
	if err := AlterarProcessamento(t.Context(), c.pool, a, id, false, Autor{UsuarioID: u}); err != nil {
		t.Fatal(err)
	}
	if n, err := VincularImportados(t.Context(), c.pool, a, id, Autor{Caco: true}); err != nil || n != 0 {
		t.Fatalf("travado vinculou %d, %v", n, err)
	}
	if err := VincularFonte(t.Context(), c.pool, sessao.Identidade{TenantID: a}, id, fonte, pgtype.UUID{}, Autor{Caco: true}); !errors.Is(err, ErrProcessamentoTravado) {
		t.Fatalf("travado: VincularFonte = %v", err)
	}
	if err := AlterarProcessamento(t.Context(), c.pool, a, id, true, Autor{UsuarioID: u}); err != nil {
		t.Fatal(err)
	}
	var vinculada bool
	if err := c.pool.QueryRow(t.Context(), `SELECT cliente_id = $2 FROM fontes_conhecimento WHERE id = $1`, fonte, id).Scan(&vinculada); err != nil || !vinculada {
		t.Fatalf("autorizado não vinculou o que aguardava: %v %v", vinculada, err)
	}
	var n int
	_ = c.pool.QueryRow(t.Context(), `SELECT count(*) FROM clientes_historico WHERE cliente_id = $1 AND autor_id = $2
		AND acao IN ('processamento_travado', 'processamento_autorizado')`, id, u).Scan(&n)
	if n != 2 {
		t.Fatalf("histórico com %d registros, quero 2", n)
	}
}

// Rota: sem sessão 401, atendente 403, gestor de outro escritório 404, gestor do escritório 200.
func TestProcessamento_Rota(t *testing.T) {
	c := novaCarteira(t)
	cli := c.criar(t, "a", `{"nome":"Cliente Teste","area":"civel"}`)
	caminho := "/v1/clientes/" + cli + "/processamento"
	s := sessoesFalsas{
		"a":  {TenantID: c.tenant["a"], UsuarioID: c.usuario(t, "a", "Ana"), Papel: sessao.Atendente},
		"ga": {TenantID: c.tenant["a"], UsuarioID: c.usuario(t, "a", "Gê"), Papel: sessao.Gestor},
		"gb": {TenantID: c.tenant["b"], UsuarioID: c.usuario(t, "b", "Bê"), Papel: sessao.Gestor},
	}
	c.h = servidor.New(c.pool, "teste", Rotas(s, c.pool, usuario.New(c.pool).Nomes)...)
	for token, quer := range map[string]int{"": 401, "a": 403, "gb": 404, "ga": 200} {
		if st, _ := c.pedir(t, token, http.MethodPut, caminho, `{"autorizado":false}`); st != quer {
			t.Errorf("token %q = %d, quero %d", token, st, quer)
		}
	}
	if _, p := c.pedir(t, "ga", http.MethodGet, "/v1/clientes/"+cli, ""); p["processamentoAutorizado"] != false {
		t.Errorf("pasta não mostra a trava: %v", p["processamentoAutorizado"])
	}
}
