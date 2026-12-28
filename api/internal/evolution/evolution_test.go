package evolution

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/evolution/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type cenario struct {
	m       *Modulo
	tenant  pgtype.UUID
	segredo string
	handler http.Handler
}

// novoCenario cria um escritório com instância conectada; base é a Evolution falsa (pode ser "").
func novoCenario(t *testing.T, base string) cenario {
	t.Helper()
	pool := testebanco.Pool(t)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	c := cenario{m: New(pool, http.DefaultClient, base, "chave-teste", "https://nm2.invalid")}
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Evo') RETURNING id`).Scan(&c.tenant); err != nil {
		t.Fatal(err)
	}
	if c.segredo, err = aleatorio(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.New(pool).GarantirInstancia(t.Context(), db.GarantirInstanciaParams{
		TenantID: c.tenant, NomeInstancia: "nm2-" + c.tenant.String(), SegredoWebhook: c.segredo,
	}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	for _, r := range c.m.Rotas(nil, fila) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	c.handler = mux
	return c
}

func (c cenario) postar(t *testing.T, segredo string, corpo any) int {
	t.Helper()
	bruto, _ := json.Marshal(corpo)
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/webhooks/evolution/"+segredo, bytes.NewReader(bruto)))
	return w.Code
}

// recebidaEm é a hora das mensagens de teste: recente, porque o uso do celular de quem não é contato só vale por 24 h.
var recebidaEm = time.Now().Unix()

func upsert(id, jid string, fromMe bool) map[string]any {
	return map[string]any{"event": "messages.upsert", "data": map[string]any{
		"key": map[string]any{"id": id, "remoteJid": jid, "fromMe": fromMe}, "pushName": "Cliente",
		"message": map[string]any{"conversation": "oi"}, "messageTimestamp": recebidaEm,
	}}
}

func (c cenario) mensagens(t *testing.T) int {
	t.Helper()
	var n int
	if err := c.m.pool.QueryRow(t.Context(), `SELECT count(*) FROM mensagens WHERE tenant_id = $1 AND canal = 'evolution'`, c.tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Spec 068: segredo errado é 401 sem gravar; fromMe, grupo e status ficam de fora; o mesmo id grava uma vez.
func TestWebhook(t *testing.T) {
	c := novoCenario(t, "")
	if code := c.postar(t, "errado", upsert("A1", "5511999990000@s.whatsapp.net", false)); code != http.StatusUnauthorized {
		t.Fatalf("segredo errado: %d, quero 401", code)
	}
	for _, corpo := range []any{
		upsert("A2", "5511999990000@s.whatsapp.net", true),
		upsert("A3", "120363000000000000@g.us", false),
		upsert("A4", "status@broadcast", false),
	} {
		if code := c.postar(t, c.segredo, corpo); code != http.StatusOK {
			t.Fatalf("ignorada: %d", code)
		}
	}
	if n := c.mensagens(t); n != 0 {
		t.Fatalf("gravou %d mensagens ignoradas ou com segredo errado", n)
	}
	if usos := c.usos(t); len(usos) != 1 || usos["551199990000"] != recebidaEm {
		t.Fatalf("uso do celular = %v, quero só o da conversa individual", usos)
	}
	for range 2 {
		if code := c.postar(t, c.segredo, upsert("B1", "5511999990000@s.whatsapp.net", false)); code != http.StatusOK {
			t.Fatalf("recebida: %d", code)
		}
	}
	if n := c.mensagens(t); n != 1 {
		t.Fatalf("mensagem repetida: %d linhas, quero 1", n)
	}
	var contatoCanal, fone string
	err := c.m.pool.QueryRow(t.Context(), `SELECT ct.canal, ct.id_externo FROM mensagens m JOIN conversas cv ON cv.id = m.conversa_id
		JOIN contatos ct ON ct.id = cv.contato_id WHERE m.tenant_id = $1`, c.tenant).Scan(&contatoCanal, &fone)
	if err != nil || contatoCanal != "whatsapp" || fone != "5511999990000" {
		t.Errorf("contato: %q %q %v; quero o contato do WhatsApp pelo telefone", contatoCanal, fone, err)
	}
	if code := c.postar(t, c.segredo, map[string]any{"event": "connection.update", "data": map[string]any{"state": "close"}}); code != http.StatusOK {
		t.Fatalf("connection.update: %d", code)
	}
	if i, _ := db.New(c.m.pool).Instancia(t.Context(), c.tenant); i.Estado != "desconectado" {
		t.Errorf("estado = %q, quero desconectado", i.Estado)
	}
}

// Envio pela Evolution falsa: rota da instância, apikey no header e key.id de volta.
func TestEnviarTexto(t *testing.T) {
	var caminho, chave string
	var corpo map[string]any
	falsa := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caminho, chave = r.URL.Path, r.Header.Get("apikey")
		_ = json.NewDecoder(r.Body).Decode(&corpo)
		_, _ = w.Write([]byte(`{"key":{"id":"EVO123","fromMe":true}}`))
	}))
	defer falsa.Close()
	c := novoCenario(t, falsa.URL)
	id, err := c.m.Enviar(t.Context(), c.tenant, conversa.Envio{Para: "5511999990000", Texto: "olá"})
	if err != nil || id != "EVO123" {
		t.Fatalf("Enviar = %q, %v", id, err)
	}
	if caminho != "/message/sendText/nm2-"+c.tenant.String() || chave != "chave-teste" || corpo["number"] != "5511999990000" || corpo["text"] != "olá" {
		t.Errorf("pedido: %s apikey=%q %v", caminho, chave, corpo)
	}
}

// Isolamento: outro escritório não lê a instância nem envia por ela.
func TestOutroTenantNaoUsaInstancia(t *testing.T) {
	c := novoCenario(t, "http://nao-chamar.invalid")
	var outro pgtype.UUID
	if err := c.m.pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Outro') RETURNING id`).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	if _, err := db.New(c.m.pool).Instancia(t.Context(), outro); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("outro tenant leu a instância: %v", err)
	}
	if _, err := c.m.Enviar(t.Context(), outro, conversa.Envio{Para: "1", Texto: "x"}); !errors.Is(err, ErrSemInstancia) {
		t.Errorf("outro tenant enviou: %v", err)
	}
}
