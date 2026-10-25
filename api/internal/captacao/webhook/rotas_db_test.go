package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
)

func TestRotasSoAdminDoProprioTenant(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	for _, c := range []struct {
		cookie string
		quer   int
	}{{"", 401}, {"atend-a", 403}, {"admin-b", 404}, {"admin-a", 200}} {
		if resp := a.chamar(t, http.MethodGet, "/v1/destinos-webhook/"+d.ID+"/entregas", c.cookie, ""); resp.Code != c.quer {
			t.Errorf("entregas com %q = %d, quero %d", c.cookie, resp.Code, c.quer)
		}
	}
	if resp := a.chamar(t, http.MethodGet, "/v1/destinos-webhook", "admin-b", ""); strings.Contains(resp.Body.String(), d.ID) {
		t.Error("o B vê o destino do A")
	}
	if resp := a.chamar(t, http.MethodGet, "/v1/destinos-webhook", "admin-a", ""); strings.Contains(resp.Body.String(), "segredo") {
		t.Error("a lista devolve o segredo")
	}
}

func TestCriarRecusaURLPerigosaCom422(t *testing.T) {
	a := novoAmbiente(t)
	for _, url := range []string{"http://example.com/x", "https://10.0.0.1/x", "https://169.254.169.254/latest", "https://localhost/x"} {
		resp := a.chamar(t, http.MethodPost, "/v1/destinos-webhook", "admin-a", `{"nome":"X","url":"`+url+`","eventos":["lead.recebido"]}`)
		if resp.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d, quero 422", url, resp.Code)
		}
	}
}

// O nome foi aceito no cadastro, mas no envio o IP é interno (DNS rebinding): a discagem barra.
func TestEnvioBarraIPInternoNaDiscagem(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.campo(t, "UPDATE destinos_webhook SET url = $2 WHERE id = $1 RETURNING ''", d.ID, a.srv.URL)
	a.m.cliente = novoCliente()
	resp := a.chamar(t, http.MethodPost, "/v1/destinos-webhook/"+d.ID+"/testar", "admin-a", "")
	var r Teste
	_ = json.Unmarshal(resp.Body.Bytes(), &r)
	if r.OK || r.Erro != errIPProibido.Error() || len(a.destino.lista()) != 0 {
		t.Errorf("teste = %+v, POSTs = %d; quero barrado antes de conectar", r, len(a.destino.lista()))
	}
}

func TestTrocarSegredoAssinaComOsDoisPor24h(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	resp := a.chamar(t, http.MethodPost, "/v1/destinos-webhook/"+d.ID+"/segredo", "admin-a", "")
	var novo struct{ Segredo string }
	_ = json.Unmarshal(resp.Body.Bytes(), &novo)
	if resp.Code != http.StatusOK || novo.Segredo == "" || novo.Segredo == d.Segredo {
		t.Fatalf("trocar = %d %s", resp.Code, resp.Body)
	}
	a.chamar(t, http.MethodPost, "/v1/destinos-webhook/"+d.ID+"/testar", "admin-a", "")
	r := a.destino.lista()[0]
	confere(t, r, novo.Segredo)
	partes := strings.Split(r.cab.Get("X-Webhook-Assinatura"), ",")
	if len(partes) != 3 {
		t.Fatalf("assinatura = %v, quero t e dois v1", partes)
	}
	r.cab.Set("X-Webhook-Assinatura", partes[0]+","+partes[2])
	confere(t, r, d.Segredo)
}

func TestReenviarMantemOIDEntrega(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	id := a.entregas(t, d.ID)[0]
	if err := a.trabalhar(t, a.tenantA, id, 1); err != nil {
		t.Fatal(err)
	}
	if resp := a.chamar(t, http.MethodPost, "/v1/entregas-webhook/"+id+"/reenviar", "admin-b", ""); resp.Code != http.StatusNotFound {
		t.Errorf("reenviar do B = %d, quero 404", resp.Code)
	}
	resp := a.chamar(t, http.MethodPost, "/v1/entregas-webhook/"+id+"/reenviar", "admin-a", "")
	if resp.Code != http.StatusAccepted || a.jobs(t, id) != 2 {
		t.Fatalf("reenviar = %d %s", resp.Code, resp.Body)
	}
	if err := a.trabalhar(t, a.tenantA, id, 1); err != nil {
		t.Fatal(err)
	}
	got := a.destino.lista()
	if len(got) != 2 || got[0].cab.Get("X-Webhook-Id") != got[1].cab.Get("X-Webhook-Id") || got[1].cab.Get("X-Webhook-Tentativa") != "2" {
		t.Errorf("reenvio: %d POSTs, ids %q e %q", len(got), got[0].cab.Get("X-Webhook-Id"), got[len(got)-1].cab.Get("X-Webhook-Id"))
	}
}

func TestReenviarComRegistroSumidoUsaOsDadosGravados(t *testing.T) {
	a := novoAmbiente(t)
	a.m.recarregar = map[Evento]Recarregador{LeadRecebido: func(context.Context, pgtype.UUID, map[string]any) (map[string]any, error) {
		return nil, ErrDadoSumiu
	}}
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	id := a.entregas(t, d.ID)[0]
	resp := a.chamar(t, http.MethodPost, "/v1/entregas-webhook/"+id+"/reenviar", "admin-a", "")
	if resp.Code != http.StatusAccepted || !strings.Contains(resp.Body.String(), "dados originais") {
		t.Errorf("reenviar = %d %s; quero 202 dizendo que foram os dados originais", resp.Code, resp.Body)
	}
	if c := a.campo(t, "SELECT corpo->'dados'->>'nome' FROM entregas_webhook WHERE id = $1", id); c != "Ana" {
		t.Errorf("nome no corpo = %q, quero o gravado", c)
	}
}

func TestDestinoComDuasEmVooAdiaATerceira(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	var destino pgtype.UUID
	_ = destino.Scan(d.ID)
	for range maxEmVoo {
		if !a.m.voo.pegar(destino) {
			t.Fatal("vaga recusada antes do limite")
		}
	}
	err := a.trabalhar(t, a.tenantA, a.entregas(t, d.ID)[0], 1)
	if _, adiou := errors.AsType[*river.JobSnoozeError](err); !adiou || len(a.destino.lista()) != 0 {
		t.Fatalf("com o destino cheio: erro = %v, POSTs = %d; quero adiar sem enviar", err, len(a.destino.lista()))
	}
	a.m.voo.soltar(destino)
	if err := a.trabalhar(t, a.tenantA, a.entregas(t, d.ID)[0], 1); err != nil || len(a.destino.lista()) != 1 {
		t.Errorf("com vaga: erro = %v, POSTs = %d", err, len(a.destino.lista()))
	}
}

func TestCriarJaPausado(t *testing.T) {
	a := novoAmbiente(t)
	resp := a.chamar(t, http.MethodPost, "/v1/destinos-webhook", "admin-a", `{"nome":"X","url":"https://example.com/x","eventos":["lead.recebido"],"ativo":false}`)
	if resp.Code != http.StatusCreated || !strings.Contains(resp.Body.String(), `"ativo":false`) || !strings.Contains(resp.Body.String(), `"segredo"`) {
		t.Errorf("criar pausado = %d %s", resp.Code, resp.Body)
	}
}
