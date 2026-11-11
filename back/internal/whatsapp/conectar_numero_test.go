package whatsapp

import (
	"crypto/rand"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

const tokenDaMeta = "EAAGtokendesistemadameta"

// idNumerico gera um id da Meta (só dígitos) que não colide entre testes.
func idNumerico(t *testing.T) string {
	t.Helper()
	n, err := rand.Int(rand.Reader, big.NewInt(1e15))
	if err != nil {
		t.Fatal(err)
	}
	return "1" + n.String()
}

// metaDosNumeros é a Graph API de GET /{waba}/phone_numbers: recusa outro token e lista um número só.
func metaDosNumeros(t *testing.T, waba, numero string) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+tokenDaMeta || r.URL.Path != "/"+waba+"/phone_numbers" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":190,"message":"invalid"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"` + numero + `","display_phone_number":"+55 11 4000-0000"}]}`))
	}))
	t.Cleanup(s.Close)
	return s
}

func pedirConexao(t *testing.T, e *Envio, sessoes sessoesFalsas, token, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	for _, r := range e.Rotas(sessoes) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/conexoes/whatsapp/numeros", strings.NewReader(corpo))
	if token != "" {
		req.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	return resp
}

type mesaDoNumero struct {
	e            *Envio
	sessoes      sessoesFalsas
	a            pgtype.UUID
	waba, numero string
}

func novaMesaDoNumero(t *testing.T) mesaDoNumero {
	t.Helper()
	pool := testebanco.Pool(t)
	waba, numero := idNumerico(t), idNumerico(t)
	e := NovoEnvio(pool, novaCifra(t), http.DefaultClient, metaDosNumeros(t, waba, numero).URL)
	a, b := numerosDeTeste(t, pool), numerosDeTeste(t, pool)
	sessoes := sessoesFalsas{"adm-a": {TenantID: a, Papel: sessao.Admin}, "adm-b": {TenantID: b, Papel: sessao.Admin},
		"atd-a": {TenantID: a, Papel: sessao.Atendente}}
	return mesaDoNumero{e: e, sessoes: sessoes, a: a, waba: waba, numero: numero}
}

func (m mesaDoNumero) pedir(t *testing.T, sessao, numero, token string) int {
	t.Helper()
	corpo := `{"wabaId":"` + m.waba + `","phoneNumberId":"` + numero + `","token":"` + token + `"}`
	return pedirConexao(t, m.e, m.sessoes, sessao, corpo).Code
}

// Spec 030, item 16: sem sessão 401, atendente 403, dados ruins 400, número fora da conta e token recusado 422.
func TestConectarNumeroRecusas(t *testing.T) {
	m := novaMesaDoNumero(t)
	casos := []struct {
		nome, sessao, numero, token string
		status                      int
	}{
		{"sem sessão", "", m.numero, tokenDaMeta, http.StatusUnauthorized},
		{"atendente", "atd-a", m.numero, tokenDaMeta, http.StatusForbidden},
		{"número fora da conta", "adm-a", idNumerico(t), tokenDaMeta, http.StatusUnprocessableEntity},
		{"token recusado", "adm-a", m.numero, "EAAGoutrotokenqualquer00", http.StatusUnprocessableEntity},
		{"id inválido", "adm-a", "x1", tokenDaMeta, http.StatusBadRequest},
	}
	for _, c := range casos {
		if st := m.pedir(t, c.sessao, c.numero, c.token); st != c.status {
			t.Errorf("%s = %d, quer %d", c.nome, st, c.status)
		}
	}
}

// Spec 030, item 16: o número confere na Meta, grava cifrado e devolve o webhook uma vez; repetido noutro escritório
// dá 409 sem tocar no canal do primeiro (isolamento de tenant).
func TestConectarNumero(t *testing.T) {
	m := novaMesaDoNumero(t)
	corpo := `{"wabaId":"` + m.waba + `","phoneNumberId":"` + m.numero + `","token":"` + tokenDaMeta + `"}`
	r := pedirConexao(t, m.e, m.sessoes, "adm-a", corpo)
	var n NumeroConectado
	if r.Code != http.StatusCreated || json.Unmarshal(r.Body.Bytes(), &n) != nil || n.NumeroExibido != "+55 11 4000-0000" ||
		!strings.HasPrefix(n.WebhookCaminho, "/webhooks/whatsapp/") || n.VerifyToken == "" || strings.Contains(r.Body.String(), tokenDaMeta) {
		t.Fatalf("conectar = %d %s", r.Code, r.Body)
	}
	if tok, err := m.e.Token(t.Context(), m.a); err != nil || tok != tokenDaMeta {
		t.Errorf("token decifrado = %q, %v", tok, err)
	}
	if st := m.pedir(t, "adm-b", m.numero, tokenDaMeta); st != http.StatusConflict {
		t.Errorf("outro escritório = %d", st)
	}
	var dono pgtype.UUID
	err := m.e.pool.QueryRow(t.Context(), "SELECT tenant_id FROM canais_whatsapp WHERE phone_number_id = $1", m.numero).Scan(&dono)
	if err != nil || dono != m.a {
		t.Errorf("dono do canal = %v, %v", dono, err)
	}
}
