package temporeal

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// validadorFalso acha a identidade pelo hash do token, e revogar faz a sessão sumir como no banco.
type validadorFalso struct {
	mu      sync.Mutex
	porHash map[string]sessao.Identidade
}

func (v *validadorFalso) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	id, ok := v.porHash[hex.EncodeToString(hash)]
	if !ok {
		return sessao.Identidade{}, sessao.ErrSemSessao
	}
	return id, nil
}

func (v *validadorFalso) logar(token string, tenant, usuario pgtype.UUID) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.porHash[hex.EncodeToString(sessao.HashToken(token))] = sessao.Identidade{
		TenantID: tenant, UsuarioID: usuario, Papel: sessao.Atendente,
	}
}

func (v *validadorFalso) revogar(token string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.porHash, hex.EncodeToString(sessao.HashToken(token)))
}

type palco struct {
	hub   *Hub
	v     *validadorFalso
	url   string
	parar context.CancelFunc
}

// novoPalco sobe o handler num servidor de verdade, sem Postgres: os avisos entram por distribuir.
func novoPalco(t *testing.T) palco {
	t.Helper()
	hub, err := New("postgres://teste@127.0.0.1:1/teste")
	if err != nil {
		t.Fatal(err)
	}
	v := &validadorFalso{porHash: map[string]sessao.Identidade{}}
	vida, parar := context.WithCancel(context.Background())
	r := hub.Rotas(vida, v)[0]
	mux := http.NewServeMux()
	mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Cleanup(parar) // roda antes do Close: nenhum stream segura o servidor
	return palco{hub: hub, v: v, url: srv.URL + r.Caminho, parar: parar}
}

func uuid(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		t.Fatal(err)
	}
	return id
}

// conexao é a resposta já com o corpo embrulhado; o corpo fecha no fim do teste.
type conexao struct {
	status int
	header http.Header
	leitor *bufio.Reader
}

// abrir conecta com o cookie da sessão.
func (p palco) abrir(t *testing.T, token string) conexao {
	t.Helper()
	ctx, cancelar := context.WithTimeout(t.Context(), prazo)
	t.Cleanup(cancelar)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return conexao{status: resp.StatusCode, header: resp.Header, leitor: bufio.NewReader(resp.Body)}
}

// conectar abre o stream e consome a linha retry, que só sai depois de o handler assinar o hub.
func (p palco) conectar(t *testing.T, token string) *bufio.Reader {
	t.Helper()
	c := p.abrir(t, token)
	if c.status != http.StatusOK {
		t.Fatalf("status = %d, quero 200", c.status)
	}
	leitor := c.leitor
	if ev := lerEvento(t, leitor); !strings.HasPrefix(ev, "retry: ") {
		t.Fatalf("primeiro evento = %q, quero retry", ev)
	}
	return leitor
}

// lerEvento devolve as linhas até a linha em branco que fecha a mensagem SSE.
func lerEvento(t *testing.T, leitor *bufio.Reader) string {
	t.Helper()
	var linhas []string
	for {
		linha, err := leitor.ReadString('\n')
		if err != nil {
			t.Fatalf("ler evento: %v", err)
		}
		if linha == "\n" {
			return strings.Join(linhas, "\n")
		}
		linhas = append(linhas, strings.TrimSuffix(linha, "\n"))
	}
}

func (p palco) avisar(t *testing.T, tenant pgtype.UUID, idConv pgtype.UUID, tipo string) {
	t.Helper()
	payload, err := json.Marshal(Aviso{TenantID: tenant, ConversaID: idConv, Tipo: tipo})
	if err != nil {
		t.Fatal(err)
	}
	p.hub.distribuir(string(payload))
}

// encerrado espera o servidor fechar o corpo; pings no caminho são aceitos.
func encerrado(t *testing.T, leitor *bufio.Reader) {
	t.Helper()
	resto, err := io.ReadAll(leitor)
	if err != nil {
		t.Fatalf("o stream não fechou: %v", err)
	}
	if s := strings.ReplaceAll(string(resto), ": ping\n\n", ""); s != "" {
		t.Fatalf("sobrou %q depois do fim", s)
	}
}

const (
	tenantA    = "00000000-0000-0000-0000-00000000000a"
	tenantB    = "00000000-0000-0000-0000-00000000000b"
	usuarioA   = "00000000-0000-0000-0000-0000000000a1"
	usuarioB   = "00000000-0000-0000-0000-0000000000b1"
	idConversa = "00000000-0000-0000-0000-0000000000c1"
)

func TestEventos_SemSessaoDa401(t *testing.T) {
	p := novoPalco(t)
	for _, token := range []string{"", "desconhecido"} {
		if resp := p.abrir(t, token); resp.status != http.StatusUnauthorized {
			t.Errorf("token %q: status = %d, quero 401", token, resp.status)
		}
	}
}

// Cenário 19: o servidor manda o intervalo de reconexão sorteado antes de qualquer aviso.
func TestEventos_PrimeiraLinhaEhRetrySorteado(t *testing.T) {
	p := novoPalco(t)
	p.v.logar("ta", uuid(t, tenantA), uuid(t, usuarioA))
	resp := p.abrir(t, "ta")
	if tipo := resp.header.Get("Content-Type"); tipo != "text/event-stream" {
		t.Errorf("Content-Type = %q", tipo)
	}
	if cache := resp.header.Get("Cache-Control"); cache != "no-cache" {
		t.Errorf("Cache-Control = %q", cache)
	}
	if buffer := resp.header.Get("X-Accel-Buffering"); buffer != "no" {
		t.Errorf("X-Accel-Buffering = %q", buffer)
	}
	ev := lerEvento(t, resp.leitor)
	ms, err := strconv.Atoi(strings.TrimPrefix(ev, "retry: "))
	if err != nil || ms < 2000 || ms > 8000 {
		t.Fatalf("primeiro evento = %q, quero retry entre 2000 e 8000", ev)
	}
}

// Cenário 17: o aviso sai só como tipo e conversa, e só para as telas do tenant dele.
func TestEventos_AvisoSoChegaAoTenantDaSessao(t *testing.T) {
	p := novoPalco(t)
	a, b := uuid(t, tenantA), uuid(t, tenantB)
	p.v.logar("ta", a, uuid(t, usuarioA))
	p.v.logar("tb", b, uuid(t, usuarioB))
	telaA, telaB := p.conectar(t, "ta"), p.conectar(t, "tb")

	p.avisar(t, a, uuid(t, idConversa), "mensagem.criada.v1")
	p.avisar(t, b, uuid(t, idConversa), "conversa.lida.v1")

	quero := `data: {"tipo":"mensagem.criada.v1","conversaId":"` + idConversa + `"}`
	if ev := lerEvento(t, telaA); ev != quero {
		t.Fatalf("tela A recebeu %q, quero %q", ev, quero)
	}
	// O primeiro evento de B é o aviso dele: o do tenant A não passou antes.
	if ev := lerEvento(t, telaB); !strings.Contains(ev, "conversa.lida.v1") || strings.Contains(ev, "tenantId") {
		t.Fatalf("tela B recebeu %q", ev)
	}
}

// Cenário 23: a 11ª conexão do mesmo usuário recebe 429; outro usuário não é afetado.
func TestEventos_DecimaPrimeiraConexaoRecebe429(t *testing.T) {
	p := novoPalco(t)
	p.v.logar("ta", uuid(t, tenantA), uuid(t, usuarioA))
	p.v.logar("tb", uuid(t, tenantA), uuid(t, usuarioB))
	for range conexoesPorUsuario {
		p.conectar(t, "ta")
	}
	resp := p.abrir(t, "ta")
	if resp.status != http.StatusTooManyRequests || resp.header.Get("Retry-After") == "" {
		t.Fatalf("11ª conexão: status = %d, Retry-After = %q; quero 429 com Retry-After",
			resp.status, resp.header.Get("Retry-After"))
	}
	p.conectar(t, "tb")
}

// Cenário 21: no tique do ping a sessão é reconferida; revogada, o stream fecha.
func TestEventos_SessaoRevogadaFechaStream(t *testing.T) {
	antes := intervaloDoPing
	intervaloDoPing = 20 * time.Millisecond
	t.Cleanup(func() { intervaloDoPing = antes })
	p := novoPalco(t)
	p.v.logar("ta", uuid(t, tenantA), uuid(t, usuarioA))
	tela := p.conectar(t, "ta")
	if ev := lerEvento(t, tela); ev != ": ping" {
		t.Fatalf("evento = %q, quero o ping", ev)
	}

	p.v.revogar("ta")

	encerrado(t, tela)
}

// SIGTERM: cancelar a vida do processo fecha os streams para o Shutdown não esperar.
func TestEventos_VidaCanceladaFechaStream(t *testing.T) {
	p := novoPalco(t)
	p.v.logar("ta", uuid(t, tenantA), uuid(t, usuarioA))
	tela := p.conectar(t, "ta")

	p.parar()

	encerrado(t, tela)
}
