package financeiro

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// Spec 038-E pelas rotas: tipos, cliente obrigatório, status sem volta, valor aguardando, prazo, 401 e tenant.

func (m mesa) novoRecebimento(t *testing.T, token, corpo string, cabecalhos ...string) map[string]any {
	t.Helper()
	corpo = strings.Replace(corpo, "CLIENTE", m.cliente[strings.TrimSuffix(token, "-admin")].String(), 1)
	st, d := m.pedir(t, token, http.MethodPost, "/v1/recebimentos", corpo, cabecalhos...)
	if st != http.StatusCreated {
		t.Fatalf("criar %s = %d %v", corpo, st, d)
	}
	return d
}

func diaDaqui(n int) string { return hojeSP(time.Now()).AddDate(0, 0, n).Format(time.DateOnly) }

func TestRecebimentos_401(t *testing.T) {
	m := novaMesa(t)
	for _, r := range [][2]string{
		{http.MethodGet, "/v1/recebimentos"}, {http.MethodPost, "/v1/recebimentos"}, {http.MethodPatch, "/v1/recebimentos/x"},
	} {
		if st, _ := m.pedir(t, "", r[0], r[1], "{}"); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

func TestCriarRecebimento_TiposEPrazo(t *testing.T) {
	m := novaMesa(t)
	adm := m.novoRecebimento(t, "a", `{"tipo":"administrativo","clienteId":"CLIENTE","numeroBeneficio":"123","dataDeferimento":"2026-10-01",
		"dataPrevistaPagamento":"`+diaDaqui(10)+`","valorMensalCentavos":150000,"valorAtrasadosCentavos":900000}`)
	if adm["status"] != "aguardando" || adm["valorAguardandoCentavos"] != float64(900000) || adm["diasParaPagamento"] != float64(10) {
		t.Errorf("administrativo = %v", adm)
	}
	if adm["cliente"].(map[string]any)["nome"] != "Maria Souza" || adm["prazoEsperadoDias"] != float64(60) {
		t.Errorf("cliente/prazo = %v", adm)
	}
	jud := m.novoRecebimento(t, "a", `{"tipo":"judicial","tipoPagamento":"rpv","clienteId":"CLIENTE","dataMigracaoRpv":"`+diaDaqui(-20)+`","valorCentavos":500000}`)
	if jud["valorAguardandoCentavos"] != float64(500000) || jud["diasParaPagamento"] != float64(40) {
		t.Errorf("judicial = %v", jud)
	}
	sem := m.novoRecebimento(t, "a", `{"tipo":"judicial","clienteId":"CLIENTE"}`)
	if sem["diasParaPagamento"] != nil || sem["valorAguardandoCentavos"] != float64(0) {
		t.Errorf("sem previsão = %v", sem)
	}
}

func TestCriarRecebimento_Invalido(t *testing.T) {
	m := novaMesa(t)
	c := m.cliente["a"].String()
	casos := map[string]int{
		`{"tipo":"administrativo"}`:                                           422,
		`{"tipo":"outro","clienteId":"` + c + `"}`:                            422,
		`{"tipo":"judicial","clienteId":"` + c + `","tipoPagamento":"x"}`:     422,
		`{"tipo":"judicial","clienteId":"` + c + `","prazoEsperadoDias":0}`:   422,
		`{"tipo":"judicial","clienteId":"` + c + `","valorCentavos":-1}`:      422,
		`{"tipo":"judicial","clienteId":"x"}`:                                 400,
		`{"tipo":"judicial","clienteId":"` + c + `","dataExpedicao":"ontem"}`: 400,
		`{"tipo":"judicial","clienteId":"` + c + `","extra":1}`:               400,
		`{"tipo":"judicial","clienteId":"` + m.cliente["b"].String() + `"}`:   422,
	}
	for corpo, quero := range casos {
		if st, d := m.pedir(t, "a", http.MethodPost, "/v1/recebimentos", corpo); st != quero {
			t.Errorf("%s = %d %v, quero %d", corpo, st, d, quero)
		}
	}
}

func TestCriarRecebimento_Idempotente(t *testing.T) {
	m := novaMesa(t)
	chave := "0190f0d6-1c2b-7000-8000-0000000000e1"
	um := m.novoRecebimento(t, "a", `{"tipo":"judicial","clienteId":"CLIENTE"}`, "Idempotency-Key", chave)
	dois := m.novoRecebimento(t, "a", `{"tipo":"judicial","clienteId":"CLIENTE"}`, "Idempotency-Key", chave)
	if um["id"] != dois["id"] {
		t.Errorf("repetição criou outro: %v x %v", um["id"], dois["id"])
	}
}

func TestStatusRecebimento_SemVolta(t *testing.T) {
	m := novaMesa(t)
	id := m.novoRecebimento(t, "a", `{"tipo":"judicial","clienteId":"CLIENTE"}`)["id"].(string)
	caminho := "/v1/recebimentos/" + id
	if st, d := m.pedir(t, "a", http.MethodPatch, caminho, `{"status":"pago"}`); st != http.StatusOK || d["status"] != "pago" {
		t.Fatalf("pagar = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPatch, caminho, `{"status":"pago"}`); st != http.StatusOK {
		t.Errorf("repetir pago = %d, quero 200", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodPatch, caminho, `{"status":"cancelado"}`); st != http.StatusConflict {
		t.Errorf("pago → cancelado = %d, quero 409", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodPatch, caminho, `{"status":"aguardando"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("voltar a aguardando = %d, quero 422", st)
	}
}

func TestRecebimentos_Tenant(t *testing.T) {
	m := novaMesa(t)
	doA := m.novoRecebimento(t, "a", `{"tipo":"administrativo","clienteId":"CLIENTE"}`)
	m.novoRecebimento(t, "b", `{"tipo":"judicial","clienteId":"CLIENTE"}`)
	_, d := m.pedir(t, "a", http.MethodGet, "/v1/recebimentos", "")
	if d["total"] != float64(1) || d["itens"].([]any)[0].(map[string]any)["id"] != doA["id"] {
		t.Errorf("lista do A = %v", d)
	}
	for caminho, quero := range map[string]float64{"/v1/recebimentos?tipo=judicial": 0, "/v1/recebimentos?status=aguardando": 1} {
		if _, d := m.pedir(t, "a", http.MethodGet, caminho, ""); d["total"] != quero {
			t.Errorf("%s total = %v, quero %v", caminho, d["total"], quero)
		}
	}
	if st, _ := m.pedir(t, "b", http.MethodPatch, "/v1/recebimentos/"+doA["id"].(string), `{"status":"pago"}`); st != http.StatusNotFound {
		t.Errorf("B mudando o do A = %d, quero 404", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/recebimentos?tipo=x", ""); st != http.StatusBadRequest {
		t.Errorf("filtro inválido = %d, quero 400", st)
	}
}
