package instagram

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 005, cenários 7, 13 e "token vencido", do lado do cliente da API com Login do Instagram.

// pedidoMeta é o que a Meta falsa recebeu numa chamada.
type pedidoMeta struct {
	caminho, auth string
	json          map[string]any
}

// metaFalsa responde o envio com um message_id; com erro, responde 400 com ele.
type metaFalsa struct {
	mu      sync.Mutex
	pedidos []pedidoMeta
	erro    string
}

func novaMetaFalsa(t *testing.T) (*metaFalsa, *httptest.Server) {
	t.Helper()
	m := &metaFalsa{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := pedidoMeta{caminho: r.URL.Path, auth: r.Header.Get("Authorization")}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&p.json); err != nil {
			t.Errorf("corpo do envio não é JSON: %v", err)
		}
		m.mu.Lock()
		m.pedidos = append(m.pedidos, p)
		resposta := m.erro
		m.mu.Unlock()
		if resposta != "" {
			w.WriteHeader(http.StatusBadRequest)
		} else {
			resposta = `{"recipient_id":"igsid","message_id":"mid.teste"}`
		}
		if _, err := io.WriteString(w, resposta); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	return m, srv
}

func (m *metaFalsa) falhar(erro string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.erro = erro
}

func (m *metaFalsa) recebidos() []pedidoMeta {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]pedidoMeta(nil), m.pedidos...)
}

// escritorio é um tenant com uma conta do Instagram só deste teste.
type escritorio struct {
	tenant pgtype.UUID
	conta  string
	token  string
}

func novaCifra(t *testing.T) *cifra.Cifra {
	t.Helper()
	chave := make([]byte, 32)
	if _, err := rand.Read(chave); err != nil {
		t.Fatal(err)
	}
	c, err := cifra.New(base64.StdEncoding.EncodeToString(chave))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// novoEscritorio cria o tenant e o canal; com gravar, guarda o token pelo próprio cliente.
func novoEscritorio(t *testing.T, pool *pgxpool.Pool, e *Envio, gravar bool) escritorio {
	t.Helper()
	esc := escritorio{conta: aleatorio(t), token: "IGAA" + aleatorio(t)}
	err := pool.QueryRow(t.Context(), `
		WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id)
		INSERT INTO canais_instagram (tenant_id, ig_conta_id) SELECT id, $1 FROM t RETURNING tenant_id`,
		esc.conta).Scan(&esc.tenant)
	if err != nil {
		t.Fatalf("criar canal: %v", err)
	}
	if gravar {
		if err := e.GravarToken(t.Context(), esc.tenant, esc.conta, esc.token); err != nil {
			t.Fatalf("gravar token: %v", err)
		}
	}
	return esc
}

func novoEnvio(t *testing.T) (*Envio, *metaFalsa, *pgxpool.Pool) {
	t.Helper()
	pool := testebanco.Pool(t)
	m, srv := novaMetaFalsa(t)
	return NovoEnvio(pool, novaCifra(t), srv.Client(), srv.URL), m, pool
}

// campo lê um caminho do JSON recebido, como "message.text".
func campo(t *testing.T, corpo map[string]any, caminho string) any {
	t.Helper()
	var atual any = corpo
	for _, parte := range strings.Split(caminho, ".") {
		obj, ok := atual.(map[string]any)
		if !ok {
			t.Fatalf("%s: %v não é objeto", caminho, atual)
		}
		atual = obj[parte]
	}
	return atual
}

func TestEnviar_TextoPelaContaDoEscritorio(t *testing.T) {
	e, m, pool := novoEnvio(t)
	esc := novoEscritorio(t, pool, e, true)
	id, err := e.Enviar(t.Context(), esc.tenant, conversa.Envio{Para: "igsid-1", Texto: "Olá 👋"})
	if err != nil || id != "mid.teste" {
		t.Fatalf("Enviar = %q, %v", id, err)
	}
	p := m.recebidos()
	if len(p) != 1 {
		t.Fatalf("%d chamadas à Meta, queria 1", len(p))
	}
	if p[0].caminho != "/"+esc.conta+"/messages" || p[0].auth != "Bearer "+esc.token {
		t.Errorf("chamada a %s com %q", p[0].caminho, p[0].auth)
	}
	if campo(t, p[0].json, "recipient.id") != "igsid-1" || campo(t, p[0].json, "message.text") != "Olá 👋" {
		t.Errorf("corpo: %v", p[0].json)
	}
}

func TestEnviar_AnexoVaiPorPayloadURL(t *testing.T) {
	casos := map[string]string{"imagem": "image", "video": "video", "audio": "audio", "documento": "file"}
	for tipo, daMeta := range casos {
		t.Run(tipo, func(t *testing.T) {
			e, m, pool := novoEnvio(t)
			esc := novoEscritorio(t, pool, e, true)
			url := "https://nm.exemplo/v1/midias/publica/assinada"
			a := &conversa.Arquivo{Dados: []byte("bytes"), Mime: "x/y", Tipo: tipo, URL: url}
			if _, err := e.Enviar(t.Context(), esc.tenant, conversa.Envio{Para: "igsid-1", Arquivo: a}); err != nil {
				t.Fatal(err)
			}
			p := m.recebidos()
			if len(p) != 1 {
				t.Fatalf("%d chamadas à Meta, queria 1 (sem upload)", len(p))
			}
			if got := campo(t, p[0].json, "message.attachment.type"); got != daMeta {
				t.Errorf("type = %v, queria %s", got, daMeta)
			}
			if got := campo(t, p[0].json, "message.attachment.payload.url"); got != url {
				t.Errorf("payload.url = %v", got)
			}
		})
	}
}

func TestEnviar_AnexoSemURLNaoChamaAMeta(t *testing.T) {
	e, m, pool := novoEnvio(t)
	esc := novoEscritorio(t, pool, e, true)
	a := &conversa.Arquivo{Dados: []byte("bytes"), Mime: "image/jpeg", Tipo: "imagem"}
	if _, err := e.Enviar(t.Context(), esc.tenant, conversa.Envio{Para: "igsid-1", Arquivo: a}); !errors.Is(err, ErrSemURL) {
		t.Errorf("erro = %v, queria ErrSemURL", err)
	}
	if n := len(m.recebidos()); n != 0 {
		t.Errorf("%d chamadas à Meta", n)
	}
}

func TestEnviar_TokenVencidoViraErroEnvioSemOToken(t *testing.T) {
	var log bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	e, m, pool := novoEnvio(t)
	esc := novoEscritorio(t, pool, e, true)
	m.falhar(`{"error":{"message":"Error validating access token","type":"OAuthException","code":190}}`)
	_, err := e.Enviar(t.Context(), esc.tenant, conversa.Envio{Para: "igsid-1", Texto: "oi"})
	var recusa *meta.ErroEnvio
	if !errors.As(err, &recusa) || recusa.Codigo != meta.CodigoAcessoVencido || recusa.Status != http.StatusBadRequest {
		t.Fatalf("erro = %v, queria ErroEnvio 190/400", err)
	}
	if strings.Contains(err.Error(), esc.token) || strings.Contains(log.String(), esc.token) {
		t.Error("o token apareceu no erro ou no log")
	}
}

func TestEnviar_SemTokenNaoChamaAMeta(t *testing.T) {
	e, m, pool := novoEnvio(t)
	semToken := novoEscritorio(t, pool, e, false)
	var semCanal pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Sem canal') RETURNING id`).Scan(&semCanal); err != nil {
		t.Fatal(err)
	}
	for nome, tenant := range map[string]pgtype.UUID{"canal sem token": semToken.tenant, "sem canal": semCanal} {
		if _, err := e.Enviar(t.Context(), tenant, conversa.Envio{Para: "igsid-1", Texto: "oi"}); !errors.Is(err, meta.ErrSemCredencial) {
			t.Errorf("%s: erro = %v, queria ErrSemCredencial", nome, err)
		}
	}
	if n := len(m.recebidos()); n != 0 {
		t.Errorf("%d chamadas à Meta sem credencial", n)
	}
}

func TestEnviar_OutroEscritorioNaoUsaOTokenDoPrimeiro(t *testing.T) {
	e, m, pool := novoEnvio(t)
	a := novoEscritorio(t, pool, e, true)
	b := novoEscritorio(t, pool, e, true)
	if _, err := e.Enviar(t.Context(), b.tenant, conversa.Envio{Para: "igsid-1", Texto: "oi"}); err != nil {
		t.Fatal(err)
	}
	if p := m.recebidos()[0]; p.caminho != "/"+b.conta+"/messages" || p.auth != "Bearer "+b.token {
		t.Errorf("B enviou por %s com %q", p.caminho, p.auth)
	}
	if err := e.GravarToken(t.Context(), b.tenant, a.conta, "roubado"); !errors.Is(err, ErrCanalDesconhecido) {
		t.Errorf("B gravou token na conta de A: %v", err)
	}
	// O token de A copiado para a linha de B não decifra: o tenant é o dado associado.
	_, err := pool.Exec(t.Context(), `UPDATE canais_instagram SET token_cifrado =
		(SELECT token_cifrado FROM canais_instagram WHERE tenant_id = $1) WHERE tenant_id = $2`, a.tenant, b.tenant)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Enviar(t.Context(), b.tenant, conversa.Envio{Para: "igsid-1", Texto: "oi"}); err == nil {
		t.Error("B enviou com o token de A")
	}
	if n := len(m.recebidos()); n != 1 {
		t.Errorf("%d chamadas à Meta, queria só o primeiro envio de B", n)
	}
}
