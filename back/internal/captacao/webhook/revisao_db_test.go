package webhook

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestReenviarComDestinoPausadoFicaParada(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	id := a.entregas(t, d.ID)[0]
	if err := a.trabalhar(t, a.tenantA, id, 1); err != nil {
		t.Fatal(err)
	}
	a.chamar(t, http.MethodPatch, "/v1/destinos-webhook/"+d.ID, "admin-a", `{"ativo":false}`)
	resp := a.chamar(t, http.MethodPost, "/v1/entregas-webhook/"+id+"/reenviar", "admin-a", "")
	if resp.Code != http.StatusAccepted || !strings.Contains(resp.Body.String(), `"status":"parada"`) || !strings.Contains(resp.Body.String(), "pausado") {
		t.Errorf("reenviar com destino pausado = %d %s", resp.Code, resp.Body)
	}
	if s := a.campo(t, "SELECT status FROM entregas_webhook WHERE id = $1", id); s != "parada" || a.jobs(t, id) != 1 {
		t.Errorf("status = %s, jobs = %d; quero parada sem job novo", s, a.jobs(t, id))
	}
	a.chamar(t, http.MethodPatch, "/v1/destinos-webhook/"+d.ID, "admin-a", `{"ativo":true}`)
	if s := a.campo(t, "SELECT status FROM entregas_webhook WHERE id = $1", id); s != "pendente" || a.jobs(t, id) != 2 {
		t.Errorf("depois de reativar: status = %s, jobs = %d; quero pendente com job", s, a.jobs(t, id))
	}
}

// Dois reenvios seguidos da entregue: o primeiro cria o job, o segundo acha a linha já pendente e não cria outro.
func TestReenviarDuasVezesNaoDeixaPendenteSemJobNemJobDuplo(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	id := a.entregas(t, d.ID)[0]
	if err := a.trabalhar(t, a.tenantA, id, 1); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if resp := a.chamar(t, http.MethodPost, "/v1/entregas-webhook/"+id+"/reenviar", "admin-a", ""); resp.Code != http.StatusAccepted {
			t.Fatalf("reenviar = %d", resp.Code)
		}
	}
	if s := a.campo(t, "SELECT status FROM entregas_webhook WHERE id = $1", id); s != "pendente" || a.jobs(t, id) != 2 {
		t.Errorf("status = %s, jobs = %d; quero pendente com um job novo só", s, a.jobs(t, id))
	}
}

func TestEmitirVariosFatosEmLote(t *testing.T) {
	a := novoAmbiente(t)
	d1 := a.criarDestino(t, "admin-a", `["conversa.passada_humano"]`)
	d2 := a.criarDestino(t, "admin-a", `["conversa.passada_humano"]`)
	err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error {
		return Emitir(t.Context(), tx, a.tenantA, ConversaPassadaHumano, Fato{Chave: "x"}, Fato{Chave: "y"})
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []destinoJSON{d1, d2} {
		ids := a.entregas(t, d.ID)
		if len(ids) != 2 || a.jobs(t, ids[0])+a.jobs(t, ids[1]) != 2 {
			t.Errorf("destino %s: %d entregas; quero 2, cada uma com job", d.Nome, len(ids))
		}
	}
}

func TestFalhaNaoGuardaOCorpoDaResposta(t *testing.T) {
	a := novoAmbiente(t)
	a.destino.status = http.StatusInternalServerError
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	id := a.entregas(t, d.ID)[0]
	_ = a.trabalhar(t, a.tenantA, id, 1)
	if e := a.campo(t, "SELECT ultimo_erro FROM entregas_webhook WHERE id = $1", id); e != "o destino respondeu HTTP 500" {
		t.Errorf("ultimo_erro = %q", e)
	}
	resp := a.chamar(t, http.MethodPost, "/v1/destinos-webhook/"+d.ID+"/testar", "admin-a", "")
	if strings.Contains(resp.Body.String(), "Maria") {
		t.Errorf("testar devolve o corpo da resposta: %s", resp.Body)
	}
}
