package agente

import (
	"net/http"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 043-B: agendar e remarcar A→B→A publicam três retorno.agendado, porque cada um é um fato.
func TestRetornoHTTP_RemarcarIdaEVoltaPublicaTres(t *testing.T) {
	a := ambienteDoRetorno(t)
	rota := "/v1/conversas/" + conversaDoRetorno(t, a.pool, a.tenantA).String() + "/retorno"
	dataA := a.m.agora().Add(4 * 24 * time.Hour)
	passos := []struct {
		metodo string
		quando time.Time
		status int
	}{
		{http.MethodPost, dataA, http.StatusCreated},
		{http.MethodPatch, dataA.Add(time.Hour), http.StatusOK},
		{http.MethodPatch, dataA, http.StatusOK},
	}
	for _, p := range passos {
		if resp := a.chamar(t, p.metodo, rota, "atend-a", corpoRetorno(p.quando)); resp.Code != p.status {
			t.Fatalf("%s = %d %s", p.metodo, resp.Code, resp.Body)
		}
	}
	if n := testebanco.Eventos(t, a.pool, a.tenantA, EventoRetornoAgendado); n != 3 {
		t.Errorf("%s no barramento = %d, quero 3", EventoRetornoAgendado, n)
	}
}
