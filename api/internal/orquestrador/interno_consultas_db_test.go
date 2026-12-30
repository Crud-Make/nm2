package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// agenteQueConsulta executa uma ferramenta que devolve dois trechos, uma que falha e uma que saiu ao tribunal, como um agente de domínio.
type agenteQueConsulta struct{}

type trechoDeTeste struct{ Fonte string }

func (t trechoDeTeste) NomeDaFonte() string { return t.Fonte }

func (agenteQueConsulta) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	equipe.Devolver(ctx, "consultar_acervo", p.Quem.TenantID, []trechoDeTeste{{"a.md"}, {"b.md"}}, nil, "")
	equipe.Devolver(ctx, "estado_drive", p.Quem.TenantID, nil, errors.New("fora"), "frase")
	equipe.Anotar(ctx, equipe.Registro{Ferramenta: "buscar_jurisprudencia", Resultado: equipe.ResultadoOk, Itens: 1,
		Parametros: json.RawMessage(`{"ferramenta": "stf", "argumentos": {"query": "revisão da vida toda", "tamanho": 5}}`)})
	return equipe.Resposta{Texto: "ok"}, nil
}

// validadorDeTeste devolve a identidade do token do cookie.
type validadorDeTeste map[string]sessao.Identidade

func (v validadorDeTeste) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range v {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

func listarConsultas(t *testing.T, h http.HandlerFunc, token, consulta string) (int, []ConsultaAgenteInterno) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/agente-interno/consultas"+consulta, nil)
	if token != "" {
		r.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	w := httptest.NewRecorder()
	h(w, r)
	var corpo struct{ Itens []ConsultaAgenteInterno }
	if w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), &corpo); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code, corpo.Itens
}

// Spec 089, item 7: toda ferramenta executada vira linha com quem, resultado, itens e fontes; só o admin do tenant vê.
func TestInterno_RegistraConsultasESoAdminDoTenantVe(t *testing.T) {
	a := novoInterno(t, classificou("financeiro", 0.9))
	a.n.agentes.Financeiro = agenteQueConsulta{}
	e := a.equipe(t)
	a.perguntar(t, e)
	outro := a.equipe(t)
	h := RotasConsultas(validadorDeTeste{
		"admin":  {TenantID: e.tenant, UsuarioID: e.outro, Papel: sessao.Admin},
		"atende": {TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Atendente},
		"alheio": {TenantID: outro.tenant, UsuarioID: outro.usuario, Papel: sessao.Admin},
	}, a.pool)[0].Handler

	if c, _ := listarConsultas(t, h, "", ""); c != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d, quer 401", c)
	}
	if c, _ := listarConsultas(t, h, "atende", ""); c != http.StatusForbidden {
		t.Fatalf("atendente: %d, quer 403", c)
	}
	if c, _ := listarConsultas(t, h, "admin", "?limite=101"); c != http.StatusBadRequest {
		t.Fatalf("limite 101: %d, quer 400", c)
	}
	if c, itens := listarConsultas(t, h, "alheio", ""); c != http.StatusOK || len(itens) != 0 {
		t.Fatalf("outro tenant: %d %+v, quer 200 vazio", c, itens)
	}
	conferirConsultas(t, h)
}

func conferirConsultas(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	c, itens := listarConsultas(t, h, "admin", "")
	if c != http.StatusOK || len(itens) != 3 {
		t.Fatalf("admin: %d %+v, quer 3 consultas", c, itens)
	}
	porFerramenta := map[string]ConsultaAgenteInterno{}
	for _, i := range itens {
		porFerramenta[i.Ferramenta] = i
	}
	ok, falha := porFerramenta["consultar_acervo"], porFerramenta["estado_drive"]
	if ok.Resultado != "ok" || ok.Itens != 2 || len(ok.Fontes) != 2 || ok.Usuario != "Bia" || ok.Enviado != "" {
		t.Fatalf("consulta ok gravada errada: %+v", ok)
	}
	if falha.Resultado != "erro" || falha.Itens != 0 || falha.Fontes == nil {
		t.Fatalf("consulta com erro gravada errada: %+v", falha)
	}
	if e := porFerramenta["buscar_jurisprudencia"].Enviado; e != "revisão da vida toda" { // spec 115, item 12a
		t.Fatalf("enviado ao tribunal: %q", e)
	}
	if c, itens := listarConsultas(t, h, "admin", "?limite=1"); c != http.StatusOK || len(itens) != 1 {
		t.Fatalf("limite 1: %d %d itens", c, len(itens))
	}
}
