package webhook

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

// recebido é um POST que chegou ao sistema do escritório (o servidor de teste).
type recebido struct {
	cab   http.Header
	corpo []byte
}

// destinoFalso responde com o status da vez e guarda o que recebeu.
type destinoFalso struct {
	mu        sync.Mutex
	status    int
	recebidos []recebido
}

func (d *destinoFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	corpo, _ := io.ReadAll(r.Body)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.recebidos = append(d.recebidos, recebido{cab: r.Header.Clone(), corpo: corpo})
	if d.status == http.StatusFound {
		w.Header().Set("Location", "https://example.com/outro")
	}
	w.WriteHeader(d.status)
	_, _ = w.Write([]byte(`{"cliente":"Maria da Silva","cpf":"123.456.789-00"}`)) // dado pessoal que não pode ir ao histórico
}

func (d *destinoFalso) lista() []recebido {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]recebido(nil), d.recebidos...)
}

type ambiente struct {
	pool             *pgxpool.Pool
	m                *Modulo
	h                http.Handler
	destino          *destinoFalso
	srv              *httptest.Server
	tenantA, tenantB pgtype.UUID
}

// novoAmbiente: example.com resolve para IP público na validação e a discagem cai no servidor de teste.
func novoAmbiente(t *testing.T) *ambiente {
	t.Helper()
	pool := testebanco.Pool(t)
	c, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	a := &ambiente{pool: pool, destino: &destinoFalso{status: http.StatusOK}}
	for _, alvo := range []*pgtype.UUID{&a.tenantA, &a.tenantB} {
		if err := pool.QueryRow(t.Context(), "INSERT INTO tenants (nome) VALUES ('wh') RETURNING id").Scan(alvo); err != nil {
			t.Fatal(err)
		}
	}
	a.srv = httptest.NewTLSServer(a.destino)
	t.Cleanup(a.srv.Close)
	a.m = New(pool, c, nil)
	a.m.resolver = resolvedorFalso{"example.com": "93.184.215.14"}
	tr := a.srv.Client().Transport.(*http.Transport).Clone()
	tr.DialContext = func(ctx context.Context, rede, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, rede, a.srv.Listener.Addr().String())
	}
	a.m.cliente = &http.Client{Transport: tr, CheckRedirect: a.m.cliente.CheckRedirect}
	v := sessoesFalsas{
		"admin-a": {TenantID: a.tenantA, Papel: sessao.Admin}, "atend-a": {TenantID: a.tenantA, Papel: sessao.Atendente},
		"admin-b": {TenantID: a.tenantB, Papel: sessao.Admin},
	}
	a.h = servidor.New(nil, "dev", a.m.Rotas(v)...)
	return a
}

func (a *ambiente) chamar(t *testing.T, metodo, caminho, cookie, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, bytes.NewReader([]byte(corpo)))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	if corpo != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp := httptest.NewRecorder()
	a.h.ServeHTTP(resp, req)
	return resp
}

// criarDestino cadastra pela rota e devolve o destino com o segredo.
func (a *ambiente) criarDestino(t *testing.T, cookie, eventos string) destinoJSON {
	t.Helper()
	resp := a.chamar(t, http.MethodPost, "/v1/destinos-webhook", cookie,
		`{"nome":"Planilha","url":"https://example.com/nm","eventos":`+eventos+`}`)
	if resp.Code != http.StatusCreated {
		t.Fatalf("criar destino = %d %s", resp.Code, resp.Body)
	}
	var d destinoJSON
	if err := json.Unmarshal(resp.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func (a *ambiente) emitir(t *testing.T, tenant pgtype.UUID, e Evento, chave string) {
	t.Helper()
	err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error {
		return Emitir(t.Context(), tx, tenant, e, Fato{Chave: chave, Dados: map[string]string{"nome": "Ana"}})
	})
	if err != nil {
		t.Fatal(err)
	}
}

// entregas devolve os ids das entregas do destino, a mais nova primeiro.
func (a *ambiente) entregas(t *testing.T, destino string) []string {
	t.Helper()
	linhas, err := a.pool.Query(t.Context(), "SELECT id::text FROM entregas_webhook WHERE destino_id = $1 ORDER BY criada_em DESC", destino)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func (a *ambiente) jobs(t *testing.T, entrega string) int {
	t.Helper()
	var n int
	err := a.pool.QueryRow(t.Context(), "SELECT count(*) FROM river_job WHERE kind = 'webhook.entregar' AND args->>'entregaId' = $1", entrega).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// trabalhar roda o worker como o River rodaria a tentativa de número tentativa.
func (a *ambiente) trabalhar(t *testing.T, tenant pgtype.UUID, entrega string, tentativa int) error {
	t.Helper()
	job := &river.Job[EntregarArgs]{
		JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: len(esperas) + 1},
		Args:   EntregarArgs{TenantID: tenant.String(), EntregaID: entrega},
	}
	return NewEntregador(a.m).Work(t.Context(), job)
}

func (a *ambiente) campo(t *testing.T, sql string, args ...any) string {
	t.Helper()
	var s string
	if err := a.pool.QueryRow(t.Context(), sql, args...).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}
