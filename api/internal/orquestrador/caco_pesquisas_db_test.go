package orquestrador

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/pesquisas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// doDocumento grava uma pesquisa feita fora do chat; pessoa inválida é a que o agente pediu.
func (a ambienteInterno) doDocumento(t *testing.T, e equipeInterna, origem string, pessoa pgtype.UUID, quando string) {
	t.Helper()
	if _, err := a.pool.Exec(t.Context(), `INSERT INTO pesquisas_web_documentos (tenant_id, usuario_id, origem, onde, termos, resultado, custo_centavos, criada_em)
		VALUES ($1, $2, $3, 'teste', '{"prazo [CPF_0001]"}', 'ok', 1.5, `+quando+`)`, e.tenant, pessoa, origem); err != nil {
		t.Fatal(err)
	}
}

// Item 12b: com o registro em volta do modelo, a do chat continua com uma linha só, a dela.
func TestPesquisas_ADoChatNaoDuplica(t *testing.T) {
	a := novoInterno(t, iateste.Passo{Resposta: ia.Resposta{Texto: "É R$ 8.157,41.", Citacoes: []ia.Citacao{{URL: paginaTeto, Titulo: "Teto"}}}})
	e := a.equipe(t)
	p := a.pedidosNovos(t, e, 1)[0]
	n := a.n.navegador()
	n.modelo = pesquisas.Registrar(n.modelo, a.pool, func(context.Context, pgtype.UUID, []string) ([]string, error) { return nil, nil })
	if ok, err := n.reservarPesquisa(t.Context(), p, "teto do INSS"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	n.chamarInternet(t.Context(), p, "teto do INSS", false)
	itens, err := pesquisas.Listar(t.Context(), a.pool, a.n.pessoas.Donos.Nomes, e.tenant)
	if err != nil || len(itens) != 1 || itens[0].Origem != "chat" || itens[0].Resultado != internetOK {
		t.Errorf("lista = %+v, %v; quer só a do chat", itens, err)
	}
}

// Spec 115, itens 11 e 12b: só a direção do próprio escritório vê, da mais nova para a mais antiga, as do chat e as dos documentos
// juntas, com o tema, os termos ou o motivo.
func TestPesquisas_SoADirecaoDoEscritorioVe(t *testing.T) {
	a := novoInterno(t)
	e, outro := a.equipe(t), a.equipe(t)
	a.encher(t, e, 100, "now() - interval '1 day'")
	ps := a.pedidosNovos(t, e, 2)
	if ok, err := a.n.navegador().reservarPesquisa(t.Context(), ps[0], "teto do INSS"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	a.n.navegador().recusar(t.Context(), ps[1], motivoFalha, nil)
	a.doDocumento(t, e, "minutonm", pgtype.UUID{}, "now() + interval '1 minute'")
	a.doDocumento(t, e, "producao", e.usuario, "now() - interval '1 hour'")
	h := pesquisas.Rotas(validadorDeTeste{
		"admin":  {TenantID: e.tenant, UsuarioID: e.outro, Papel: sessao.Admin},
		"atende": {TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Atendente},
		"gere":   {TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Gestor},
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
	for token, quer := range map[string]int{"": http.StatusUnauthorized, "atende": http.StatusForbidden, "gere": http.StatusForbidden} {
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
	doAgente, recusada, saiu, daPessoa, antiga := itens[0], itens[1], itens[2], itens[3], itens[4]
	if doAgente.Origem != "minutonm" || doAgente.Quem != "Agente de IA" || !slices.Equal(doAgente.Termos, []string{"prazo [CPF_0001]"}) || doAgente.Tema != "" {
		t.Errorf("a do MinutoNM = %+v", doAgente)
	}
	if daPessoa.Origem != "producao" || daPessoa.Quem != "Bia" || daPessoa.Resultado != pesquisas.OK || daPessoa.CustoCentavos != 1.5 {
		t.Errorf("a da Produção = %+v", daPessoa)
	}
	if recusada.Origem != "chat" || saiu.Origem != "chat" || antiga.Origem != "chat" || saiu.Termos != nil {
		t.Errorf("as do chat = %+v, %+v, %+v", recusada, saiu, antiga)
	}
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
