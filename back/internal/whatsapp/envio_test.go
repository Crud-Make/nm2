package whatsapp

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

// Spec 005, cenários 7, 13, 14 e 15 e "token vencido", do lado do cliente da Cloud API.

// pedidoMeta é o que a Meta falsa recebeu numa chamada.
type pedidoMeta struct {
	caminho, auth string
	json          map[string]any    // corpo do POST /messages
	campos        map[string]string // campos do multipart do POST /media
	arquivo       []byte
	arquivoTipo   string
}

// metaFalsa responde o upload com um media id e o envio com um wamid; com erro, responde 400 com ele.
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
		if strings.HasSuffix(r.URL.Path, "/media") {
			lerUpload(t, w, r, &p)
		} else if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&p.json); err != nil {
			t.Errorf("corpo do envio não é JSON: %v", err)
		}
		m.mu.Lock()
		m.pedidos = append(m.pedidos, p)
		erro := m.erro
		m.mu.Unlock()
		resposta := `{"messaging_product":"whatsapp","messages":[{"id":"wamid.teste"}]}`
		switch {
		case erro != "":
			w.WriteHeader(http.StatusBadRequest)
			resposta = erro
		case strings.HasSuffix(r.URL.Path, "/media"):
			resposta = `{"id":"midia-1"}`
		}
		if _, err := io.WriteString(w, resposta); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	return m, srv
}

// lerUpload percorre as partes do multipart: os campos de texto e o arquivo em "file".
func lerUpload(t *testing.T, w http.ResponseWriter, r *http.Request, p *pedidoMeta) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	partes, err := r.MultipartReader()
	if err != nil {
		t.Errorf("upload não é multipart: %v", err)
		return
	}
	p.campos = map[string]string{}
	for {
		parte, err := partes.NextPart()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Errorf("ler multipart: %v", err)
			return
		}
		dados, err := io.ReadAll(parte)
		if err != nil {
			t.Errorf("ler parte %s: %v", parte.FormName(), err)
			return
		}
		if parte.FormName() == "file" {
			p.arquivo, p.arquivoTipo = dados, parte.Header.Get("Content-Type")
		} else {
			p.campos[parte.FormName()] = string(dados)
		}
	}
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

// escritorio é um tenant com um número do WhatsApp só deste teste.
type escritorio struct {
	tenant pgtype.UUID
	numero string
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
	esc := escritorio{numero: aleatorio(t), token: "EAAG" + aleatorio(t)}
	err := pool.QueryRow(t.Context(), `
		WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id)
		INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		SELECT id, 'waba', $1, $2, $2 FROM t RETURNING tenant_id`,
		esc.numero, meta.HashToken(aleatorio(t))).Scan(&esc.tenant)
	if err != nil {
		t.Fatalf("criar canal: %v", err)
	}
	if gravar {
		if err := e.GravarToken(t.Context(), esc.tenant, esc.numero, esc.token); err != nil {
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

// campo lê um caminho do JSON recebido, como "text.body".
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

func TestEnviar_TextoVaiAoWaIDComoAMetaMandou(t *testing.T) {
	e, m, pool := novoEnvio(t)
	esc := novoEscritorio(t, pool, e, true)
	// wa_id brasileiro sem o 9º dígito (spec 005, cenário 14): vai exatamente assim.
	id, err := e.Enviar(t.Context(), esc.tenant, conversa.Envio{Para: "551187654321", Texto: "Olá 👋"})
	if err != nil || id != "wamid.teste" {
		t.Fatalf("Enviar = %q, %v", id, err)
	}
	p := m.recebidos()
	if len(p) != 1 {
		t.Fatalf("%d chamadas à Meta, queria 1", len(p))
	}
	if p[0].caminho != "/"+esc.numero+"/messages" || p[0].auth != "Bearer "+esc.token {
		t.Errorf("chamada a %s com %q", p[0].caminho, p[0].auth)
	}
	for caminho, quer := range map[string]any{
		"messaging_product": "whatsapp", "to": "551187654321", "type": "text", "text.body": "Olá 👋",
	} {
		if got := campo(t, p[0].json, caminho); got != quer {
			t.Errorf("%s = %v, queria %v", caminho, got, quer)
		}
	}
}

func TestEnviar_MidiaSobeEmMultipartEEnviaPeloID(t *testing.T) {
	casos := []struct {
		nome    string
		arquivo conversa.Arquivo
		campos  map[string]any
		ausente string
	}{
		{"áudio de voz", conversa.Arquivo{Mime: "audio/ogg", Tipo: "audio", Voz: true},
			map[string]any{"type": "audio", "audio.id": "midia-1", "audio.voice": true}, ""},
		{"documento", conversa.Arquivo{Mime: "application/pdf", Tipo: "documento", NomeArquivo: "contrato.pdf", Legenda: "Segue"},
			map[string]any{"type": "document", "document.id": "midia-1", "document.filename": "contrato.pdf", "document.caption": "Segue"}, ""},
		{"imagem sem legenda", conversa.Arquivo{Mime: "image/jpeg", Tipo: "imagem"},
			map[string]any{"type": "image", "image.id": "midia-1"}, "image.caption"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e, m, pool := novoEnvio(t)
			esc := novoEscritorio(t, pool, e, true)
			c.arquivo.Dados = []byte("bytes-do-" + c.arquivo.Tipo)
			if _, err := e.Enviar(t.Context(), esc.tenant, conversa.Envio{Para: "5511", Arquivo: &c.arquivo}); err != nil {
				t.Fatal(err)
			}
			p := m.recebidos()
			if len(p) != 2 {
				t.Fatalf("%d chamadas à Meta, queria upload e envio", len(p))
			}
			subida := p[0]
			if subida.caminho != "/"+esc.numero+"/media" || subida.auth != "Bearer "+esc.token {
				t.Errorf("upload em %s com %q", subida.caminho, subida.auth)
			}
			if subida.campos["messaging_product"] != "whatsapp" || subida.campos["type"] != c.arquivo.Mime {
				t.Errorf("campos do upload: %v", subida.campos)
			}
			if !bytes.Equal(subida.arquivo, c.arquivo.Dados) || subida.arquivoTipo != c.arquivo.Mime {
				t.Errorf("arquivo do upload: %q (%s)", subida.arquivo, subida.arquivoTipo)
			}
			for caminho, quer := range c.campos {
				if got := campo(t, p[1].json, caminho); got != quer {
					t.Errorf("%s = %v, queria %v", caminho, got, quer)
				}
			}
			if c.ausente != "" && campo(t, p[1].json, c.ausente) != nil {
				t.Errorf("%s veio sem ter sido pedido", c.ausente)
			}
		})
	}
}

func TestEnviar_JanelaFechadaViraErroEnvioSemOToken(t *testing.T) {
	var log bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	e, m, pool := novoEnvio(t)
	esc := novoEscritorio(t, pool, e, true)
	m.falhar(`{"error":{"message":"Re-engagement message","type":"OAuthException","code":131047,"fbtrace_id":"x"}}`)
	_, err := e.Enviar(t.Context(), esc.tenant, conversa.Envio{Para: "5511", Texto: "oi"})
	var recusa *meta.ErroEnvio
	if !errors.As(err, &recusa) || recusa.Codigo != meta.CodigoJanelaFechada || recusa.Status != http.StatusBadRequest {
		t.Fatalf("erro = %v, queria ErroEnvio 131047/400", err)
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
		if _, err := e.Enviar(t.Context(), tenant, conversa.Envio{Para: "5511", Texto: "oi"}); !errors.Is(err, meta.ErrSemCredencial) {
			t.Errorf("%s: erro = %v, queria ErrSemCredencial", nome, err)
		}
		if _, err := e.Token(t.Context(), tenant); !errors.Is(err, meta.ErrSemCredencial) {
			t.Errorf("%s: Token = %v, queria ErrSemCredencial", nome, err)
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
	if _, err := e.Enviar(t.Context(), b.tenant, conversa.Envio{Para: "5511", Texto: "oi"}); err != nil {
		t.Fatal(err)
	}
	if p := m.recebidos()[0]; p.caminho != "/"+b.numero+"/messages" || p.auth != "Bearer "+b.token {
		t.Errorf("B enviou por %s com %q", p.caminho, p.auth)
	}
	if err := e.GravarToken(t.Context(), b.tenant, a.numero, "roubado"); !errors.Is(err, ErrCanalDesconhecido) {
		t.Errorf("B gravou token no número de A: %v", err)
	}
	// O token de A copiado para a linha de B não decifra: o tenant é o dado associado.
	_, err := pool.Exec(t.Context(), `UPDATE canais_whatsapp SET token_cifrado =
		(SELECT token_cifrado FROM canais_whatsapp WHERE tenant_id = $1) WHERE tenant_id = $2`, a.tenant, b.tenant)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Enviar(t.Context(), b.tenant, conversa.Envio{Para: "5511", Texto: "oi"}); err == nil {
		t.Error("B enviou com o token de A")
	}
	if n := len(m.recebidos()); n != 1 {
		t.Errorf("%d chamadas à Meta, queria só o primeiro envio de B", n)
	}
}
