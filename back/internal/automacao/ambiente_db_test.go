package automacao

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/usuario"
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

// acoesFalsas faz o papel do pacote acao: anota cada ação e falha quando mandado (Meta fora).
type acoesFalsas struct {
	mu       sync.Mutex
	feitas   []string
	falharEm string // tipo da ação que dá erro de infraestrutura
	invalida *acao.ErrInvalida
}

func (f *acoesFalsas) Validar(context.Context, pgtype.UUID, acao.Config) error {
	if f.invalida != nil {
		return f.invalida
	}
	return nil
}

func (f *acoesFalsas) Executar(_ context.Context, _ acao.Contexto, a acao.Config) (acao.Resultado, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if a.Tipo == f.falharEm {
		return acao.Resultado{}, context.DeadlineExceeded
	}
	f.feitas = append(f.feitas, a.Tipo)
	if a.Tipo == acao.PassarHumano {
		return acao.Resultado{Status: acao.Pulada, Motivo: "humano_atendendo"}, nil
	}
	return acao.Resultado{Status: acao.Sucesso}, nil
}

func (f *acoesFalsas) quantas() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.feitas)
}

type motor struct {
	pool                        *pgxpool.Pool
	m                           *Modulo
	acoes                       *acoesFalsas
	h                           http.Handler
	tenantA, tenantB, conversaA pgtype.UUID
	meioDia                     time.Time
}

func novoMotor(t *testing.T) *motor {
	t.Helper()
	pool := testebanco.Pool(t)
	a := &motor{pool: pool, acoes: &acoesFalsas{}}
	var err error
	if a.m, err = novo(pool, a.acoes, usuario.New(pool).Nomes); err != nil {
		t.Fatal(err)
	}
	for _, alvo := range []*pgtype.UUID{&a.tenantA, &a.tenantB} {
		if err := pool.QueryRow(t.Context(), "INSERT INTO tenants (nome) VALUES ('auto') RETURNING id").Scan(alvo); err != nil {
			t.Fatal(err)
		}
	}
	a.conversaA = a.novaConversa(t, a.tenantA, time.Now())
	l := time.Now().In(a.m.fuso)
	a.meioDia = time.Date(l.Year(), l.Month(), l.Day(), 12, 0, 0, 0, a.m.fuso)
	v := sessoesFalsas{
		"admin-a": {TenantID: a.tenantA, Papel: sessao.Admin}, "atend-a": {TenantID: a.tenantA, Papel: sessao.Atendente},
		"admin-b": {TenantID: a.tenantB, Papel: sessao.Admin},
	}
	a.h = servidor.New(nil, "dev", a.m.Rotas(v)...)
	return a
}

// novaConversa cria contato e conversa de WhatsApp com a etiqueta "VIP", parada desde ultima.
func (a *motor) novaConversa(t *testing.T, tenant pgtype.UUID, ultima time.Time) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := a.pool.QueryRow(t.Context(), `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome)
			VALUES ($1, 'whatsapp', uuidv7()::text, 'Maria') RETURNING id)
		INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, etiquetas)
		SELECT $1, id, 'whatsapp', $2, '{VIP}' FROM c RETURNING id`, tenant, ultima).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (a *motor) chamar(t *testing.T, metodo, caminho, cookie, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, bytes.NewReader([]byte(corpo)))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	resp := httptest.NewRecorder()
	a.h.ServeHTTP(resp, req)
	return resp
}

// criar cria a regra pelo admin do A e a liga; devolve o id.
func (a *motor) criar(t *testing.T, corpo string) pgtype.UUID {
	t.Helper()
	resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", corpo)
	var r regraJSON
	if resp.Code != http.StatusCreated || json.Unmarshal(resp.Body.Bytes(), &r) != nil {
		t.Fatalf("criar = %d %s", resp.Code, resp.Body)
	}
	if resp := a.chamar(t, http.MethodPost, "/v1/automacoes/"+r.ID+"/ligar", "admin-a", ""); resp.Code != http.StatusOK {
		t.Fatalf("ligar = %d %s", resp.Code, resp.Body)
	}
	var id pgtype.UUID
	if err := id.Scan(r.ID); err != nil {
		t.Fatal(err)
	}
	return id
}

// emitir faz o que o módulo dono do evento faz (gatilho na transação dele) e roda o job do disparo.
func (a *motor) emitir(t *testing.T, g gatilho.Gatilho, f gatilho.Fato) {
	t.Helper()
	ctx := t.Context()
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error { return gatilho.Emitir(ctx, tx, a.tenantA, g, f) })
	if err == nil {
		err = a.m.disparar(ctx, gatilho.DispararArgs{TenantID: a.tenantA, Gatilho: g, Fato: f})
	}
	if err != nil {
		t.Fatal(err)
	}
}

// execucoes devolve os ids das execuções da regra, a mais antiga primeiro.
func (a *motor) execucoes(t *testing.T, regra pgtype.UUID) []pgtype.UUID {
	t.Helper()
	rows, _ := a.pool.Query(t.Context(), "SELECT id FROM execucoes_automacao WHERE regra_id = $1 ORDER BY id", regra)
	ids, err := pgx.CollectRows(rows, pgx.RowTo[pgtype.UUID])
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func (a *motor) campo(t *testing.T, sql string, args ...any) string {
	t.Helper()
	var s string
	if err := a.pool.QueryRow(t.Context(), sql, args...).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// recebida grava uma mensagem de texto do cliente e devolve o fato que o módulo conversa emitiria.
func (a *motor) recebida(t *testing.T, texto string) gatilho.Fato {
	t.Helper()
	var id pgtype.UUID
	err := a.pool.QueryRow(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo,
			conteudo, status, enviada_em) VALUES ($1, $2, 'whatsapp', uuidv7()::text, 'entrada', 'text',
			jsonb_build_object('text', jsonb_build_object('body', $3::text)), 'recebida', now()) RETURNING id`,
		a.tenantA, a.conversaA, texto).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return gatilho.Fato{Chave: id.String(), ConversaID: a.conversaA, MensagemID: id}
}
