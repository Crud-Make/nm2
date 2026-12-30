package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// agenteQueConsulta executa, como um agente de domínio, uma ferramenta que devolve dois trechos, uma que falha, a leitura de um cliente,
// a tarefa que a pessoa não vê e as consultas a tribunal: a gravada antes da spec 116, a do tema pelo número e a recusada.
type agenteQueConsulta struct{}

// historicoDaRosa é o resultado que sabe de qual cliente é.
type historicoDaRosa struct{ Nome, Conta string }

const idDaRosa = "0190f000-0000-7000-8000-0000000000a7"

func (historicoDaRosa) AlvoDaConsulta() (tipo, id string) { return equipe.AlvoCliente, idDaRosa }

type trechoDeTeste struct{ Fonte string }

func (t trechoDeTeste) NomeDaFonte() string { return t.Fonte }

func (agenteQueConsulta) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	equipe.Devolver(ctx, "consultar_acervo", p.Quem.TenantID, []trechoDeTeste{{"a.md"}, {"b.md"}}, nil, "")
	equipe.Devolver(ctx, "estado_drive", p.Quem.TenantID, nil, errors.New("fora"), "frase")
	equipe.Anotar(ctx, equipe.Registro{Ferramenta: "buscar_jurisprudencia", Resultado: equipe.ResultadoOk, Itens: 1,
		Parametros: json.RawMessage(`{"ferramenta": "stf", "argumentos": {"query": "revisão da vida toda", "tamanho": 5}}`)})
	equipe.Devolver(ctx, "ver_historico_do_cliente", p.Quem.TenantID, historicoDaRosa{"Rosa Quixaba", p.Mensagens[0].Texto}, nil, "")
	equipe.NegarAlvo(ctx, "ver_tarefa_clickup", equipe.AlvoTarefa, "86adx58y4")
	equipe.AnotarEnvio(ctx, "buscar_repercussao_geral", equipe.Envio{Ferramenta: "jurisprudencia_buscar_repercussao_geral",
		Argumentos: map[string]any{"tema": 1234}, DurMs: new(int64(820))}, nil)
	equipe.Anotar(ctx, equipe.Registro{Ferramenta: "buscar_sumulas", Resultado: equipe.ResultadoRecusada, Motivo: minutas.TemaComDado})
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
	// só o ID: nem o nome de quem foi consultado nem a pergunta chegam à linha gravada (spec 116, item 13)
	if n := a.contar(t, `SELECT count(*) FROM consultas_agente_interno c WHERE tenant_id = $1 AND (c::text ILIKE '%quixaba%' OR c::text ILIKE '%recebi%')`, e.tenant); n != 0 {
		t.Errorf("%d consultas com o nome ou a pergunta", n)
	}
}

func conferirConsultas(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	c, itens := listarConsultas(t, h, "admin", "")
	if c != http.StatusOK || len(itens) != 7 {
		t.Fatalf("admin: %d %+v, quer 7 consultas", c, itens)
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
	if j := porFerramenta["buscar_jurisprudencia"]; j.Enviado != "revisão da vida toda" || j.DurMs != nil || j.Alvo != nil { // spec 115, item 12a
		t.Errorf("enviado ao tribunal: %+v", j)
	}
	conferirAlvoETempo(t, porFerramenta)
	if c, itens := listarConsultas(t, h, "admin", "?limite=1"); c != http.StatusOK || len(itens) != 1 {
		t.Fatalf("limite 1: %d %d itens", c, len(itens))
	}
}

// Spec 116, itens 13 e 14: de quem foi a consulta, também a negada, e o tempo e o número do tema na que foi ao tribunal.
func conferirAlvoETempo(t *testing.T, porFerramenta map[string]ConsultaAgenteInterno) {
	t.Helper()
	for ferramenta, quer := range map[string]equipe.Alvo{"ver_historico_do_cliente": {Tipo: "cliente", ID: idDaRosa}, "ver_tarefa_clickup": {Tipo: "tarefa", ID: "86adx58y4"}} {
		if c := porFerramenta[ferramenta]; c.Alvo == nil || *c.Alvo != quer || c.DurMs != nil || c.Enviado != "" {
			t.Errorf("%s: %+v, quer o alvo %+v", ferramenta, c, quer)
		}
	}
	if n := porFerramenta["ver_tarefa_clickup"]; n.Resultado != equipe.ResultadoNegada || n.Motivo != equipe.MotivoSemAcesso {
		t.Errorf("negada = %+v", n)
	}
	if rg := porFerramenta["buscar_repercussao_geral"]; rg.Enviado != "tema 1234" || rg.DurMs == nil || *rg.DurMs != 820 || rg.Itens != 1 {
		t.Errorf("a busca pelo número = %+v", rg)
	}
	// o motivo daqui é só o da negada; o porquê da recusa está na lista de pesquisas da direção
	if r := porFerramenta["buscar_sumulas"]; r.Resultado != equipe.ResultadoRecusada || r.Motivo != "" || r.Enviado != "" {
		t.Errorf("recusada = %+v", r)
	}
}
