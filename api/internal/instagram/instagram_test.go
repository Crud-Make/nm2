package instagram

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

const (
	segredoDeTeste = "segredo-de-teste"
	verifyDeTeste  = "verifica-ig"
)

type cenario struct {
	pool    *pgxpool.Pool
	handler http.Handler
	conta   string // ig_conta_id do canal
}

func aleatorio(t *testing.T) string {
	t.Helper()
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// novoCenario cria um escritório com uma conta do Instagram só deste teste.
func novoCenario(t *testing.T) cenario {
	t.Helper()
	pool := testebanco.Pool(t)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	c := cenario{pool: pool, conta: aleatorio(t)}
	_, err = pool.Exec(t.Context(), `
		WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id)
		INSERT INTO canais_instagram (tenant_id, ig_conta_id) SELECT id, $1 FROM t`, c.conta)
	if err != nil {
		t.Fatalf("criar canal: %v", err)
	}
	mux := http.NewServeMux()
	for _, r := range New(pool, fila, []byte(segredoDeTeste), meta.HashToken(verifyDeTeste)).Rotas() {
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

// ev monta um item de messaging; campos vazios ficam de fora.
func ev(de, para string, ts int64, campos map[string]any) map[string]any {
	e := map[string]any{"sender": map[string]any{"id": de}, "recipient": map[string]any{"id": para}, "timestamp": ts}
	for k, v := range campos {
		e[k] = v
	}
	return e
}

func corpoIG(t *testing.T, conta string, eventos ...map[string]any) []byte {
	t.Helper()
	corpo, err := json.Marshal(map[string]any{
		"object": "instagram",
		"entry":  []map[string]any{{"id": conta, "time": 1, "messaging": eventos}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return corpo
}

func (c cenario) processarCorpo(t *testing.T, corpo []byte) string {
	t.Helper()
	var id string
	if err := c.pool.QueryRow(t.Context(), "INSERT INTO webhooks_instagram (corpo) VALUES ($1) RETURNING id::text", corpo).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := processar(t.Context(), c.pool, id); err != nil {
		t.Fatalf("processar: %v", err)
	}
	return id
}

type linha struct {
	tipo, direcao, status string
	reacao                *string
}

func (c cenario) mensagem(t *testing.T, mid string) linha {
	t.Helper()
	var l linha
	err := c.pool.QueryRow(t.Context(), `
		SELECT m.tipo, m.direcao, m.status, m.reacao FROM mensagens m
		JOIN canais_instagram ca ON ca.tenant_id = m.tenant_id
		WHERE ca.ig_conta_id = $1 AND m.canal = 'instagram' AND m.id_externo = $2`, c.conta, mid).
		Scan(&l.tipo, &l.direcao, &l.status, &l.reacao)
	if err != nil {
		t.Fatalf("mensagem %s: %v", mid, err)
	}
	return l
}

func (c cenario) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := c.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestVerificar(t *testing.T) {
	c := novoCenario(t)
	for nome, caso := range map[string]struct {
		verify string
		status int
	}{"token certo": {verifyDeTeste, http.StatusOK}, "token errado": {"errado", http.StatusForbidden}} {
		t.Run(nome, func(t *testing.T) {
			q := url.Values{"hub.mode": {"subscribe"}, "hub.challenge": {"777"}, "hub.verify_token": {caso.verify}}
			resp := httptest.NewRecorder()
			c.handler.ServeHTTP(resp, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/webhooks/instagram?"+q.Encode(), nil))
			if resp.Code != caso.status || (caso.status == http.StatusOK && resp.Body.String() != "777") {
				t.Fatalf("esperava %d, veio %d %q", caso.status, resp.Code, resp.Body.String())
			}
		})
	}
}

func TestReceber(t *testing.T) {
	c := novoCenario(t)
	corpo := corpoIG(t, c.conta, ev("cliente", c.conta, 1000, map[string]any{"message": map[string]any{"mid": aleatorio(t), "text": "oi"}}))
	for nome, caso := range map[string]struct {
		assinatura string
		status     int
		gravados   int
	}{"assinado": {assinar(corpo), http.StatusOK, 1}, "sem assinatura": {"", http.StatusUnauthorized, 0}} {
		t.Run(nome, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/instagram", bytes.NewReader(corpo))
			req.Header.Set("X-Hub-Signature-256", caso.assinatura)
			resp := httptest.NewRecorder()
			c.handler.ServeHTTP(resp, req)
			antes := c.contar(t, "SELECT count(*) FROM webhooks_instagram WHERE corpo = $1", corpo)
			if resp.Code != caso.status || antes < caso.gravados || (caso.gravados == 0 && antes > 1) {
				t.Fatalf("esperava %d e %d gravado(s); veio %d e %d", caso.status, caso.gravados, resp.Code, antes)
			}
		})
	}
}
