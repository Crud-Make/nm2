package tarefa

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

// Spec 045-A pelas rotas: CRUD, status, observações, fatal, idempotência, vínculos, eventos, 401 e tenant.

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
	h                     http.Handler
	pool                  *pgxpool.Pool
	tenant, usuario, pcli map[string]pgtype.UUID
}

// novaMesa monta as rotas com os escritórios a e b, cada um com sessão, usuário e cliente.
func novaMesa(t *testing.T) mesa {
	t.Helper()
	pool := testebanco.Pool(t)
	m := mesa{pool: pool, tenant: map[string]pgtype.UUID{}, usuario: map[string]pgtype.UUID{}, pcli: map[string]pgtype.UUID{}}
	s := sessoesFalsas{}
	for _, token := range []string{"a", "b"} {
		m.tenant[token] = m.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		m.usuario[token] = m.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@teste.local', 'Dra. Ana', 'atendente', 'x') RETURNING id`, m.tenant[token])
		s[token] = sessao.Identidade{TenantID: m.tenant[token], UsuarioID: m.usuario[token], Papel: sessao.Atendente}
		m.pcli[token] = m.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Maria Souza') RETURNING id`, m.tenant[token])
	}
	nomes := func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		out := map[pgtype.UUID]string{}
		for _, id := range ids {
			var nome string
			if pool.QueryRow(ctx, `SELECT nome FROM usuarios WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&nome) == nil {
				out[id] = nome
			}
		}
		return out, nil
	}
	m.h = servidor.New(pool, "teste", Rotas(s, pool, Donos{Nomes: nomes})...)
	return m
}

func (m mesa) inserir(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := m.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (m mesa) pedir(t *testing.T, token, metodo, caminho, corpo string, cabecalhos ...string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	for i := 0; i+1 < len(cabecalhos); i += 2 {
		r.Header.Set(cabecalhos[i], cabecalhos[i+1])
	}
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func (m mesa) nova(t *testing.T, token, corpo string) string {
	t.Helper()
	st, d := m.pedir(t, token, http.MethodPost, "/v1/tarefas", corpo)
	if st != http.StatusCreated {
		t.Fatalf("criar %s = %d %v", corpo, st, d)
	}
	return d["id"].(string)
}

func (m mesa) eventos(t *testing.T, token, nome string) int {
	t.Helper()
	var n int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2`, m.tenant[token], nome).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTarefas_401(t *testing.T) {
	m := novaMesa(t)
	zero := "/v1/tarefas/00000000-0000-0000-0000-000000000000"
	for _, r := range [][2]string{{"GET", "/v1/tarefas"}, {"POST", "/v1/tarefas"}, {"GET", zero}, {"PATCH", zero}, {"DELETE", zero},
		{"PUT", zero + "/status"}, {"GET", zero + "/observacoes"}, {"POST", zero + "/observacoes"}} {
		if st, _ := m.pedir(t, "", r[0], r[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

// Cenários 1, 6 e 7: criar com a chave, editar e atribuir, com os eventos.
func TestTarefas_CRUD(t *testing.T) {
	m := novaMesa(t)
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10"
	corpo := `{"descricao":"Ligar para a cliente","clienteId":"` + m.pcli["a"].String() + `"}`
	st, d := m.pedir(t, "a", http.MethodPost, "/v1/tarefas", corpo, "Idempotency-Key", chave)
	if st != http.StatusCreated || d["prioridade"] != "media" || d["status"] != "pendente" || d["origem"] != OrigemPessoa || d["clienteId"] != m.pcli["a"].String() {
		t.Fatalf("criar = %d %v", st, d)
	}
	id := d["id"].(string)
	if st, de := m.pedir(t, "a", http.MethodPost, "/v1/tarefas", corpo, "Idempotency-Key", chave); st != http.StatusCreated || de["id"] != id {
		t.Fatalf("repetir a chave = %d %v, quero a mesma tarefa", st, de)
	}
	if n := m.eventos(t, "a", string(EventoCriada)); n != 1 {
		t.Errorf("tarefa.criada.v1 = %d, quero 1", n)
	}
	editar := `{"responsavelId":"` + m.usuario["a"].String() + `","prioridade":"urgente","precisaAjuda":true}`
	st, d = m.pedir(t, "a", http.MethodPatch, "/v1/tarefas/"+id, editar)
	if resp, _ := d["responsavel"].(map[string]any); st != http.StatusOK || resp["nome"] != "Dra. Ana" || d["prioridade"] != "urgente" || d["precisaAjuda"] != true {
		t.Fatalf("editar = %d %v", st, d)
	}
	m.pedir(t, "a", http.MethodPatch, "/v1/tarefas/"+id, editar)
	if n := m.eventos(t, "a", string(EventoAtribuida)); n != 1 {
		t.Errorf("tarefa.atribuida.v1 = %d, quero 1 (mesmo responsável não reatribui)", n)
	}
}

// Cenários 2, 5 e 7: concluir grava quem, reabrir limpa, observar e apagar.
func TestTarefas_StatusObservacoesApagar(t *testing.T) {
	m := novaMesa(t)
	id := m.nova(t, "a", `{"descricao":"Protocolar a petição"}`)
	st, d := m.pedir(t, "a", http.MethodPut, "/v1/tarefas/"+id+"/status", `{"status":"concluida"}`)
	if st != http.StatusOK || d["concluidaPor"] == nil || d["concluidaEm"] == nil {
		t.Fatalf("concluir = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPut, "/v1/tarefas/"+id+"/status", `{"status":"em_andamento"}`); st != http.StatusBadRequest {
		t.Errorf("concluída → em andamento = %d, quero 400", st)
	}
	st, d = m.pedir(t, "a", http.MethodPut, "/v1/tarefas/"+id+"/status", `{"status":"pendente"}`)
	if st != http.StatusOK || d["concluidaPor"] != nil || d["status"] != "pendente" {
		t.Fatalf("reabrir = %d %v", st, d)
	}
	if n := m.eventos(t, "a", string(EventoConcluida)); n != 1 {
		t.Errorf("tarefa.concluida.v1 = %d, quero 1", n)
	}
	if st, o := m.pedir(t, "a", http.MethodPost, "/v1/tarefas/"+id+"/observacoes", `{"texto":"liguei, sem resposta"}`); st != http.StatusCreated || o["texto"] != "liguei, sem resposta" {
		t.Fatalf("observar = %d %v", st, o)
	}
	if st, o := m.pedir(t, "a", http.MethodGet, "/v1/tarefas/"+id+"/observacoes", ``); st != http.StatusOK || len(o["itens"].([]any)) != 1 {
		t.Fatalf("observações = %d %v", st, o)
	}
	if st, _ := m.pedir(t, "a", http.MethodDelete, "/v1/tarefas/"+id, ``); st != http.StatusNoContent {
		t.Fatalf("apagar = %d", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodDelete, "/v1/tarefas/"+id, ``); st != http.StatusNotFound {
		t.Errorf("apagar de novo = %d, quero 404", st)
	}
}

// Cenário 20 e vínculos: 422 com o campo; vínculo de outro escritório é 404 com o título que diz qual.
func TestTarefas_Validacao(t *testing.T) {
	m := novaMesa(t)
	processoB := m.inserir(t, `INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, '00012340820238260100') RETURNING id`, m.tenant["b"])
	casos := map[string][2]any{
		`{"descricao":"  "}`: {http.StatusUnprocessableEntity, tituloDescricao},
		`{"descricao":"` + strings.Repeat("a", 501) + `"}`:                    {http.StatusUnprocessableEntity, tituloDescricao},
		`{"descricao":"x","prioridade":"altissima"}`:                          {http.StatusUnprocessableEntity, tituloPrioridade},
		`{"descricao":"x","prazo":"amanhã"}`:                                  {http.StatusUnprocessableEntity, tituloPrazo},
		`{"descricao":"x","clienteId":"` + m.pcli["b"].String() + `"}`:        {http.StatusNotFound, tituloCliente},
		`{"descricao":"x","processoId":"` + processoB.String() + `"}`:         {http.StatusNotFound, tituloProcesso},
		`{"descricao":"x","responsavelId":"` + m.usuario["b"].String() + `"}`: {http.StatusNotFound, tituloResponsavel},
		`{"descricao":"x","audienciaId":"` + processoB.String() + `"}`:        {http.StatusNotFound, tituloAudiencia},
		`{"descricao":"x","movimentacaoId":"` + processoB.String() + `"}`:     {http.StatusNotFound, tituloMovimentacao},
	}
	for corpo, quer := range casos {
		if st, e := m.pedir(t, "a", http.MethodPost, "/v1/tarefas", corpo); st != quer[0] || e["title"] != quer[1] {
			t.Errorf("%.60s = %d %v, quero %d %q", corpo, st, e["title"], quer[0], quer[1])
		}
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/tarefas", `{"descricao":"x","origem":"agente_tarefas"}`); st != http.StatusBadRequest {
		t.Errorf("campo fora do contrato = %d, quero 400", st)
	}
	if n := m.eventos(t, "a", string(EventoCriada)); n != 0 {
		t.Errorf("tarefa.criada.v1 = %d depois de só recusas", n)
	}
}

// Cenários 3 e 4: fatal no servidor (48 h ou vencido, não concluída), fatais primeiro, responsavel=eu.
func TestTarefas_FatalEFiltros(t *testing.T) {
	m := novaMesa(t)
	quando := func(d time.Duration) string { return time.Now().Add(d).UTC().Format(time.RFC3339) }
	eu := `,"responsavelId":"` + m.usuario["a"].String() + `"`
	folgada := m.nova(t, "a", `{"descricao":"folgada","prazo":"`+quando(72*time.Hour)+`"`+eu+`}`)
	fatal := m.nova(t, "a", `{"descricao":"fatal","prazo":"`+quando(24*time.Hour)+`"`+eu+`}`)
	vencida := m.nova(t, "a", `{"descricao":"vencida","prazo":"`+quando(-time.Hour)+`"}`)
	m.nova(t, "b", `{"descricao":"do B","prazo":"`+quando(time.Hour)+`"}`)
	st, p := m.pedir(t, "a", http.MethodGet, "/v1/tarefas", ``)
	itens := p["itens"].([]any)
	if st != http.StatusOK || p["total"] != float64(3) || len(itens) != 3 {
		t.Fatalf("listar = %d %v", st, p)
	}
	ordem := []string{vencida, fatal, folgada}
	for i, it := range itens {
		if tf := it.(map[string]any); tf["id"] != ordem[i] || tf["fatal"] != (i < 2) {
			t.Errorf("posição %d = %v (fatal %v), quero %s", i, tf["descricao"], tf["fatal"], ordem[i])
		}
	}
	if _, p := m.pedir(t, "a", http.MethodGet, "/v1/tarefas?fatal=true&responsavel=eu", ``); p["total"] != float64(1) {
		t.Errorf("fatais minhas = %v, quero 1", p)
	}
	m.pedir(t, "a", http.MethodPut, "/v1/tarefas/"+fatal+"/status", `{"status":"concluida"}`)
	if _, p := m.pedir(t, "a", http.MethodGet, "/v1/tarefas?fatal=true", ``); p["total"] != float64(1) {
		t.Errorf("concluída deixa de ser fatal: total = %v, quero 1", p["total"])
	}
	for _, q := range []string{"status=feita", "fatal=talvez", "pagina=0", "clienteId=x", "responsavel=fulano"} {
		if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/tarefas?"+q, ``); st != http.StatusBadRequest {
			t.Errorf("?%s = %d, quero 400", q, st)
		}
	}
}

// Isolamento: a tarefa do B é 404 para o A em toda rota com {id}, e não aparece na lista.
func TestTarefas_EntreTenants(t *testing.T) {
	m := novaMesa(t)
	doB := "/v1/tarefas/" + m.nova(t, "b", `{"descricao":"sigilosa"}`)
	for _, r := range [][3]string{{"GET", doB, ``}, {"GET", "/v1/tarefas/00000000-0000-0000-0000-000000000000", ``}, {"PATCH", doB, `{"descricao":"x"}`}, {"DELETE", doB, ``}, {"PUT", doB + "/status", `{"status":"concluida"}`},
		{"GET", doB + "/observacoes", ``}, {"POST", doB + "/observacoes", `{"texto":"x"}`}} {
		if st, _ := m.pedir(t, "a", r[0], r[1], r[2]); st != http.StatusNotFound {
			t.Errorf("%s %s do B = %d, quero 404", r[0], r[1], st)
		}
	}
	if _, p := m.pedir(t, "a", http.MethodGet, "/v1/tarefas", ``); p["total"] != float64(0) {
		t.Errorf("lista do A = %v, quero vazia", p)
	}
}

// Ver uma tarefa devolve o mesmo formato do item da lista.
func TestTarefas_Ver(t *testing.T) {
	m := novaMesa(t)
	id := m.nova(t, "a", `{"descricao":"Protocolar a petição","prioridade":"urgente"}`)
	st, v := m.pedir(t, "a", http.MethodGet, "/v1/tarefas/"+id, ``)
	if st != http.StatusOK || v["id"] != id || v["prioridade"] != "urgente" || v["descricao"] != "Protocolar a petição" {
		t.Fatalf("ver = %d %v", st, v)
	}
}
