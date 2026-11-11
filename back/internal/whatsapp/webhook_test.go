package whatsapp

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Cenários da spec 001 cobertos aqui (fatia A): 1, 2, 4, 5, 13 e o limite de corpo.

const segredoDeTeste = "segredo-de-teste"

type cenario struct {
	pool        *pgxpool.Pool
	fila        *river.Client[pgx.Tx]
	handler     http.Handler
	token       string
	verifyToken string
	numero      string // phone_number_id do canal
}

func aleatorio(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// novoCenario cria um tenant e um canal só deste teste e o módulo ligado a eles.
func novoCenario(t *testing.T) cenario {
	t.Helper()
	pool := testebanco.Pool(t)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	c := cenario{pool: pool, fila: fila, token: aleatorio(t), verifyToken: aleatorio(t), numero: aleatorio(t)}
	_, err = pool.Exec(t.Context(), `
		WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id)
		INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		SELECT id, 'waba', $1, $2, $3 FROM t`,
		c.numero, meta.HashToken(c.token), meta.HashToken(c.verifyToken))
	if err != nil {
		t.Fatalf("criar canal: %v", err)
	}
	mux := http.NewServeMux()
	for _, r := range New(pool, fila, []byte(segredoDeTeste)).Rotas() {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	c.handler = mux
	return c
}

func assinar(corpo []byte) string {
	mac := hmac.New(sha256.New, []byte(segredoDeTeste))
	mac.Write(corpo)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (c cenario) postar(t *testing.T, token string, corpo []byte, assinatura string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/whatsapp/"+token, bytes.NewReader(corpo))
	if assinatura != "" {
		req.Header.Set("X-Hub-Signature-256", assinatura)
	}
	resp := httptest.NewRecorder()
	c.handler.ServeHTTP(resp, req)
	return resp
}

// gravados conta quantos webhooks com este corpo exato existem e quantos jobs apontam para eles.
func (c cenario) gravados(t *testing.T, corpo []byte) (webhooks, jobs int) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `
		SELECT count(DISTINCT w.id), count(j.id)
		FROM webhooks_whatsapp w
		LEFT JOIN river_job j ON j.kind = 'whatsapp.processar' AND j.args->>'webhook_id' = w.id::text
		WHERE w.corpo = $1`, corpo).Scan(&webhooks, &jobs)
	if err != nil {
		t.Fatal(err)
	}
	return webhooks, jobs
}

func TestVerificar(t *testing.T) {
	c := novoCenario(t)
	casos := []struct {
		nome, token, modo, verify, challenge string
		status                               int
	}{
		{"token certo devolve o challenge", c.token, "subscribe", c.verifyToken, "1158201444", http.StatusOK},
		{"verify_token errado", c.token, "subscribe", "errado", "1158201444", http.StatusForbidden},
		{"token da URL desconhecido", "desconhecido", "subscribe", c.verifyToken, "1158201444", http.StatusForbidden},
		{"hub.mode diferente de subscribe", c.token, "outro", c.verifyToken, "1158201444", http.StatusForbidden},
		{"challenge que não é número", c.token, "subscribe", c.verifyToken, "<script>alert(1)</script>", http.StatusForbidden},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			q := url.Values{"hub.mode": {caso.modo}, "hub.challenge": {caso.challenge}, "hub.verify_token": {caso.verify}}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/webhooks/whatsapp/"+caso.token+"?"+q.Encode(), nil)
			resp := httptest.NewRecorder()
			c.handler.ServeHTTP(resp, req)
			if resp.Code != caso.status {
				t.Fatalf("GET verificar = %d, quero %d", resp.Code, caso.status)
			}
			if caso.status == http.StatusOK && resp.Body.String() != caso.challenge {
				t.Errorf("corpo = %q, quero %q", resp.Body.String(), caso.challenge)
			}
			if caso.status != http.StatusOK && strings.Contains(resp.Body.String(), caso.challenge) {
				t.Error("devolveu o challenge sem validar")
			}
		})
	}
}

func TestReceber_Valido(t *testing.T) {
	c := novoCenario(t)
	corpo := []byte(`{"object":"whatsapp_business_account","teste":"` + aleatorio(t) + `"}`)
	if resp := c.postar(t, c.token, corpo, assinar(corpo)); resp.Code != http.StatusOK {
		t.Fatalf("POST webhook = %d, quero 200", resp.Code)
	}
	if webhooks, jobs := c.gravados(t, corpo); webhooks != 1 || jobs != 1 {
		t.Errorf("webhooks, jobs = %d, %d; quero 1, 1", webhooks, jobs)
	}
}

func TestReceber_AssinaturaInvalidaNaoGravaNada(t *testing.T) {
	c := novoCenario(t)
	corpo := []byte(`{"teste":"` + aleatorio(t) + `"}`)
	alterado := append(bytes.Clone(corpo), ' ')
	casos := map[string]struct {
		corpo      []byte
		assinatura string
	}{
		"sem assinatura":    {corpo, ""},
		"assinatura errada": {corpo, "sha256=" + hex.EncodeToString(make([]byte, 32))},
		"sem o prefixo":     {corpo, assinar(corpo)[len("sha256="):]},
		"corpo alterado":    {alterado, assinar(corpo)},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			if resp := c.postar(t, c.token, caso.corpo, caso.assinatura); resp.Code != http.StatusUnauthorized {
				t.Fatalf("POST webhook = %d, quero 401", resp.Code)
			}
			if webhooks, _ := c.gravados(t, caso.corpo); webhooks != 0 {
				t.Fatalf("gravou %d webhook(s) sem assinatura válida", webhooks)
			}
		})
	}
}

// A Meta assina o corpo com unicode escapado; a assinatura vale sobre os bytes crus, nunca sobre JSON re-serializado.
func TestReceber_UnicodeEscapadoGuardaBytesCrus(t *testing.T) {
	c := novoCenario(t)
	corpo := []byte(`{"texto":"olá, tudo bem? 😀","teste":"` + aleatorio(t) + `"}`)
	if resp := c.postar(t, c.token, corpo, assinar(corpo)); resp.Code != http.StatusOK {
		t.Fatalf("POST webhook = %d, quero 200", resp.Code)
	}
	if webhooks, _ := c.gravados(t, corpo); webhooks != 1 {
		t.Fatal("o corpo gravado não é byte a byte o que a Meta assinou")
	}
}

func TestReceber_TokenDesconhecido(t *testing.T) {
	c := novoCenario(t)
	corpo := []byte(`{"teste":"` + aleatorio(t) + `"}`)
	if resp := c.postar(t, "desconhecido", corpo, assinar(corpo)); resp.Code != http.StatusNotFound {
		t.Fatalf("POST webhook = %d, quero 404", resp.Code)
	}
	if webhooks, _ := c.gravados(t, corpo); webhooks != 0 {
		t.Fatal("gravou webhook de token desconhecido")
	}
}

func TestReceber_CorpoAcimaDoLimite(t *testing.T) {
	c := novoCenario(t)
	corpo := bytes.Repeat([]byte("a"), meta.CorpoMax+1)
	if resp := c.postar(t, c.token, corpo, assinar(corpo)); resp.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("POST webhook = %d, quero 413", resp.Code)
	}
}
