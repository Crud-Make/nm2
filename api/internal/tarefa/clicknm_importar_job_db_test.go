package tarefa

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-K, fases estrutura e campos: o job contra o ClickUp falso e o Postgres.

// transporteContado conta os caminhos pedidos, responde 503 no pedido de número falharNo (1 = o primeiro) e 403 a
// todo caminho terminado em falharEm.
type transporteContado struct {
	base     http.RoundTripper
	mu       sync.Mutex
	caminhos []string
	falharNo int
	falharEm string
	// statusEm é o status do falharEm; 0 = 403.
	statusEm int
}

func (tc *transporteContado) RoundTrip(r *http.Request) (*http.Response, error) {
	tc.mu.Lock()
	tc.caminhos = append(tc.caminhos, r.URL.Path)
	n := len(tc.caminhos)
	tc.mu.Unlock()
	if n == tc.falharNo {
		return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
	}
	if tc.falharEm != "" && strings.HasSuffix(r.URL.Path, tc.falharEm) {
		return &http.Response{StatusCode: cmp.Or(tc.statusEm, http.StatusForbidden), Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"err":"no access","ECODE":"GOAL_001"}`)), Request: r}, nil
	}
	return tc.base.RoundTrip(r)
}

func (tc *transporteContado) pedidos(trecho string) int {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	n := 0
	for _, c := range tc.caminhos {
		if strings.Contains(c, trecho) {
			n++
		}
	}
	return n
}

type importacaoTeste struct {
	pool *pgxpool.Pool
	q    *db.Queries
	e    escritorio
	s    *clickupteste.Servidor
	t    *transporteContado
	w    *ImportadorClickUp
	c    *cifra.Cifra
	id   pgtype.UUID
}

func cifraDeTeste(t *testing.T) *cifra.Cifra {
	t.Helper()
	c, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// novaImportacaoTeste cria o escritório, a importação na fila com o token cifrado e o worker apontado para o falso.
func novaImportacaoTeste(t *testing.T) *importacaoTeste {
	t.Helper()
	pool := testebanco.Pool(t)
	it := &importacaoTeste{pool: pool, q: db.New(pool), e: novoEscritorio(t, pool), s: clickupteste.Novo(t), c: cifraDeTeste(t)}
	it.t = &transporteContado{base: it.s.Client().Transport}
	var dormido atomic.Int64 // o relógio anda o que o cliente dormiria: parado, passar do teto por minuto gira até a hora de verdade
	semDormir := clickup.ComRelogio(func() time.Time { return time.Now().Add(time.Duration(dormido.Load())) },
		func(_ context.Context, d time.Duration) error { dormido.Add(int64(d)); return nil })
	cliente := func(token string) *clickup.Cliente {
		return it.s.Cliente(token, clickup.ComHTTP(&http.Client{Transport: it.t}), semDormir)
	}
	arq, err := midia.New(pool, midia.Config{Dir: t.TempDir(), ChaveURL: []byte("chave-de-teste-da-midia-32-bytes"), URLPublica: "http://teste"})
	if err != nil {
		t.Fatal(err)
	}
	it.w = NovoImportadorClickUp(pool, arq, it.c, cliente, MascaraDeTeste)
	cifrado, err := it.c.Cifrar([]byte(clickupteste.Token), it.e.tenant.Bytes[:])
	if err != nil {
		t.Fatal(err)
	}
	if it.id, err = it.q.CriarImportacao(t.Context(), db.CriarImportacaoParams{TenantID: it.e.tenant, Fonte: FonteClickUp,
		WorkspaceID: clickupteste.WorkspaceID, WorkspaceNome: "Escritório Teste", TokenCifrado: cifrado, CriadaPor: it.e.usuario}); err != nil {
		t.Fatal(err)
	}
	donoNoEspacoPrivado(t, it)
	return it
}

// donoNoEspacoPrivado põe o administrador do escritório entre os membros do espaço 7001, que é privado: sem isso ele fica
// inteiro de fora (spec 102, cenário 9).
func donoNoEspacoPrivado(t *testing.T, it *importacaoTeste) {
	t.Helper()
	var email string
	if err := it.pool.QueryRow(t.Context(), `SELECT email FROM usuarios WHERE id = $1`, it.e.usuario).Scan(&email); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"spaces_9001.json", "spaces_9001_dois_espacos.json"} {
		it.s.Trocar(f, `"members":[`, `"members":[{"user":{"id":190,"username":"Dona","email":"`+email+`"}},`)
	}
}

// confirmar aceita a prévia que está aguardando.
func (it *importacaoTeste) confirmar(t *testing.T) {
	t.Helper()
	if n, err := it.q.ConfirmarImportacao(t.Context(), db.ConfirmarImportacaoParams{TenantID: it.e.tenant, ID: it.id}); err != nil || n != 1 {
		t.Fatalf("confirmar = %d, %v", n, err)
	}
}

// rodarPrevia roda o job até a prévia e exige aguardando.
func (it *importacaoTeste) rodarPrevia(t *testing.T) previaImportacao {
	t.Helper()
	if err := it.rodar(t, 1); err != nil {
		t.Fatal(err)
	}
	l, _ := it.estado(t)
	var p previaImportacao
	if l.Estado != "aguardando" || json.Unmarshal(l.Previa, &p) != nil {
		t.Fatalf("estado = %s, prévia %s; quer aguardando", l.Estado, l.Previa)
	}
	return p
}

// pularPrevia confirma sem prévia, para o teste que só olha a gravação.
func (it *importacaoTeste) pularPrevia(t *testing.T) {
	t.Helper()
	if _, err := it.pool.Exec(t.Context(), `UPDATE importacoes SET confirmada_em = now() WHERE tenant_id = $1 AND id = $2`, it.e.tenant, it.id); err != nil {
		t.Fatal(err)
	}
}

func (it *importacaoTeste) rodar(t *testing.T, tentativa int) error {
	t.Helper()
	job := &river.Job[ImportarClickUpArgs]{JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: tentativasImportacao},
		Args: ImportarClickUpArgs{TenantID: it.e.tenant.String(), ImportacaoID: it.id.String()}}
	return it.w.Work(t.Context(), job)
}

func (it *importacaoTeste) estado(t *testing.T) (db.BuscarImportacaoRow, relatorioImportacao) {
	t.Helper()
	l, err := it.q.BuscarImportacao(t.Context(), db.BuscarImportacaoParams{TenantID: it.e.tenant, ID: it.id})
	if err != nil {
		t.Fatal(err)
	}
	var r relatorioImportacao
	if len(l.Relatorio) > 0 {
		if err := json.Unmarshal(l.Relatorio, &r); err != nil {
			t.Fatal(err)
		}
	}
	return l, r
}

func (it *importacaoTeste) contar(t *testing.T, sql string) int {
	t.Helper()
	var n int
	if err := it.pool.QueryRow(t.Context(), sql, it.e.tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// estruturaNoBanco: espaços, pastas, listas, status, tags, campos, tarefas, checklists e comentários do escritório.
func (it *importacaoTeste) estruturaNoBanco(t *testing.T) [9]int {
	t.Helper()
	var r [9]int
	for i, tabela := range []string{"espacos", "pastas", "listas", "status_tarefa", "tags_tarefa", "campos", "tarefas", "checklists", "tarefas_comentarios"} {
		r[i] = it.contar(t, `SELECT count(*) FROM `+tabela+` WHERE tenant_id = $1`)
	}
	return r
}

func (it *importacaoTeste) retomar(t *testing.T) {
	t.Helper()
	it.retomarImportacao(t, false)
}

func (it *importacaoTeste) retomarImportacao(t *testing.T, completa bool) {
	t.Helper()
	if n, err := it.q.RetomarImportacao(t.Context(), db.RetomarImportacaoParams{TenantID: it.e.tenant, ID: it.id, Completa: completa}); err != nil || n != 1 {
		t.Fatalf("retomar = %d, %v", n, err)
	}
}

func avisosDaImportacao(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'importacao_falhou'
		AND resolvido_em IS NULL`, tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func ehSnooze(err error) bool {
	_, ok := errors.AsType[*rivertype.JobSnoozeError](err)
	return ok
}
