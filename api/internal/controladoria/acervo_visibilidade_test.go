package controladoria

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// semTravadas é o escritório sem tarefa de cliente travado; com ela, o teste é do cmd/nm, que liga a trava de verdade.
func semTravadas(context.Context, sessao.Identidade) ([]string, error) { return nil, nil }

// Spec 092, regra 1: busca, vínculo e histórico importado só entregam a fonte que quem pede vê.
func TestAcervo_SoAFonteQueQuemPedeVe(t *testing.T) {
	c := novaCarteira(t)
	a := c.tenant["a"]
	cli := c.criar(t, "a", `{"nome":"Cliente Teste","area":"civel"}`)
	u := c.usuario(t, "a", "Autora")
	fonte := func(nome, marcas string) pgtype.UUID {
		return c.inserir(t, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por, texto, cliente_id, restrita_direcao, areas)
			SELECT $1, $2, 'documento', $2, $3, 'conteudo', $4, $5 = 'direcao', CASE WHEN $5 = 'financeiro' THEN '{financeiro}'::text[] ELSE '{}' END
			RETURNING id`, a, nome, u, cli, marcas)
	}
	fonte("aberta", "")
	restrita, area := fonte("restrita", "direcao"), fonte("da area", "financeiro")
	s := sessoesFalsas{
		"sem":   {TenantID: a, UsuarioID: u, Papel: sessao.Atendente},
		"outra": {TenantID: a, UsuarioID: u, Papel: sessao.Gestor, Areas: []string{"comercial"}},
		"com":   {TenantID: a, UsuarioID: u, Papel: sessao.Atendente, Areas: []string{"financeiro"}},
		"adm":   {TenantID: a, UsuarioID: u, Papel: sessao.Admin},
	}
	c.h = servidor.New(c.pool, "teste", append(RotasPasta077(s, c.pool, nil, nil), RotasAcervo(s, c.pool, semTravadas)...)...)
	quer := map[string][]string{"sem": {"aberta"}, "outra": {"aberta"}, "com": {"aberta", "da area"}, "adm": {"aberta", "da area", "restrita"}}
	for token, nomes := range quer {
		for _, rota := range []string{"/acervo", "/acervo?q=conteudo", "/historico-importado"} {
			st, p := c.pedir(t, token, http.MethodGet, "/v1/clientes/"+cli+rota, "")
			if st != http.StatusOK {
				t.Fatalf("%s %s = %d %v", token, rota, st, p)
			}
			if tem := nomesDa(p); !slices.Equal(slices.Sorted(slices.Values(tem)), nomes) {
				t.Errorf("%s %s = %v, quero %v", token, rota, tem, nomes)
			}
		}
	}
	for _, v := range []struct {
		token string
		fonte pgtype.UUID
		st    int
	}{{"sem", restrita, 404}, {"sem", area, 404}, {"com", restrita, 404}, {"com", area, 204}, {"adm", restrita, 204}, {"", area, 401}} {
		if st, p := c.pedir(t, v.token, http.MethodPut, "/v1/clientes/"+cli+"/acervo/"+v.fonte.String(), `{}`); st != v.st {
			t.Errorf("vincular como %q = %d %v, quero %d", v.token, st, p, v.st)
		}
	}
	var id pgtype.UUID
	_ = id.Scan(cli)
	if err := VincularFonte(t.Context(), c.pool, s["sem"], id, restrita, pgtype.UUID{}, Autor{Caco: true}); !errors.Is(err, ErrFonteNaoEncontrada) {
		t.Errorf("Caco vinculou para quem não vê: %v", err)
	}
}

// Spec 116, item 1a: a busca do acervo, a mesma do Caco, não mostra a quem não é da direção a fonte de cliente travado.
func TestAcervo_SemFonteDeClienteTravado(t *testing.T) {
	c := novaCarteira(t)
	a := c.tenant["a"]
	u := c.usuario(t, "a", "Autora")
	var pasta pgtype.UUID
	_ = pasta.Scan(c.criar(t, "a", `{"nome":"Cliente Teste","area":"civel"}`))
	travado := c.inserir(t, `INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'Travado Teste', false) RETURNING id`, a)
	c.inserir(t, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por, texto, cliente_id)
		VALUES ($1, 'do travado', 'documento', 'h1', $2, 'conteudo', $3) RETURNING id`, a, u, travado)
	c.inserir(t, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, hash_conteudo, criada_por, texto)
		VALUES ($1, 'solta', 'documento', 'h2', $2, 'conteudo') RETURNING id`, a, u)
	for papel, quer := range map[sessao.Papel][]string{sessao.Atendente: {"solta"}, sessao.Gestor: {"solta"}, sessao.Admin: {"do travado", "solta"}} {
		fs, _, err := BuscarAcervo(t.Context(), c.pool, semTravadas, sessao.Identidade{TenantID: a, UsuarioID: u, Papel: papel}, pasta, "conteudo")
		nomes := []string{}
		for _, f := range fs {
			nomes = append(nomes, f.Nome)
		}
		if slices.Sort(nomes); err != nil || !slices.Equal(nomes, quer) {
			t.Errorf("%s: %v (%v), quer %v", papel, nomes, err, quer)
		}
	}
}
