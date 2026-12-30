package orquestrador

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/pesquisas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 115, item 11: só a direção do próprio escritório vê, da mais nova para a mais antiga, o tema ou o motivo.
func TestPesquisas_SoADirecaoDoEscritorioVe(t *testing.T) {
	a := novoInterno(t)
	e, outro := a.equipe(t), a.equipe(t)
	a.encher(t, e, 100, "now() - interval '1 day'")
	ps := a.pedidosNovos(t, e, 2)
	if ok, err := a.n.navegador().reservarPesquisa(t.Context(), ps[0], "teto do INSS"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	a.n.navegador().recusar(t.Context(), ps[1], motivoFalha, nil)
	h := pesquisas.Rotas(validadorDeTeste{
		"admin":  {TenantID: e.tenant, UsuarioID: e.outro, Papel: sessao.Admin},
		"atende": {TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Atendente},
		"alheio": {TenantID: outro.tenant, UsuarioID: outro.usuario, Papel: sessao.Admin},
	}, a.pool, a.n.pessoas.Donos.Nomes)[0].Handler
	listar := func(token string) (int, []pesquisas.Pesquisa) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/caco/pesquisas", nil)
		if token != "" {
			r.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		w := httptest.NewRecorder()
		h(w, r)
		var corpo struct{ Itens []pesquisas.Pesquisa }
		if w.Code == http.StatusOK && json.Unmarshal(w.Body.Bytes(), &corpo) != nil {
			t.Fatal(w.Body)
		}
		return w.Code, corpo.Itens
	}
	for token, quer := range map[string]int{"": http.StatusUnauthorized, "atende": http.StatusForbidden} {
		if c, _ := listar(token); c != quer {
			t.Errorf("%q: %d, quer %d", token, c, quer)
		}
	}
	if c, itens := listar("alheio"); c != http.StatusOK || itens == nil || len(itens) != 0 {
		t.Errorf("outro escritório: %d %+v, quer 200 e lista vazia", c, itens)
	}
	c, itens := listar("admin")
	if c != http.StatusOK || len(itens) != 100 {
		t.Fatalf("admin: %d, %d itens", c, len(itens))
	}
	recusada, saiu := itens[0], itens[1]
	if recusada.ID != ps[1].ID.String() || recusada.Resultado != internetRecusada || recusada.Motivo != motivoFalha || recusada.Tema != "" || recusada.Quem != "Bia" {
		t.Errorf("recusada = %+v", recusada)
	}
	if saiu.ID != ps[0].ID.String() || saiu.Tema != "teto do INSS" || saiu.Motivo != "" || saiu.Fontes == nil {
		t.Errorf("saiu = %+v", saiu)
	}
	if slices.ContainsFunc(itens, func(p pesquisas.Pesquisa) bool { return p.CriadaEm.IsZero() }) {
		t.Error("pesquisa sem data")
	}
}
