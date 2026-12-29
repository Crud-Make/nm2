package formulario

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Spec 055-F pelas rotas: publicar abre e despublicar fecha, o envio cria a tarefa com campos, responsável e fonte,
// o mostrarSe vale no servidor, isca e limite, tenant B fora e nenhum id interno na resposta pública.

type cenaFormulario struct {
	pool                         *pgxpool.Pool
	h                            http.Handler
	a, b                         clicknm
	opSim, campoTipo, campoObrig pgtype.UUID
	k                            ChaveIP
}

func novaCenaFormulario(t *testing.T) cenaFormulario {
	t.Helper()
	pool := testebanco.Pool(t)
	c := cenaFormulario{pool: pool, a: novoClickNM(t, pool), b: novoClickNM(t, pool)}
	s := sessoesFalsas{"gestor": gestorDe(c.a.escritorio), "atendente": atendenteNovo(t, pool, c.a.escritorio), "gestorB": gestorDe(c.b.escritorio)}
	k, err := NovaChaveIP("segredo de teste")
	if err != nil {
		t.Fatal(err)
	}
	c.k = k
	c.h = servidor.New(pool, "teste", RotasClickNMFormularios(s, pool, PortasFormulario{Chave: k, Arquivos: midiaDeTeste(t, pool)})...)
	c.opSim = pgtype.UUID{Bytes: [16]byte{1, 2, 3}, Valid: true}
	c.campoTipo = campoDoEspaco(t, pool, c.a, "Tipo do pedido", "lista_suspensa",
		`{"opcoes":[{"id":"`+c.opSim.String()+`","nome":"Sim","cor":"#2563eb"},{"id":"019a0000-0000-7000-8000-0000000000aa","nome":"Não","cor":"#64748b"}]}`, false)
	c.campoObrig = campoDoEspaco(t, pool, c.a, "Número do processo", "texto", `{}`, true)
	return c
}

func (c cenaFormulario) pedir(t *testing.T, token, metodo, caminho, corpo string) (int, map[string]any, string) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	r.RemoteAddr = "203.0.113.7:5000"
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida, w.Body.String()
}

// formularioPedido é o formulário de pedido: nome, prioridade, tipo (vai para o campo) e o detalhe só quando tipo é Sim.
func (c cenaFormulario) formularioPedido(t *testing.T) (id, token string) {
	t.Helper()
	corpo := `{"nome": "Pedido", "perguntas": [
		{"id": "nome", "tipo": "texto_curto", "titulo": "Seu pedido", "obrigatoria": true, "destino": "nome"},
		{"id": "prio", "tipo": "escolha_unica", "titulo": "Urgência", "obrigatoria": false, "opcoes": ["Baixa", "Alta"], "destino": "prioridade"},
		{"id": "tipo", "tipo": "escolha_unica", "titulo": "É processo?", "obrigatoria": true, "opcoes": ["Sim", "Não"], "destino": "campo:` + c.campoTipo.String() + `"},
		{"id": "detalhe", "tipo": "texto_longo", "titulo": "Detalhe", "obrigatoria": true, "destino": "descricao", "mostrarSe": {"perguntaId": "tipo", "igual": "Sim"}},
		{"id": "quando", "tipo": "data", "titulo": "Prazo", "obrigatoria": false, "destino": "prazo"}],
		"config": {"responsavelIds": ["` + c.a.usuario.String() + `"], "respostasNaDescricao": true, "textoBotao": "Mandar",
		"mensagemFinal": "Valeu", "permitirReenviar": true}}`
	st, f, _ := c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/listas/"+c.a.lista.String()+"/formularios", corpo)
	if st != http.StatusCreated || f["publicado"] != false {
		t.Fatalf("criar formulário = %d %v", st, f)
	}
	return f["id"].(string), f["token"].(string)
}

func TestFormularioPublicarEnviarCriaTarefa(t *testing.T) {
	c := novaCenaFormulario(t)
	id, token := c.formularioPedido(t)
	publico := "/v1/publico/formulario/" + token
	if st, _, _ := c.pedir(t, "", http.MethodGet, publico, ""); st != http.StatusNotFound {
		t.Fatalf("despublicado = %d, quer 404", st)
	}
	if st, f, _ := c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/formularios/"+id+"/publicar", ""); st != http.StatusOK || f["publicado"] != true {
		t.Fatalf("publicar = %d %v", st, f)
	}
	c.conferirPaginaSemIDs(t, publico, id)
	envio := `{"respostas": [{"perguntaId": "nome", "valor": "<script>alert(1)</script>"}, {"perguntaId": "prio", "valor": "Alta"},
		{"perguntaId": "tipo", "valor": "Sim"}, {"perguntaId": "detalhe", "valor": "<b>urgente</b>"}, {"perguntaId": "quando", "valor": "2026-12-01"}]}`
	st, r, bruto := c.pedir(t, "", http.MethodPost, publico, envio)
	if st != http.StatusCreated || r["mensagemFinal"] != "Valeu" || r["permitirReenviar"] != true || strings.Contains(bruto, "tarefa") {
		t.Fatalf("envio = %d %s", st, bruto)
	}
	tarefaID := c.conferirTarefaDoEnvio(t)
	esperarFonte(t, c.pool, c.a, tarefaID, tarefa.EventoCriada, tarefa.FonteFormulario)
	var ipHash []byte
	if err := c.pool.QueryRow(t.Context(), `SELECT ip_hash FROM formularios_envios WHERE tenant_id = $1 AND tarefa_id = $2`,
		c.a.tenant, tarefaID).Scan(&ipHash); err != nil || !bytes.Equal(ipHash, c.k.hashDoIP(c.a.tenant, "203.0.113.7")) {
		t.Fatalf("envio gravado sem o HMAC do IP: %x %v", ipHash, err)
	}
	if st, f, _ := c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/formularios/"+id+"/despublicar", ""); st != http.StatusOK || f["publicado"] != false {
		t.Fatalf("despublicar = %d %v", st, f)
	}
	if st, _, _ := c.pedir(t, "", http.MethodPost, publico, envio); st != http.StatusNotFound {
		t.Fatalf("envio despublicado = %d, quer 404", st)
	}
}

// conferirPaginaSemIDs: a página pública abre e não traz destino nem id de escritório, lista, pessoa ou campo.
func (c cenaFormulario) conferirPaginaSemIDs(t *testing.T, publico, id string) {
	t.Helper()
	st, _, bruto := c.pedir(t, "", http.MethodGet, publico, "")
	if st != http.StatusOK || !strings.Contains(bruto, `"textoBotao":"Mandar"`) {
		t.Fatalf("página pública = %d %s", st, bruto)
	}
	for _, vazado := range []string{"destino", c.a.tenant.String(), c.a.lista.String(), c.a.usuario.String(), id, c.campoTipo.String()} {
		if strings.Contains(bruto, vazado) {
			t.Errorf("a página pública vaza %q: %s", vazado, bruto)
		}
	}
}

// conferirTarefaDoEnvio: nome como texto puro, prioridade, prazo, responsável, campo e a descrição com as respostas.
func (c cenaFormulario) conferirTarefaDoEnvio(t *testing.T) pgtype.UUID {
	t.Helper()
	var id, resp, lista pgtype.UUID
	var nome, prioridade, rica string
	var prazo pgtype.Timestamptz
	err := c.pool.QueryRow(t.Context(), `SELECT id, descricao, prioridade, responsavel_id, lista_id, prazo, descricao_rica::text
		FROM tarefas WHERE tenant_id = $1 AND origem = 'formulario'`, c.a.tenant).Scan(&id, &nome, &prioridade, &resp, &lista, &prazo, &rica)
	if err != nil {
		t.Fatal(err)
	}
	if nome != "<script>alert(1)</script>" || prioridade != "alta" || resp != c.a.usuario || lista != c.a.lista || !prazo.Valid {
		t.Fatalf("tarefa do envio: %q %s %v %v %v", nome, prioridade, resp, lista, prazo)
	}
	if !strings.Contains(rica, "urgente") || !strings.Contains(rica, "É processo?") {
		t.Fatalf("descrição sem as respostas: %s", rica)
	}
	var valor string
	if err := c.pool.QueryRow(t.Context(), `SELECT valor #>> '{}' FROM tarefas_campos_valores WHERE tenant_id = $1 AND tarefa_id = $2 AND campo_id = $3`,
		c.a.tenant, id, c.campoTipo).Scan(&valor); err != nil || valor != c.opSim.String() {
		t.Fatalf("campo do destino = %q %v", valor, err)
	}
	return id
}

func TestFormularioMostrarSeIscaEOutroTenant(t *testing.T) {
	c := novaCenaFormulario(t)
	id, token := c.formularioPedido(t)
	c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/formularios/"+id+"/publicar", "")
	publico := "/v1/publico/formulario/" + token
	semDetalhe := `{"respostas": [{"perguntaId": "nome", "valor": "Pedido"}, {"perguntaId": "tipo", "valor": "Sim"}]}`
	if st, p, _ := c.pedir(t, "", http.MethodPost, publico, semDetalhe); st != http.StatusUnprocessableEntity || p["detail"] != "detalhe" {
		t.Fatalf("detalhe visível e vazio = %d %v, quer 422 com o id", st, p)
	}
	escondido := `{"respostas": [{"perguntaId": "nome", "valor": "Pedido"}, {"perguntaId": "tipo", "valor": "Não"}, {"perguntaId": "detalhe", "valor": "some"}]}`
	if st, _, b := c.pedir(t, "", http.MethodPost, publico, escondido); st != http.StatusCreated {
		t.Fatalf("detalhe escondido = %d %s", st, b)
	}
	var rica string
	if err := c.pool.QueryRow(t.Context(), `SELECT coalesce(descricao_rica::text, '') FROM tarefas WHERE tenant_id = $1 AND origem = 'formulario'`,
		c.a.tenant).Scan(&rica); err != nil || strings.Contains(rica, "some") {
		t.Fatalf("a resposta escondida devia ser descartada: %q %v", rica, err)
	}
	isca := `{"respostas": [], "nm_hp_x": "http://spam"}`
	if st, r, _ := c.pedir(t, "", http.MethodPost, publico, isca); st != http.StatusCreated || r["mensagemFinal"] != "Valeu" {
		t.Fatalf("isca = %d %v, quer 201 falso", st, r)
	}
	if n := c.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND origem = 'formulario'`, c.a.tenant); n != 1 {
		t.Fatalf("a isca criou tarefa: %d", n)
	}
	if n := c.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND origem = 'formulario'`, c.b.tenant); n != 0 {
		t.Fatalf("o token do A criou tarefa no B: %d", n)
	}
	c.conferirOutroTenantEPapel(t, id)
}

// conferirOutroTenantEPapel: o gestor do B leva 404 em tudo do A; o atendente lê e não muda.
func (c cenaFormulario) conferirOutroTenantEPapel(t *testing.T, id string) {
	t.Helper()
	for _, p := range [][2]string{{http.MethodGet, ""}, {http.MethodPatch, ""}, {http.MethodDelete, ""}, {http.MethodPost, "/publicar"}, {http.MethodPost, "/novo-token"}} {
		if st, _, _ := c.pedir(t, "gestorB", p[0], "/v1/clicknm/formularios/"+id+p[1], `{"nome": "x"}`); st != http.StatusNotFound {
			t.Errorf("gestor do B em %s %s = %d, quer 404", p[0], p[1], st)
		}
	}
	if st, _, _ := c.pedir(t, "gestorB", http.MethodGet, "/v1/clicknm/listas/"+c.a.lista.String()+"/formularios", ""); st != http.StatusNotFound {
		t.Errorf("gestor do B lendo os formulários da lista do A = %d, quer 404", st)
	}
	if st, _, _ := c.pedir(t, "atendente", http.MethodPost, "/v1/clicknm/formularios/"+id+"/despublicar", ""); st != http.StatusForbidden {
		t.Errorf("atendente despublicando = %d, quer 403", st)
	}
	if st, d, _ := c.pedir(t, "atendente", http.MethodGet, "/v1/clicknm/listas/"+c.a.lista.String()+"/formularios", ""); st != http.StatusOK || len(d["itens"].([]any)) != 1 {
		t.Errorf("atendente lendo os formulários = %d %v", st, d)
	}
}

func (c cenaFormulario) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := c.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
