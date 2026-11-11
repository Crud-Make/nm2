package whatsapp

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

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// Spec 009: derivação das variáveis, sincronia, criar, apagar e o payload de envio, com a Meta falsa na fronteira.

func conteudoDe(t *testing.T, bruto string) conteudoTemplate {
	t.Helper()
	var c conteudoTemplate
	if err := json.Unmarshal([]byte(bruto), &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestDerivar_VariaveisNumeradasNomeadasEOQueNaoSuportamos(t *testing.T) {
	pos := derivar(conteudoDe(t, `{"components":[{"type":"BODY","text":"Oi {{1}}, processo {{2}}. {{1}}","example":{"body_text":[["Maria","123"]]}},{"type":"FOOTER","text":"x"}]}`))
	if pos.Nomeado || !pos.Suportado || len(pos.Variaveis) != 2 || pos.Variaveis[1] != (Variavel{Nome: "2", Exemplo: "123"}) {
		t.Errorf("posicional = %+v, quero 2 variáveis sem repetir, com exemplo", pos)
	}
	nom := derivar(conteudoDe(t, `{"parameter_format":"NAMED","components":[{"type":"BODY","text":"Oi {{nome}}","example":{"body_text_named_params":[{"param_name":"nome","example":"Ana"}]}}]}`))
	if !nom.Nomeado || len(nom.Variaveis) != 1 || nom.Variaveis[0] != (Variavel{Nome: "nome", Exemplo: "Ana"}) {
		t.Errorf("nomeado = %+v", nom)
	}
	for _, c := range []string{
		`{"components":[{"type":"HEADER","format":"IMAGE"},{"type":"BODY","text":"oi"}]}`,
		`{"components":[{"type":"BODY","text":"oi"},{"type":"BUTTONS","buttons":[{"type":"URL","url":"https://x/{{1}}"}]}]}`,
		`{"components":[{"type":"CAROUSEL"}]}`,
	} {
		if derivar(conteudoDe(t, c)).Suportado {
			t.Errorf("%s: quero não suportado (cabeçalho de mídia, botão com parâmetro, carrossel)", c)
		}
	}
	if sem := derivar(conteudoDe(t, `{"components":[{"type":"BODY","text":"Sem variável"}]}`)); len(sem.Variaveis) != 0 || !sem.Suportado {
		t.Errorf("sem variável = %+v", sem)
	}
}

func TestSituacaoDa_StatusDaMetaNoEnumDoContrato(t *testing.T) {
	for meta, quer := range map[string]string{"APPROVED": "aprovado", "PENDING": "em_analise", "REJECTED": "recusado", "PAUSED": "pausado", "DISABLED": "desativado", "OUTRO": "desativado"} {
		if got := situacaoDa(meta); got != quer {
			t.Errorf("situacaoDa(%s) = %s, quero %s", meta, got, quer)
		}
	}
}

func TestPayloadTemplate_PosicionalSoTextoNomeadoComNome(t *testing.T) {
	ps := []conversa.Parametro{{Nome: "1", Valor: "Maria"}}
	pos, _ := json.Marshal(payloadTemplate(&conversa.EnvioTemplate{Nome: "a", Idioma: "pt_BR", Parametros: ps}))
	if strings.Contains(string(pos), "parameter_name") || !strings.Contains(string(pos), `"code":"pt_BR"`) {
		t.Errorf("posicional = %s", pos)
	}
	nom, _ := json.Marshal(payloadTemplate(&conversa.EnvioTemplate{Nome: "a", Idioma: "pt_BR", Nomeado: true, Parametros: []conversa.Parametro{{Nome: "nome", Valor: "Ana"}}}))
	if !strings.Contains(string(nom), `"parameter_name":"nome"`) {
		t.Errorf("nomeado = %s", nom)
	}
	if vazio, _ := json.Marshal(payloadTemplate(&conversa.EnvioTemplate{Nome: "a", Idioma: "pt"})); strings.Contains(string(vazio), "components") {
		t.Errorf("sem parâmetros não leva components: %s", vazio)
	}
}

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

// metaTemplates é a Graph API dos templates: duas páginas na lista, e cada chamada fica registrada.
type metaTemplates struct {
	mu      sync.Mutex
	lista   []map[string]any
	chamada []string // "METODO caminho?consulta"
	corpos  []map[string]any
	recusa  string // corpo de erro 400 para o POST
}

func (m *metaTemplates) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chamada = append(m.chamada, r.Method+" "+r.URL.Path+"?"+r.URL.Query().Encode())
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && r.URL.Query().Get("after") == "":
		saida, _ := json.Marshal(map[string]any{"data": m.lista[:1], "paging": map[string]any{"cursors": map[string]string{"after": "p2"}, "next": "https://x/proxima"}})
		_, _ = w.Write(saida)
	case r.Method == http.MethodGet:
		saida, _ := json.Marshal(map[string]any{"data": m.lista[1:]})
		_, _ = w.Write(saida)
	case r.Method == http.MethodPost:
		var corpo map[string]any
		_ = json.NewDecoder(r.Body).Decode(&corpo)
		m.corpos = append(m.corpos, corpo)
		if m.recusa != "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(m.recusa))
			return
		}
		_, _ = w.Write([]byte(`{"id":"900","status":"PENDING","category":"UTILITY"}`))
	default:
		_, _ = w.Write([]byte(`{"success":true}`))
	}
}

func (m *metaTemplates) chamadas(prefixo string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, c := range m.chamada {
		if strings.HasPrefix(c, prefixo) {
			n++
		}
	}
	return n
}

func modeloDaLista(id, nome, idioma, status string) map[string]any {
	return map[string]any{
		"id": id, "name": nome, "language": idioma, "status": status, "category": "UTILITY", "rejected_reason": "NONE",
		"components": []any{map[string]any{"type": "BODY", "text": "Oi {{1}}", "example": map[string]any{"body_text": [][]string{{"Maria"}}}}},
	}
}

type templatesDeTeste struct {
	t       *Templates
	h       http.Handler
	meta    *metaTemplates
	sessoes sessoesFalsas
	esc     escritorio
	agora   time.Time
}

func novoTemplatesDeTeste(t *testing.T) *templatesDeTeste {
	t.Helper()
	e, _, pool := novoEnvio(t)
	m := &metaTemplates{lista: []map[string]any{
		modeloDaLista("1", "retorno", "pt_BR", "APPROVED"), modeloDaLista("2", "retorno", "pt", "PENDING"),
		modeloDaLista("3", "antigo", "pt_BR", "REJECTED"),
	}}
	srv := httptest.NewServer(m)
	t.Cleanup(srv.Close)
	e.http, e.base = srv.Client(), srv.URL
	esc := novoEscritorio(t, pool, e, true)
	tpl := NovoTemplates(pool, e)
	d := &templatesDeTeste{t: tpl, meta: m, sessoes: sessoesFalsas{}, esc: esc, agora: time.Now()}
	tpl.agora = func() time.Time { return d.agora }
	d.h = servidor.New(pool, "teste", tpl.Rotas(d.sessoes)...)
	d.entrar("atendente", esc.tenant, sessao.Atendente)
	d.entrar("admin", esc.tenant, sessao.Admin)
	return d
}

func (d *templatesDeTeste) entrar(token string, tenant pgtype.UUID, papel sessao.Papel) {
	d.sessoes[token] = sessao.Identidade{TenantID: tenant, Papel: papel}
}

func (d *templatesDeTeste) pedir(token, metodo, caminho, corpo string) (int, map[string]any) {
	r := httptest.NewRequestWithContext(context.Background(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	d.h.ServeHTTP(w, r)
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, resp
}

func TestTemplates_ListarSincronizaPagina_E_SoVoltaAMetaDepoisDe5Min(t *testing.T) {
	d := novoTemplatesDeTeste(t)
	if st, _ := d.pedir("", http.MethodGet, "/v1/templates", ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	st, corpo := d.pedir("atendente", http.MethodGet, "/v1/templates", "")
	itens, _ := corpo["itens"].([]any)
	if st != http.StatusOK || len(itens) != 3 {
		t.Fatalf("listar = %d %v, quero 3 templates das duas páginas", st, corpo)
	}
	primeiro := itens[1].(map[string]any) // ordem: nome, idioma → antigo, retorno pt, retorno pt_BR
	if itens[0].(map[string]any)["situacao"] != "recusado" || primeiro["idioma"] != "pt" || primeiro["situacao"] != "em_analise" {
		t.Errorf("itens = %v, quero pt e pt_BR como templates diferentes e as situações mapeadas", itens)
	}
	vars := itens[2].(map[string]any)["variaveis"].([]any)
	if len(vars) != 1 || vars[0].(map[string]any)["exemplo"] != "Maria" {
		t.Errorf("variáveis = %v, quero a derivada do corpo com exemplo", vars)
	}
	d.pedir("atendente", http.MethodGet, "/v1/templates", "")
	if n := d.meta.chamadas("GET"); n != 2 {
		t.Errorf("GETs na Meta = %d, quero 2 (duas páginas) e nada na segunda abertura", n)
	}
	d.agora = d.agora.Add(6 * time.Minute)
	d.meta.lista = d.meta.lista[:2] // "antigo" sumiu da Meta
	_, corpo = d.pedir("atendente", http.MethodGet, "/v1/templates", "")
	itens = corpo["itens"].([]any)
	if len(itens) != 3 || itens[0].(map[string]any)["nome"] != "antigo" || itens[0].(map[string]any)["situacao"] != "desativado" {
		t.Errorf("depois de sumir = %v, quero antigo desativado e não apagado", itens)
	}
}

func TestTemplates_CriarSoAdminEMetaRecusaVira422(t *testing.T) {
	d := novoTemplatesDeTeste(t)
	corpo := `{"nome":"novo_aviso","idioma":"pt_BR","categoria":"utilidade","texto":"Olá {{1}}, novidade.","exemplos":{"1":"Maria"}}`
	if st, _ := d.pedir("", http.MethodPost, "/v1/templates", corpo); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if st, _ := d.pedir("atendente", http.MethodPost, "/v1/templates", corpo); st != http.StatusForbidden {
		t.Errorf("atendente = %d, quero 403", st)
	}
	st, resp := d.pedir("admin", http.MethodPost, "/v1/templates", `{"nome":"novo_aviso","categoria":"utilidade","texto":"Olá {{1}}"}`)
	if st != http.StatusBadRequest || d.meta.chamadas("POST") != 0 {
		t.Errorf("sem exemplo = %d %v, quero 400 sem chamar a Meta", st, resp)
	}
	st, resp = d.pedir("admin", http.MethodPost, "/v1/templates", corpo)
	if st != http.StatusCreated || resp["situacao"] != "em_analise" || resp["categoria"] != "utilidade" {
		t.Fatalf("criar = %d %v, quero 201 em_analise", st, resp)
	}
	enviado := d.meta.corpos[0]
	comp := enviado["components"].([]any)[0].(map[string]any)
	if enviado["name"] != "novo_aviso" || enviado["language"] != "pt_BR" || enviado["category"] != "UTILITY" || comp["example"] == nil {
		t.Errorf("corpo à Meta = %v, quero nome, idioma, categoria e exemplo", enviado)
	}
	d.meta.recusa = `{"error":{"code":100,"message":"x","error_user_msg":"Texto fora da política"}}`
	st, resp = d.pedir("admin", http.MethodPost, "/v1/templates", corpo)
	if st != http.StatusUnprocessableEntity || resp["detail"] != "Texto fora da política" {
		t.Errorf("Meta recusou = %d %v, quero 422 com o motivo", st, resp)
	}
}

func TestTemplates_ApagarSoAVarianteEIsolaEscritorios(t *testing.T) {
	d := novoTemplatesDeTeste(t)
	_, corpo := d.pedir("atendente", http.MethodGet, "/v1/templates", "")
	pt := corpo["itens"].([]any)[1].(map[string]any)["id"].(string) // retorno pt, hsm_id 2
	if st, _ := d.pedir("atendente", http.MethodDelete, "/v1/templates/"+pt, ""); st != http.StatusForbidden {
		t.Errorf("atendente = %d, quero 403", st)
	}
	d.entrar("de-fora", d.novoTenant(), sessao.Admin)
	if st, _ := d.pedir("de-fora", http.MethodDelete, "/v1/templates/"+pt, ""); st != http.StatusNotFound {
		t.Errorf("outro escritório = %d, quero 404", st)
	}
	if st, _ := d.pedir("admin", http.MethodDelete, "/v1/templates/"+pt, ""); st != http.StatusNoContent {
		t.Fatalf("apagar = %d, quero 204", st)
	}
	apagou := d.meta.chamada[len(d.meta.chamada)-1]
	if !strings.HasPrefix(apagou, "DELETE /waba/message_templates") || !strings.Contains(apagou, "hsm_id=2") || !strings.Contains(apagou, "name=retorno") {
		t.Errorf("chamada = %s, quero DELETE só da variante, com hsm_id e name", apagou)
	}
	_, corpo = d.pedir("atendente", http.MethodGet, "/v1/templates", "")
	if n := len(corpo["itens"].([]any)); n != 2 {
		t.Errorf("depois de apagar há %d templates, quero 2", n)
	}
}

func (d *templatesDeTeste) novoTenant() pgtype.UUID {
	var id pgtype.UUID
	if err := d.t.pool.QueryRow(context.Background(), `INSERT INTO tenants (nome) VALUES ('Outro') RETURNING id`).Scan(&id); err != nil {
		panic(err)
	}
	return id
}

func TestTemplates_ModeloDeOutroEscritorioNaoEncontrado(t *testing.T) {
	d := novoTemplatesDeTeste(t)
	if _, err := d.t.Listar(t.Context(), d.esc.tenant); err != nil {
		t.Fatal(err)
	}
	linhas, err := db.New(d.t.pool).ListarTemplates(t.Context(), d.esc.tenant)
	if err != nil || len(linhas) == 0 {
		t.Fatalf("linhas = %d, %v", len(linhas), err)
	}
	m, err := d.t.Modelo(t.Context(), d.esc.tenant, linhas[0].ID)
	if err != nil || m.Nome == "" || len(m.Variaveis) != 1 {
		t.Fatalf("modelo do dono = %+v, %v", m, err)
	}
	if _, err := d.t.Modelo(t.Context(), d.novoTenant(), linhas[0].ID); err == nil {
		t.Error("outro escritório leu o template")
	}
}
