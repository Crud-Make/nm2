package financeiro

import (
	"net/http"
	"testing"
)

func TestBaixarEReabrir_QuitaEVoltaAtivo(t *testing.T) {
	m := novaMesa(t)
	h := m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"x","valorTotalCentavos":200,"forma":"parcelado","parcelas":2,"primeiroVencimento":"2027-01-10"}`)
	ps := parcelas(h)
	st, d := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+ps[0]["id"].(string)+"/baixar", "")
	p := parcelas(d)[0]
	if st != http.StatusOK || p["situacao"] != "paga" || p["pagoEm"] == nil || p["baixadoPor"] == nil || d["situacao"] != "ativo" {
		t.Fatalf("baixa 1 = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+ps[0]["id"].(string)+"/baixar", ""); st != http.StatusConflict {
		t.Errorf("baixar paga = %d, quero 409", st)
	}
	if _, d = m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+ps[1]["id"].(string)+"/baixar", ""); d["situacao"] != "quitado" {
		t.Errorf("sem parcela aberta = %v, quero quitado", d["situacao"])
	}
	st, d = m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+ps[1]["id"].(string)+"/reabrir", "")
	if p := parcelas(d)[1]; st != http.StatusOK || d["situacao"] != "ativo" || p["situacao"] != "aberta" || p["baixadoPor"] != nil {
		t.Errorf("reabrir = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+ps[1]["id"].(string)+"/reabrir", ""); st != http.StatusConflict {
		t.Errorf("reabrir aberta = %d, quero 409", st)
	}
	if n := m.eventos(t, "a", "parcela.baixada.v1"); n != 2 {
		t.Errorf("parcela.baixada.v1 = %d, quero 2", n)
	}
}

func TestCancelar_SoAdminSemApagar(t *testing.T) {
	m := novaMesa(t)
	h := m.novo(t, "a", parcelado)
	ps := parcelas(h)
	m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+ps[0]["id"].(string)+"/baixar", "")
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+ps[1]["id"].(string)+"/cancelar", ""); st != http.StatusForbidden {
		t.Errorf("atendente cancela parcela = %d, quero 403", st)
	}
	if st, _ := m.pedir(t, "a-admin", http.MethodPost, "/v1/parcelas/"+ps[0]["id"].(string)+"/cancelar", ""); st != http.StatusConflict {
		t.Errorf("cancelar paga = %d, quero 409", st)
	}
	if _, d := m.pedir(t, "a-admin", http.MethodPost, "/v1/parcelas/"+ps[1]["id"].(string)+"/cancelar", ""); parcelas(d)[1]["situacao"] != "cancelada" {
		t.Errorf("cancelar aberta = %v", d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/honorarios/"+h["id"].(string)+"/cancelar", ""); st != http.StatusForbidden {
		t.Errorf("atendente cancela honorário = %d, quero 403", st)
	}
	st, d := m.pedir(t, "a-admin", http.MethodPost, "/v1/honorarios/"+h["id"].(string)+"/cancelar", "")
	ps = parcelas(d)
	if st != http.StatusOK || d["situacao"] != "cancelado" || ps[0]["situacao"] != "paga" || ps[2]["situacao"] != "cancelada" {
		t.Errorf("cancelar honorário = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+ps[0]["id"].(string)+"/reabrir", ""); st != http.StatusConflict {
		t.Errorf("reabrir em honorário cancelado = %d, quero 409", st)
	}
}

func TestCancelarHonorario_QuitadoDa409(t *testing.T) {
	m := novaMesa(t)
	h := m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"x","valorTotalCentavos":10,"forma":"avista","primeiroVencimento":"2027-01-10"}`)
	m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+parcelas(h)[0]["id"].(string)+"/baixar", "")
	if st, _ := m.pedir(t, "a-admin", http.MethodPost, "/v1/honorarios/"+h["id"].(string)+"/cancelar", ""); st != http.StatusConflict {
		t.Errorf("cancelar quitado = %d, quero 409", st)
	}
}

func TestParcelas_OutroEscritorioDa404(t *testing.T) {
	m := novaMesa(t)
	h := m.novo(t, "b", parcelado)
	p := parcelas(h)[0]["id"].(string)
	for _, acao := range []string{"baixar", "reabrir", "cancelar"} {
		if st, _ := m.pedir(t, "a-admin", http.MethodPost, "/v1/parcelas/"+p+"/"+acao, ""); st != http.StatusNotFound {
			t.Errorf("%s parcela do B = %d, quero 404", acao, st)
		}
	}
	if st, _ := m.pedir(t, "a-admin", http.MethodPost, "/v1/honorarios/"+h["id"].(string)+"/cancelar", ""); st != http.StatusNotFound {
		t.Errorf("cancelar honorário do B = %d, quero 404", st)
	}
	if _, d := m.pedir(t, "b", http.MethodGet, "/v1/honorarios", ""); parcelas(d["itens"].([]any)[0].(map[string]any))[0]["situacao"] != "aberta" {
		t.Errorf("parcela do B mudou: %v", d)
	}
}

func TestCancelarUnicaParcela_FicaAtivoEDeixaCancelar(t *testing.T) {
	m := novaMesa(t)
	h := m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"x","valorTotalCentavos":10,"forma":"avista","primeiroVencimento":"2027-01-10"}`)
	_, d := m.pedir(t, "a-admin", http.MethodPost, "/v1/parcelas/"+parcelas(h)[0]["id"].(string)+"/cancelar", "")
	if d["situacao"] != "ativo" {
		t.Errorf("única parcela cancelada sem paga = %v, quero ativo", d["situacao"])
	}
	if st, d := m.pedir(t, "a-admin", http.MethodPost, "/v1/honorarios/"+h["id"].(string)+"/cancelar", ""); st != http.StatusOK || d["situacao"] != "cancelado" {
		t.Errorf("cancelar honorário = %d %v, quero 200 cancelado", st, d)
	}
}
