package audiencia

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

// Spec 033-A pelas rotas: cadastro com barema, lista, números, detalhe, edição e barema; 401 e tenant.

const cnjValido = "00012340820238260100"

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type pauta struct {
	h               http.Handler
	pool            *pgxpool.Pool
	tenant, cliente map[string]pgtype.UUID
}

// novaPauta monta as rotas com os escritórios a e b, cada um com sessão e um cliente.
func novaPauta(t *testing.T) pauta {
	t.Helper()
	pool := testebanco.Pool(t)
	p := pauta{pool: pool, tenant: map[string]pgtype.UUID{}, cliente: map[string]pgtype.UUID{}}
	s := sessoesFalsas{}
	for _, token := range []string{"a", "b"} {
		p.tenant[token] = p.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		u := p.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@teste.local', 'Dra. Ana', 'atendente', 'x') RETURNING id`, p.tenant[token])
		s[token] = sessao.Identidade{TenantID: p.tenant[token], UsuarioID: u, Papel: sessao.Atendente}
		p.cliente[token] = p.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Maria Souza') RETURNING id`, p.tenant[token])
	}
	p.h = servidor.New(pool, "teste", Rotas(s, pool)...)
	return p
}

func (p pauta) inserir(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := p.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (p pauta) pedir(t *testing.T, token, metodo, caminho, corpo string, cabecalhos ...string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	for i := 0; i+1 < len(cabecalhos); i += 2 {
		r.Header.Set(cabecalhos[i], cabecalhos[i+1])
	}
	w := httptest.NewRecorder()
	p.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

// cadastrar cria a audiência do escritório no tipo e na data dados e devolve o detalhe.
func (p pauta) cadastrar(t *testing.T, token, tipo string, quando time.Time, extra string) map[string]any {
	t.Helper()
	corpo := `{"clienteId":"` + p.cliente[token].String() + `","tipo":"` + tipo + `","dataHora":"` + quando.UTC().Format(time.RFC3339) + `"` + extra + `}`
	st, d := p.pedir(t, token, http.MethodPost, "/v1/audiencias", corpo)
	if st != http.StatusCreated {
		t.Fatalf("cadastrar %s = %d %v", corpo, st, d)
	}
	return d
}

func barema(d map[string]any) []map[string]any {
	var itens []map[string]any
	for _, i := range d["barema"].([]any) {
		itens = append(itens, i.(map[string]any))
	}
	return itens
}

func TestAudiencias_401(t *testing.T) {
	p := novaPauta(t)
	zero := "00000000-0000-0000-0000-000000000000"
	for _, r := range [][2]string{{"GET", "/v1/audiencias"}, {"POST", "/v1/audiencias"}, {"GET", "/v1/audiencias/resumo"},
		{"GET", "/v1/audiencias/" + zero}, {"PATCH", "/v1/audiencias/" + zero}, {"POST", "/v1/audiencias/" + zero + "/barema"},
		{"PATCH", "/v1/itens-barema-audiencia/" + zero}, {"DELETE", "/v1/itens-barema-audiencia/" + zero}} {
		if st, _ := p.pedir(t, "", r[0], r[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

// Cenários 3 a 6, 32 e 33: barema na criação, mesma chave devolve a mesma, CNJ exato liga, data no passado aceita.
func TestAudiencias_CadastrarComBarema(t *testing.T) {
	p := novaPauta(t)
	p.inserir(t, `INSERT INTO processos (tenant_id, numero_cnj, posicao_cliente) VALUES ($1, $2, 'reu') RETURNING id`, p.tenant["a"], cnjValido)
	corpo := `{"clienteId":"` + p.cliente["a"].String() + `","tipo":"una","dataHora":"2020-01-02T10:00:00-03:00","numeroProcesso":"0001234-08.2023.8.26.0100"}`
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10"
	st, d := p.pedir(t, "a", http.MethodPost, "/v1/audiencias", corpo, "Idempotency-Key", chave)
	if st != http.StatusCreated || d["processoId"] == nil || d["numeroProcesso"] != "0001234-08.2023.8.26.0100" || d["posicaoCliente"] != "reu" {
		t.Fatalf("criar = %d %v", st, d)
	}
	if itens := barema(d); len(itens) != 16 || itens[0]["rotulo"] != ItemClienteCiente || d["preparo"] != float64(0) {
		t.Fatalf("barema = %d itens %v", len(itens), itens)
	}
	st, de := p.pedir(t, "a", http.MethodPost, "/v1/audiencias", corpo, "Idempotency-Key", chave)
	if st != http.StatusCreated || de["id"] != d["id"] || len(barema(de)) != 16 {
		t.Fatalf("repetir = %d %v", st, de)
	}
	for corpo, titulo := range map[string]string{
		`{"tipo":"una","dataHora":"2026-01-01T10:00:00Z"}`:                                                  tituloCliente,
		`{"clienteId":"` + p.cliente["a"].String() + `","tipo":"adiada","dataHora":"2026-01-01T10:00:00Z"}`: tituloTipo,
		`{"clienteId":"` + p.cliente["a"].String() + `","tipo":"una","dataHora":"amanhã"}`:                  tituloDataHora,
		`{"clienteId":"` + p.cliente["b"].String() + `","tipo":"una","dataHora":"2026-01-01T10:00:00Z"}`:    tituloForaEquipe,
	} {
		if st, e := p.pedir(t, "a", http.MethodPost, "/v1/audiencias", corpo); st != http.StatusUnprocessableEntity || e["title"] != titulo {
			t.Errorf("%s = %d %v, quero 422 %q", corpo, st, e, titulo)
		}
	}
}

// Cenários 7 e 32: marcar grava quem; marcar de novo não troca; desmarcar limpa; item novo no fim do Geral; remover.
func TestAudiencias_Barema(t *testing.T) {
	p := novaPauta(t)
	d := p.cadastrar(t, "a", "inicial", time.Now().Add(240*time.Hour), "")
	item := "/v1/itens-barema-audiencia/" + barema(d)[0]["id"].(string)
	st, i := p.pedir(t, "a", http.MethodPatch, item, `{"status":"concluido","observacao":"ligou"}`)
	if st != http.StatusOK || i["responsavel"] == nil || i["concluidoEm"] == nil || i["observacao"] != "ligou" {
		t.Fatalf("marcar = %d %v", st, i)
	}
	if _, de := p.pedir(t, "a", http.MethodPatch, item, `{"status":"concluido"}`); de["concluidoEm"] != i["concluidoEm"] {
		t.Errorf("marcar de novo trocou: %v", de)
	}
	if _, de := p.pedir(t, "a", http.MethodPatch, item, `{"status":"pendente"}`); de["responsavel"] != nil || de["concluidoEm"] != nil {
		t.Errorf("desmarcar não limpou: %v", de)
	}
	if n := testebanco.Eventos(t, p.pool, p.tenant["a"], string(EventoItemConcluido)); n != 1 {
		t.Errorf("%s no barramento = %d, quero 1 (marcar de novo não publica)", EventoItemConcluido, n)
	}
	st, novo := p.pedir(t, "a", http.MethodPost, "/v1/audiencias/"+d["id"].(string)+"/barema", `{"rotulo":"Levar CTPS"}`)
	if st != http.StatusCreated || novo["categoria"] != "geral" || novo["ordem"] != float64(9) {
		t.Fatalf("adicionar = %d %v", st, novo)
	}
	if st, _ := p.pedir(t, "a", http.MethodDelete, "/v1/itens-barema-audiencia/"+novo["id"].(string), ""); st != http.StatusNoContent {
		t.Errorf("remover = %d", st)
	}
}

// Cenários 9 a 12: lista com semáforo e filtros, números do topo, edição por campo com null limpando.
func TestAudiencias_ListaResumoEdicao(t *testing.T) {
	p := novaPauta(t)
	perto := p.cadastrar(t, "a", "conciliacao", time.Now().Add(24*time.Hour), `,"local":"Fórum"`)
	p.cadastrar(t, "a", "inicial", time.Now().Add(-48*time.Hour), "")
	st, l := p.pedir(t, "a", http.MethodGet, "/v1/audiencias", "")
	if st != http.StatusOK || l["total"] != float64(1) {
		t.Fatalf("lista só próximas = %d %v", st, l)
	}
	if s := l["itens"].([]any)[0].(map[string]any)["semaforo"].(map[string]any); s["cor"] != "vermelho" || s["rotulo"] != "Urgente" {
		t.Errorf("semáforo = %v", s)
	}
	if _, l := p.pedir(t, "a", http.MethodGet, "/v1/audiencias?proximas=false&busca=maria", ""); l["total"] != float64(2) {
		t.Errorf("todas com busca = %v", l)
	}
	if st, _ := p.pedir(t, "a", http.MethodGet, "/v1/audiencias?tipo=adiada", ""); st != http.StatusBadRequest {
		t.Errorf("filtro inválido = %d", st)
	}
	if _, r := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/resumo", ""); r["proximas"] != float64(1) || r["semClienteConfirmado"] != float64(1) || r["comPendencias"] != float64(1) {
		t.Errorf("resumo = %v", r)
	}
	caminho := "/v1/audiencias/" + perto["id"].(string)
	st, e := p.pedir(t, "a", http.MethodPatch, caminho, `{"status":"realizada","local":null}`)
	if st != http.StatusOK || e["status"] != "realizada" || e["local"] != nil || e["semaforo"].(map[string]any)["rotulo"] != "Realizada" {
		t.Fatalf("editar = %d %v", st, e)
	}
	if st, _ := p.pedir(t, "a", http.MethodPatch, caminho, `{"status":"adiada"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("status fora da lista = %d", st)
	}
}

// Cenário 13: o escritório B nunca vê nem mexe na audiência do A; id do outro = 404 igual ao inexistente.
func TestAudiencias_IsolamentoDeTenant(t *testing.T) {
	p := novaPauta(t)
	d := p.cadastrar(t, "a", "una", time.Now().Add(72*time.Hour), "")
	id, item := d["id"].(string), barema(d)[0]["id"].(string)
	for _, r := range [][3]string{{"GET", "/v1/audiencias/" + id, ""}, {"PATCH", "/v1/audiencias/" + id, `{"status":"cancelada"}`},
		{"POST", "/v1/audiencias/" + id + "/barema", `{"rotulo":"x"}`},
		{"PATCH", "/v1/itens-barema-audiencia/" + item, `{"status":"concluido"}`}, {"DELETE", "/v1/itens-barema-audiencia/" + item, ""}} {
		if st, _ := p.pedir(t, "b", r[0], r[1], r[2]); st != http.StatusNotFound {
			t.Errorf("B %s %s = %d, quero 404", r[0], r[1], st)
		}
	}
	if _, l := p.pedir(t, "b", http.MethodGet, "/v1/audiencias?proximas=false", ""); l["total"] != float64(0) {
		t.Errorf("B lista = %v", l)
	}
	if _, v := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/"+id, ""); v["status"] != "agendada" || barema(v)[0]["status"] != "pendente" {
		t.Errorf("B mudou a audiência do A: %v", v)
	}
}
