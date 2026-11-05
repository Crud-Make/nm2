package audiencia

import (
	"net/http"
	"testing"
	"time"
)

// Spec 031-E (aba Agenda da pasta): clienteId traz só as audiências daquele cliente; o B não vê a pasta do A.
func TestAudiencias_FiltroDoCliente(t *testing.T) {
	p := novaPauta(t)
	p.cadastrar(t, "a", "una", time.Now().Add(48*time.Hour), "")
	outro := p.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'José Lima') RETURNING id`, p.tenant["a"])
	corpo := `{"clienteId":"` + outro.String() + `","tipo":"una","dataHora":"` + time.Now().Add(72*time.Hour).UTC().Format(time.RFC3339) + `"}`
	if st, d := p.pedir(t, "a", http.MethodPost, "/v1/audiencias", corpo); st != http.StatusCreated {
		t.Fatalf("cadastrar do outro cliente = %d %v", st, d)
	}
	casos := []struct {
		token, cliente string
		quero          float64
	}{{"a", p.cliente["a"].String(), 1}, {"a", outro.String(), 1}, {"b", p.cliente["a"].String(), 0}}
	for _, c := range casos {
		if _, l := p.pedir(t, c.token, http.MethodGet, "/v1/audiencias?clienteId="+c.cliente, ""); l["total"] != c.quero {
			t.Errorf("%s filtrando %s = %v, quero %v", c.token, c.cliente, l, c.quero)
		}
	}
	if st, _ := p.pedir(t, "a", http.MethodGet, "/v1/audiencias?clienteId=nao-e-uuid", ""); st != http.StatusBadRequest {
		t.Errorf("clienteId inválido = %d, quero 400", st)
	}
}
