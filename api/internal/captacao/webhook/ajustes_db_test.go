package webhook

import (
	"net/http"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

func TestLimpezaApagaSoAsDeMaisDe30Dias(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "velha")
	a.campo(t, "UPDATE entregas_webhook SET criada_em = now() - interval '31 days' WHERE destino_id = $1 RETURNING ''", d.ID)
	a.emitir(t, a.tenantA, LeadRecebido, "nova")
	err := NewLimpador(a.pool).Work(t.Context(), &river.Job[LimparArgs]{JobRow: &rivertype.JobRow{}})
	if err != nil {
		t.Fatal(err)
	}
	ids := a.entregas(t, d.ID)
	if len(ids) != 1 || a.campo(t, "SELECT (criada_em > now() - interval '1 day')::text FROM entregas_webhook WHERE id = $1", ids[0]) != "true" {
		t.Errorf("depois da limpeza = %v; quero só a recente", ids)
	}
}

func TestPausarPeloAdminNaoMudaAQueFalhou(t *testing.T) {
	a := novoAmbiente(t)
	a.destino.status = http.StatusInternalServerError
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	falhou := a.entregas(t, d.ID)[0]
	_ = a.trabalhar(t, a.tenantA, falhou, len(esperas)+1) // última tentativa: vira falhou
	a.emitir(t, a.tenantA, LeadRecebido, "c2")
	pendente := a.entregas(t, d.ID)[0]
	a.chamar(t, http.MethodPatch, "/v1/destinos-webhook/"+d.ID, "admin-a", `{"ativo":false}`)
	estado := func() string {
		return a.campo(t, "SELECT status FROM entregas_webhook WHERE id = $1", falhou) + "/" +
			a.campo(t, "SELECT status FROM entregas_webhook WHERE id = $1", pendente)
	}
	if s := estado(); s != "falhou/parada" {
		t.Errorf("depois de pausar = %s, quero falhou/parada", s)
	}
	a.chamar(t, http.MethodPatch, "/v1/destinos-webhook/"+d.ID, "admin-a", `{"ativo":true}`)
	if s := estado(); s != "falhou/pendente" || a.jobs(t, falhou) != 1 {
		t.Errorf("depois de reativar = %s, jobs da que falhou = %d; só a parada volta", s, a.jobs(t, falhou))
	}
}

func TestReenviarPendenteReaproveitaOJob(t *testing.T) {
	a := novoAmbiente(t)
	d := a.criarDestino(t, "admin-a", `["lead.recebido"]`)
	a.emitir(t, a.tenantA, LeadRecebido, "c1")
	id := a.entregas(t, d.ID)[0]
	resp := a.chamar(t, http.MethodPost, "/v1/entregas-webhook/"+id+"/reenviar", "admin-a", "")
	if resp.Code != http.StatusAccepted || a.jobs(t, id) != 1 {
		t.Errorf("reenviar pendente = %d, jobs = %d; quero 202 e o mesmo job", resp.Code, a.jobs(t, id))
	}
	if err := a.trabalhar(t, a.tenantA, id, 1); err != nil || len(a.destino.lista()) != 1 {
		t.Errorf("o job existente envia uma vez: erro %v, POSTs %d", err, len(a.destino.lista()))
	}
}
