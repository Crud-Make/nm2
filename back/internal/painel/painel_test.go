package painel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 049-A: números do escritório, curva até hoje, variação, saudação, 401, 422 e isolamento de tenant.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type mesa struct {
	pool    *pgxpool.Pool
	sessoes sessoesFalsas
	h       http.Handler
	nomes   Nomes
}

func inserir(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// novaMesa cria os escritórios a e b, cada um com um atendente "Ana Lima" e um honorário com parcelas.
func novaMesa(t *testing.T) mesa {
	t.Helper()
	pool := testebanco.Pool(t)
	m := mesa{pool: pool, sessoes: sessoesFalsas{}}
	for _, e := range []string{"a", "b"} {
		tenant := inserir(t, pool, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		u := inserir(t, pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@teste.local', 'Ana Lima', 'atendente', 'x') RETURNING id`, tenant)
		m.sessoes[e] = sessao.Identidade{TenantID: tenant, UsuarioID: u, Papel: sessao.Atendente}
		contato := inserir(t, pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
			VALUES ($1, 'whatsapp', '5511999990000', 'Maria') RETURNING id`, tenant)
		h := inserir(t, pool, `INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma, situacao)
			VALUES ($1, $2, 'Ação', 1, 'parcelado', 'ativo') RETURNING id`, tenant, contato)
		valor := map[string]int64{"a": 1, "b": 1000}[e]
		for i, p := range [][3]any{
			{100000 * valor, "2026-09-10", "2026-09-10 10:00"}, {150000 * valor, "2026-10-05", "2026-10-05 10:00"},
			{50000 * valor, "2026-10-01", ""}, {20000 * valor, "2026-10-18", ""},
		} {
			situacao := map[bool]string{true: "paga", false: "aberta"}[p[2] != ""]
			inserir(t, pool, `INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento, situacao, pago_em)
				VALUES ($1, $2, $3, $4, $5::date, $6, nullif($7, '')::timestamp AT TIME ZONE 'America/Sao_Paulo') RETURNING id`,
				tenant, h, i+1, p[0], p[1], situacao, p[2])
		}
	}
	m.nomes = func(_ context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		out := map[pgtype.UUID]string{}
		for _, id := range m.sessoes {
			for _, pedido := range ids {
				if id.TenantID == tenant && pedido == id.UsuarioID {
					out[id.UsuarioID] = "Ana Lima"
				}
			}
		}
		return out, nil
	}
	m.h = servidor.New(pool, "teste", Rotas(m.sessoes, pool, m.nomes)...)
	return m
}

func TestVerEmpresarial_NumerosCurvaESaudacao(t *testing.T) {
	m := novaMesa(t)
	agora := time.Date(2026, 10, 15, 15, 0, 0, 0, fusoSP)
	p, err := VerEmpresarial(t.Context(), m.pool, m.nomes, m.sessoes["a"], "mensal", agora)
	if err != nil {
		t.Fatal(err)
	}
	conferirCartoes(t, p)
	conferirCurva(t, p)
}

func conferirCartoes(t *testing.T, p Empresarial) {
	t.Helper()
	if p.Inicio != "2026-10-01" || p.Fim != "2026-10-31" || p.Hoje != "2026-10-15" {
		t.Errorf("período = %s..%s hoje %s", p.Inicio, p.Fim, p.Hoje)
	}
	if p.Entrou.Centavos != 150000 || p.Entrou.Variacao == nil || *p.Entrou.Variacao != 50 || len(p.Entrou.Fio) != 6 {
		t.Errorf("entrou = %+v (outro tenant somado?)", p.Entrou)
	}
	if p.EmAtraso != (EmAtraso{Centavos: 50000, Parcelas: 1}) {
		t.Errorf("em atraso = %+v", p.EmAtraso)
	}
}

func conferirCurva(t *testing.T, p Empresarial) {
	t.Helper()
	if len(p.Curva.Dias) != 31 || p.Curva.AlvoCentavos != nil || p.Curva.PctMeta != nil {
		t.Fatalf("curva = %+v", p.Curva)
	}
	if d := p.Curva.Dias[14]; d.Acumulado == nil || *d.Acumulado != 150000 || d.Anterior != 100000 {
		t.Errorf("dia 15 = %+v", d)
	}
	if p.Curva.Dias[15].Acumulado != nil {
		t.Error("dia depois de hoje veio com acumulado")
	}
	if len(p.ProximosSeteDias) != 1 || p.ProximosSeteDias[0] != (DiaAReceber{Data: "2026-10-18", Centavos: 20000, Parcelas: 1}) {
		t.Errorf("próximos 7 dias = %+v", p.ProximosSeteDias)
	}
	if p.Saudacao.Cumprimento != "Boa tarde" || p.Saudacao.PrimeiroNome == nil || *p.Saudacao.PrimeiroNome != "Ana" {
		t.Errorf("saudação = %+v", p.Saudacao)
	}
	if len(p.Funil.Etapas) == 0 || p.Funil.EmAndamento != 0 {
		t.Errorf("funil = %+v", p.Funil)
	}
}

func TestVerEmpresarial_SemBaseVariacaoNula(t *testing.T) {
	m := novaMesa(t)
	agora := time.Date(2026, 9, 2, 23, 0, 0, 0, fusoSP) // às 23h de SP o hoje ainda é o de SP
	p, err := VerEmpresarial(t.Context(), m.pool, m.nomes, m.sessoes["a"], "semanal", agora)
	if err != nil {
		t.Fatal(err)
	}
	if p.Hoje != "2026-09-02" || p.Inicio != "2026-08-31" || p.Entrou.Variacao != nil || p.Saudacao.Cumprimento != "Boa noite" {
		t.Errorf("hoje %s início %s variação %v saudação %s", p.Hoje, p.Inicio, p.Entrou.Variacao, p.Saudacao.Cumprimento)
	}
}

func TestPainelEmpresarial_Rota(t *testing.T) {
	m := novaMesa(t)
	for _, c := range []struct {
		token, caminho string
		quero          int
	}{
		{"", "/v1/painel/empresarial", http.StatusUnauthorized},
		{"a", "/v1/painel/empresarial?periodo=anual", http.StatusUnprocessableEntity},
		{"a", "/v1/painel/empresarial?periodo=semanal", http.StatusOK},
		{"b", "/v1/painel/empresarial", http.StatusOK},
	} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, c.caminho, nil)
		if c.token != "" {
			r.Header.Set("Cookie", sessao.NomeCookie+"="+c.token)
		}
		w := httptest.NewRecorder()
		m.h.ServeHTTP(w, r)
		if w.Code != c.quero {
			t.Errorf("%s %s = %d, quero %d", c.token, c.caminho, w.Code, c.quero)
		}
		var p Empresarial
		if c.quero == http.StatusOK {
			if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil || p.Saudacao.PrimeiroNome == nil || p.AConferir == nil {
				t.Errorf("corpo de %s = %s (%v)", c.token, w.Body, err)
			}
		}
	}
}

// "Valor e medição": o GET publica painel.aberto.v1 e o clique publica painel.cartao_clicado.v1, só enums.
func TestPainel_EventosDeMedicao(t *testing.T) {
	m := novaMesa(t)
	pedir := func(metodo, caminho, corpo string) int {
		r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
		r.Header.Set("Cookie", sessao.NomeCookie+"=a")
		w := httptest.NewRecorder()
		m.h.ServeHTTP(w, r)
		return w.Code
	}
	if st := pedir(http.MethodGet, "/v1/painel/empresarial?periodo=semanal", ""); st != http.StatusOK {
		t.Fatalf("GET = %d", st)
	}
	for corpo, quero := range map[string]int{`{"cartao":"em_atraso"}`: 204, `{"cartao":"outro"}`: 422, `{"x":1}`: 400} {
		if st := pedir(http.MethodPost, "/v1/painel/cartao-clicado", corpo); st != quero {
			t.Errorf("POST %s = %d, quero %d", corpo, st, quero)
		}
	}
	var dados []string
	linhas, err := m.pool.Query(t.Context(), `SELECT nome || ' ' || dados::text FROM eventos WHERE tenant_id = $1 ORDER BY id`, m.sessoes["a"].TenantID)
	if err != nil {
		t.Fatal(err)
	}
	for linhas.Next() {
		var s string
		if err := linhas.Scan(&s); err != nil {
			t.Fatal(err)
		}
		dados = append(dados, s)
	}
	junto := strings.Join(dados, "|")
	if !strings.Contains(junto, `painel.aberto.v1 {"area": "empresarial", "periodo": "semanal"}`) ||
		!strings.Contains(junto, `painel.cartao_clicado.v1 {"cartao": "em_atraso"}`) || len(dados) != 2 {
		t.Errorf("eventos = %v", dados)
	}
}
