package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// confere refaz o HMAC como o sistema do escritório faria, com o segredo mostrado na criação.
func confere(t *testing.T, r recebido, segredo string) {
	t.Helper()
	partes := strings.Split(r.cab.Get("X-Webhook-Assinatura"), ",")
	ts := strings.TrimPrefix(partes[0], "t=")
	mac := hmac.New(sha256.New, []byte(segredo))
	mac.Write([]byte(ts + "." + r.cab.Get("X-Webhook-Id") + "."))
	mac.Write(r.corpo)
	if partes[1] != "v1="+hex.EncodeToString(mac.Sum(nil)) {
		t.Errorf("assinatura não confere: %v", partes)
	}
}

func TestEventoViraEntregaAssinadaUmaVezSo(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "chegada-1")
	a.emitir(t, a.tenantA, LeadRecebido, "chegada-1") // o mesmo fato de novo
	ids := a.entregas(t, d.ID)
	if len(ids) != 1 || a.jobs(t, ids[0]) != 1 {
		t.Fatalf("entregas = %d, jobs = %d; quero 1 e 1", len(ids), a.jobs(t, ids[0]))
	}
	for range 2 { // o job aguenta rodar duas vezes
		if err := a.trabalhar(t, a.tenantA, ids[0], 1); err != nil {
			t.Fatal(err)
		}
	}
	got := a.destino.lista()
	if len(got) != 1 {
		t.Fatalf("POSTs = %d, quero 1", len(got))
	}
	confere(t, got[0], d.Segredo)
	var corpo struct {
		Evento, IDEntrega, AconteceuEm string
		Dados                          map[string]any
	}
	if err := json.Unmarshal(got[0].corpo, &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo.Evento != "lead.recebido" || corpo.IDEntrega != got[0].cab.Get("X-Webhook-Id") || got[0].cab.Get("X-Webhook-Tentativa") != "1" {
		t.Errorf("corpo = %+v, cabeçalhos = %v", corpo, got[0].cab)
	}
	if s := a.campo(t, "SELECT status FROM entregas_webhook WHERE id = $1", ids[0]); s != "entregue" {
		t.Errorf("status = %s", s)
	}
}

func TestSoDestinosDoEventoEDoTenant(t *testing.T) {
	a := novoAmbiente(t)
	dA := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	dB := a.criarDestino(t, "admin-b", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, MensagemRecebida, "m1") // A não assina este evento
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	if n := len(a.entregas(t, dA.ID)); n != 1 {
		t.Errorf("entregas do A = %d, quero 1", n)
	}
	if n := len(a.entregas(t, dB.ID)); n != 0 {
		t.Errorf("evento do A chegou ao B: %d entregas", n)
	}
	resp := a.chamar(t, http.MethodGet, "/v1/destinos-webhook/"+dB.ID+"/entregas", "admin-b", "")
	if resp.Code != http.StatusOK || strings.Contains(resp.Body.String(), "lead.recebido") {
		t.Errorf("histórico do B = %d %s", resp.Code, resp.Body)
	}
}

func TestFalhaRetentaEPausaDepoisDe24h(t *testing.T) {
	a := novoAmbiente(t)
	a.destino.status = http.StatusInternalServerError
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	id := a.entregas(t, d.ID)[0]
	if err := a.trabalhar(t, a.tenantA, id, 1); err == nil {
		t.Fatal("falha precisa voltar erro para o River tentar de novo")
	}
	if s := a.campo(t, "SELECT status || ':' || tentativas FROM entregas_webhook WHERE id = $1", id); s != "pendente:1" {
		t.Errorf("depois da 1ª falha = %s, quero pendente:1", s)
	}
	a.campo(t, "UPDATE destinos_webhook SET falhando_desde = now() - interval '25 hours' WHERE id = $1 RETURNING ''", d.ID)
	_ = a.trabalhar(t, a.tenantA, id, 2)
	if s := a.campo(t, "SELECT ativo::text || ':' || coalesce(pausado_motivo, '') FROM destinos_webhook WHERE id = $1", d.ID); !strings.HasPrefix(s, "false:24 h sem entregar") {
		t.Errorf("destino = %s, quero pausado com motivo", s)
	}
	if s := a.campo(t, "SELECT count(*)::text FROM avisos WHERE tenant_id = $1 AND tipo = 'webhook_pausado'", a.tenantA); s != "1" {
		t.Errorf("avisos = %s, quero 1", s)
	}
	if s := a.campo(t, "SELECT status FROM entregas_webhook WHERE id = $1", id); s != "parada" {
		t.Errorf("entrega = %s, quero parada", s)
	}
	resp := a.chamar(t, http.MethodPatch, "/v1/destinos-webhook/"+d.ID, "admin-a", `{"ativo":true}`)
	if resp.Code != http.StatusOK || a.campo(t, "SELECT status FROM entregas_webhook WHERE id = $1", id) != "pendente" || a.jobs(t, id) != 2 {
		t.Errorf("reativar = %d %s; a pendente precisa voltar à fila", resp.Code, resp.Body)
	}
}

func TestRedirecionamentoNaoESeguido(t *testing.T) {
	a := novoAmbiente(t)
	a.destino.status = http.StatusFound
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	resp := a.chamar(t, http.MethodPost, "/v1/destinos-webhook/"+d.ID+"/testar", "admin-a", "")
	var r Teste
	_ = json.Unmarshal(resp.Body.Bytes(), &r)
	if r.OK || r.StatusHTTP != http.StatusFound || len(a.destino.lista()) != 1 {
		t.Errorf("teste com 302 = %+v, POSTs = %d", r, len(a.destino.lista()))
	}
}

func TestSegredoIlegivelNaoEnviaEPausa(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.campo(t, "UPDATE destinos_webhook SET segredo_cifrado = '\\x00' WHERE id = $1 RETURNING ''", d.ID)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	if err := a.trabalhar(t, a.tenantA, a.entregas(t, d.ID)[0], 1); err != nil {
		t.Fatal(err)
	}
	if len(a.destino.lista()) != 0 {
		t.Error("entrega saiu sem assinatura")
	}
	if s := a.campo(t, "SELECT ativo::text FROM destinos_webhook WHERE id = $1", d.ID); s != "false" {
		t.Errorf("destino ativo = %s, quero pausado", s)
	}
}
