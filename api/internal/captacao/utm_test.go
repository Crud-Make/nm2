package captacao

import (
	"encoding/json"
	"net/http"
	"testing"
)

func (a ambiente) criarLinkUtm(t *testing.T, cookie, corpo string) linkUtmJSON {
	t.Helper()
	resp := a.chamar(t, http.MethodPost, "/v1/links-utm", cookie, "application/json", []byte(corpo))
	if resp.Code != http.StatusCreated {
		t.Fatalf("criar link = %d %s", resp.Code, resp.Body)
	}
	var l linkUtmJSON
	if err := json.Unmarshal(resp.Body.Bytes(), &l); err != nil {
		t.Fatal(err)
	}
	return l
}

const linkValido = `{"utmSource":"instagram","utmMedium":"cpc","utmCampaign":"nov","whatsapp":"(75) 99876-5432"}`

func TestLinkUtmValidaENormaliza(t *testing.T) {
	a := novoAmbiente(t)
	if r := a.chamar(t, http.MethodGet, "/v1/links-utm", "", "", nil); r.Code != 401 {
		t.Errorf("sem sessão = %d, quero 401", r.Code)
	}
	for _, corpo := range []string{
		`{"utmMedium":"cpc","utmCampaign":"x","whatsapp":"75998765432"}`,
		`{"utmSource":"a","utmCampaign":"x","whatsapp":"75998765432"}`,
		`{"utmSource":"a","utmMedium":"cpc","whatsapp":"75998765432"}`,
		`{"utmSource":"a","utmMedium":"cpc","utmCampaign":"x"}`,
		`{"utmSource":"a","utmMedium":"cpc","utmCampaign":"x","whatsapp":"+244923456789"}`,
	} {
		if r := a.chamar(t, http.MethodPost, "/v1/links-utm", "atend-a", "application/json", []byte(corpo)); r.Code != 422 {
			t.Errorf("%s = %d, quero 422", corpo, r.Code)
		}
	}
	l := a.criarLinkUtm(t, "atend-a", linkValido)
	if l.WhatsApp != "+5575998765432" || l.URL != "https://api.exemplo/track?l="+l.Codigo || len(l.Codigo) != 8 {
		t.Fatalf("link = %+v", l)
	}
	if l2 := a.criarLinkUtm(t, "atend-a", `{"utmSource":"a","utmMedium":"b","utmCampaign":"c","whatsapp":"+55 75 99876-5432"}`); l2.WhatsApp != l.WhatsApp {
		t.Errorf("com +55 = %q", l2.WhatsApp)
	}
}

func TestTrackContaCliqueGravaOrigemEIsolaTenant(t *testing.T) {
	a := novoAmbiente(t)
	l := a.criarLinkUtm(t, "atend-a", linkValido)
	for range 2 {
		if r := a.chamar(t, http.MethodGet, "/v1/publico/track/"+l.Codigo, "", "", nil); r.Code != 200 {
			t.Fatalf("abrir = %d %s", r.Code, r.Body)
		}
	}
	if r := a.chamar(t, http.MethodGet, "/v1/publico/track/naoexiste", "", "", nil); r.Code != 404 {
		t.Errorf("código inexistente = %d", r.Code)
	}
	var lista struct{ Itens []linkUtmJSON }
	_ = json.Unmarshal(a.chamar(t, http.MethodGet, "/v1/links-utm", "atend-a", "", nil).Body.Bytes(), &lista)
	if len(lista.Itens) != 1 || lista.Itens[0].Cliques != 1 {
		t.Fatalf("lista A = %+v (um clique por IP a cada 30 min)", lista.Itens)
	}
	_ = json.Unmarshal(a.chamar(t, http.MethodGet, "/v1/links-utm", "admin-b", "", nil).Body.Bytes(), &lista)
	if len(lista.Itens) != 0 {
		t.Fatalf("B viu link do A: %+v", lista.Itens)
	}
	conferirEnvioTrack(t, a, l.Codigo)
}

// conferirEnvioTrack cobre os cenários 14, 16 e 17: validação, contato com origem só no tenant do link e 429.
func conferirEnvioTrack(t *testing.T, a ambiente, codigo string) {
	t.Helper()
	l := linkUtmJSON{Codigo: codigo}
	enviar := func(corpo string) int {
		return a.chamar(t, http.MethodPost, "/v1/publico/track/"+l.Codigo, "", "application/json", []byte(corpo)).Code
	}
	if c := enviar(`{"nome":"","whatsapp":"75988887777"}`); c != 422 {
		t.Errorf("nome vazio = %d", c)
	}
	if c := enviar(`{"nome":"Ana","whatsapp":"123"}`); c != 422 {
		t.Errorf("telefone inválido = %d", c)
	}
	r := a.chamar(t, http.MethodPost, "/v1/publico/track/"+l.Codigo, "", "application/json", []byte(`{"nome":"Ana","whatsapp":"75988887777"}`))
	if r.Code != 200 || !json.Valid(r.Body.Bytes()) {
		t.Fatalf("enviar = %d %s", r.Code, r.Body)
	}
	var red struct{ Redirect string }
	_ = json.Unmarshal(r.Body.Bytes(), &red)
	if red.Redirect != "https://wa.me/5575998765432" {
		t.Errorf("redirect = %q", red.Redirect)
	}
	var noA, noB int
	err := a.pool.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE c.tenant_id = $1 AND o.utm_campaign = 'nov'),
		count(*) FILTER (WHERE c.tenant_id = $2) FROM contatos c JOIN origens_contato o ON o.contato_id = c.id
		WHERE c.id_externo = '5575988887777' AND c.tenant_id IN ($1, $2)`, a.tenantA, a.tenantB).Scan(&noA, &noB)
	if err != nil || noA != 1 || noB != 0 {
		t.Fatalf("contato com origem: A=%d B=%d %v", noA, noB, err)
	}
	for range 7 {
		enviar(`{"nome":"Ana","whatsapp":"75988887777"}`)
	}
	if c := enviar(`{"nome":"Ana","whatsapp":"75988887777"}`); c != 429 {
		t.Errorf("11º envio = %d, quero 429", c)
	}
}
