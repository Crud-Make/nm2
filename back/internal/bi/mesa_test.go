package bi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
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

// modeloFalso guarda os pedidos e responde o que o teste mandar.
type modeloFalso struct {
	mu      sync.Mutex
	pedidos []ia.Pedido
	texto   string
	err     error
}

func (f *modeloFalso) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pedidos = append(f.pedidos, p)
	return ia.Resposta{Texto: f.texto, Uso: ia.Uso{CustoCentavos: 0.2}}, f.err
}

type mesa struct {
	h         http.Handler
	pool      *pgxpool.Pool
	modelo    *modeloFalso
	mod       *Modulo
	tenant    map[string]pgtype.UUID
	sessoes   sessoesFalsas
	estouro   bool
	estourado map[pgtype.UUID]bool
	somado    float64
	somadoMu  sync.Mutex
}

// novaMesa monta as rotas com os escritórios a e b; agora é quarta, 29/10/2026, 10 h em São Paulo.
func novaMesa(t *testing.T) *mesa {
	t.Helper()
	m := &mesa{pool: testebanco.Pool(t), modelo: &modeloFalso{}, tenant: map[string]pgtype.UUID{}, estourado: map[pgtype.UUID]bool{}}
	s := sessoesFalsas{}
	for _, token := range []string{"a", "b"} {
		m.tenant[token] = m.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		s[token] = sessao.Identidade{TenantID: m.tenant[token], Papel: sessao.Atendente}
	}
	mod := New(m.pool, m.modelo, Teto{
		// Escritório de fora da mesa (o banco do teste é compartilhado) conta como teto estourado: o job o pula sem chamar
		// o provedor falso e sem marcar nada como lido.
		Estourado: func(_ context.Context, t pgtype.UUID) bool { return m.estouro || m.estourado[t] || !m.daMesa(t) },
		Somar: func(_ context.Context, _ pgtype.UUID, c float64) {
			m.somadoMu.Lock()
			m.somado += c
			m.somadoMu.Unlock()
		},
	})
	mod.agora = func() time.Time { return quando("2026-10-29 10:00") }
	m.mod = mod
	m.sessoes = s
	m.h = servidor.New(m.pool, "teste", mod.Rotas(s)...)
	return m
}

// quando lê "AAAA-MM-DD HH:MM" no relógio de São Paulo.
func quando(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, fuso)
	if err != nil {
		panic(err)
	}
	return t
}

func (m *mesa) daMesa(t pgtype.UUID) bool { return t == m.tenant["a"] || t == m.tenant["b"] }

func (m *mesa) inserir(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := m.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// conversa cria contato e conversa do escritório, com o contato criado no instante dado.
func (m *mesa) conversa(t *testing.T, token, nome, criado string) pgtype.UUID {
	t.Helper()
	tenant := m.tenant[token]
	ct := m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome, criado_em)
		VALUES ($1, 'whatsapp', uuidv7()::text, $2, $3) RETURNING id`, tenant, nome, quando(criado))
	return m.inserir(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		VALUES ($1, $2, 'whatsapp', now()) RETURNING id`, tenant, ct)
}

// mensagem grava uma mensagem real; autor cliente é entrada, ia ou humano é saída.
func (m *mesa) mensagem(t *testing.T, token string, conv pgtype.UUID, autor, em string) {
	t.Helper()
	direcao, status := "saida", "enviada"
	if autor == "cliente" {
		direcao, status = "entrada", "recebida"
	}
	m.inserir(t, `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em, autor)
		VALUES ($1, $2, 'whatsapp', uuidv7()::text, $3, 'text', '{"texto":"conteudo-da-mensagem"}', $4, $5, $6) RETURNING id`,
		m.tenant[token], conv, direcao, status, quando(em), autor)
}

// pedir devolve o status e o corpo decodificado em destino (nil ignora).
func (m *mesa) pedir(t *testing.T, token, metodo, caminho, corpo string, destino any) int {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	if destino != nil && w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), destino); err != nil {
			t.Fatalf("%s %s: corpo %q: %v", metodo, caminho, w.Body.String(), err)
		}
	}
	return w.Code
}
