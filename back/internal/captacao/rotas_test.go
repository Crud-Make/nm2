package captacao

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/conversa"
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

// enviadorFalso é a fronteira do envio de template: guarda as chamadas e falha quando falha é true.
type enviadorFalso struct {
	chamadas []map[string]string
	falha    bool
	motivo   string // não vazio: recusa como o envio real faz, com motivo em português
}

func (e *enviadorFalso) EnviarPrimeiraMensagem(_ context.Context, _, _, _, _ pgtype.UUID, v map[string]string) error {
	e.chamadas = append(e.chamadas, v)
	if e.motivo != "" {
		return &conversa.ErrPrimeiraMensagem{Motivo: e.motivo}
	}
	if e.falha {
		return errors.New("meta fora")
	}
	return nil
}

type ambiente struct {
	pool    *pgxpool.Pool
	h       http.Handler
	enviado *enviadorFalso
	tenantA pgtype.UUID
	tenantB pgtype.UUID
}

func novoAmbiente(t *testing.T) ambiente {
	t.Helper()
	pool := testebanco.Pool(t)
	c, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	a := ambiente{pool: pool, enviado: &enviadorFalso{}}
	for _, alvo := range []*pgtype.UUID{&a.tenantA, &a.tenantB} {
		if err := pool.QueryRow(t.Context(), "INSERT INTO tenants (nome) VALUES ('cap') RETURNING id").Scan(alvo); err != nil {
			t.Fatal(err)
		}
	}
	v := sessoesFalsas{
		"admin-a": {TenantID: a.tenantA, Papel: sessao.Admin}, "atend-a": {TenantID: a.tenantA, Papel: sessao.Atendente, UsuarioID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true}},
		"admin-b": {TenantID: a.tenantB, Papel: sessao.Admin, UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}},
	}
	m := New(pool, c, "https://api.exemplo", a.enviado)
	a.h = servidor.New(nil, "dev", m.Rotas(v)...)
	return a
}

func (a ambiente) chamar(t *testing.T, metodo, caminho, cookie, tipo string, corpo []byte, cab ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, bytes.NewReader(corpo))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	if tipo != "" {
		req.Header.Set("Content-Type", tipo)
	}
	for i := 0; i+1 < len(cab); i += 2 {
		req.Header.Set(cab[i], cab[i+1])
	}
	resp := httptest.NewRecorder()
	a.h.ServeHTTP(resp, req)
	return resp
}

func (a ambiente) criarFonte(t *testing.T, corpo string) (id, token string) {
	t.Helper()
	resp := a.chamar(t, http.MethodPost, "/v1/fontes-de-lead", "admin-a", "application/json", []byte(corpo))
	if resp.Code != http.StatusCreated {
		t.Fatalf("criar fonte = %d %s", resp.Code, resp.Body)
	}
	var f fonteJSON
	if err := json.Unmarshal(resp.Body.Bytes(), &f); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(f.URL, "https://api.exemplo/entrada/") {
		t.Fatalf("url = %q", f.URL)
	}
	return f.ID, strings.TrimPrefix(f.URL, "https://api.exemplo/entrada/")
}

func TestAdminSoAdminEEntreTenants(t *testing.T) {
	a := novoAmbiente(t)
	id, _ := a.criarFonte(t, `{"nome":"Site"}`)
	casos := []struct {
		cookie string
		quer   int
	}{{"", 401}, {"atend-a", 403}, {"admin-b", 404}, {"admin-a", 200}}
	for _, c := range casos {
		resp := a.chamar(t, http.MethodGet, "/v1/fontes-de-lead/"+id+"/chegadas", c.cookie, "", nil)
		if resp.Code != c.quer {
			t.Errorf("chegadas com %q = %d, quero %d", c.cookie, resp.Code, c.quer)
		}
	}
	if resp := a.chamar(t, http.MethodGet, "/v1/fontes-de-lead", "atend-a", "", nil); resp.Code != 403 {
		t.Errorf("listar como atendente = %d", resp.Code)
	}
}

func TestSegredoApareceUmaVez(t *testing.T) {
	a := novoAmbiente(t)
	id, _ := a.criarFonte(t, `{"nome":"Site"}`)
	resp := a.chamar(t, http.MethodPost, "/v1/fontes-de-lead/"+id+"/segredo", "admin-a", "", nil)
	if resp.Code != 200 || !strings.Contains(resp.Body.String(), `"segredo"`) {
		t.Fatalf("gerar = %d %s", resp.Code, resp.Body)
	}
	lista := a.chamar(t, http.MethodGet, "/v1/fontes-de-lead", "admin-a", "", nil)
	if !strings.Contains(lista.Body.String(), `"temSegredo":true`) {
		t.Errorf("lista sem temSegredo: %s", lista.Body)
	}
	var segredo struct{ Segredo string }
	_ = json.Unmarshal(resp.Body.Bytes(), &segredo)
	if strings.Contains(lista.Body.String(), segredo.Segredo) {
		t.Error("a lista devolveu o segredo")
	}
	if r := a.chamar(t, http.MethodDelete, "/v1/fontes-de-lead/"+id+"/segredo", "admin-a", "", nil); r.Code != 204 {
		t.Errorf("remover = %d", r.Code)
	}
}

func assinar(segredo string, corpo []byte) string {
	mac := hmac.New(sha256.New, []byte(segredo))
	mac.Write(corpo)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestEntradaAssinatura(t *testing.T) {
	a := novoAmbiente(t)
	id, token := a.criarFonte(t, `{"nome":"Site"}`)
	resp := a.chamar(t, http.MethodPost, "/v1/fontes-de-lead/"+id+"/segredo", "admin-a", "", nil)
	var s struct{ Segredo string }
	_ = json.Unmarshal(resp.Body.Bytes(), &s)
	corpo := []byte(`{"nome":"Maria","telefone":"(11) 98765-4321"}`)
	for _, sig := range []string{"", "zz" + assinar(s.Segredo, corpo)[2:]} {
		r := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", corpo, "X-Assinatura", sig)
		if r.Code != 401 {
			t.Errorf("assinatura %q = %d, quero 401", sig, r.Code)
		}
	}
	r := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", corpo, "X-Assinatura", assinar(s.Segredo, corpo))
	if r.Code != 200 {
		t.Fatalf("assinatura certa = %d %s", r.Code, r.Body)
	}
	hist := a.chamar(t, http.MethodGet, "/v1/fontes-de-lead/"+id+"/chegadas", "admin-a", "", nil).Body.String()
	if !strings.Contains(hist, `"recusado"`) || !strings.Contains(hist, "Assinatura ausente") || !strings.Contains(hist, `"criado"`) {
		t.Errorf("histórico sem recusa e criado: %s", hist)
	}
}

func TestEntradaLimitesETokens(t *testing.T) {
	a := novoAmbiente(t)
	id, token := a.criarFonte(t, `{"nome":"Site"}`)
	if r := a.chamar(t, http.MethodPost, "/entrada/"+strings.Repeat("z", 43), "", "application/json", []byte(`{}`)); r.Code != 404 {
		t.Errorf("token desconhecido = %d", r.Code)
	}
	if r := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", bytes.Repeat([]byte("a"), corpoMaxEntrada+1)); r.Code != 413 {
		t.Errorf("corpo grande = %d", r.Code)
	}
	if r := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", []byte(`não é json`)); r.Code != 400 {
		t.Errorf("corpo ruim = %d", r.Code)
	}
	a.chamar(t, http.MethodPatch, "/v1/fontes-de-lead/"+id, "admin-a", "application/json", []byte(`{"ativa":false}`))
	if r := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", []byte(`{}`)); r.Code != 404 {
		t.Errorf("fonte pausada = %d", r.Code)
	}
	a.chamar(t, http.MethodPatch, "/v1/fontes-de-lead/"+id, "admin-a", "application/json", []byte(`{"ativa":true}`))
	var ultimo int
	for range 62 {
		ultimo = a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", []byte(`{"nome":"x"}`)).Code
	}
	if ultimo != 429 {
		t.Errorf("61º envio no minuto = %d, quero 429", ultimo)
	}
}

func TestEntradaCriaContatoEConversaERepete(t *testing.T) {
	a := novoAmbiente(t)
	_, token := a.criarFonte(t, `{"nome":"Site do escritório","iaChama":true,"templateId":"0197d6f0-0000-7000-8000-000000000001"}`)
	corpo := []byte(`{"nome":"Maria","telefone":"(11) 8765-4321","consentimento":true,"idExterno":"L1","cidade":"SP"}`)
	r1 := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", corpo)
	if r1.Code != 200 || !strings.Contains(r1.Body.String(), `"repetido":false`) {
		t.Fatalf("1º envio = %d %s", r1.Code, r1.Body)
	}
	var conversas int
	err := a.pool.QueryRow(t.Context(), `SELECT count(*) FROM conversas c JOIN contatos ct ON ct.id = c.contato_id
		WHERE c.tenant_id = $1 AND ct.id_externo = '5511987654321' AND c.canal = 'whatsapp' AND c.atendimento = 'ia'`, a.tenantA).Scan(&conversas)
	if err != nil || conversas != 1 {
		t.Fatalf("conversa do lead (9º dígito, na IA) = %d, %v", conversas, err)
	}
	if len(a.enviado.chamadas) != 1 || a.enviado.chamadas[0]["nome"] != "Maria" {
		t.Errorf("primeira mensagem = %v", a.enviado.chamadas)
	}
	// mesmo idExterno e mesmo telefone sem id: ambos repetem e devolvem o mesmo id
	r2 := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", corpo)
	r3 := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", []byte(`{"telefone":"11987654321"}`))
	for _, r := range []*httptest.ResponseRecorder{r2, r3} {
		var got struct {
			ID       string
			Repetido bool
		}
		_ = json.Unmarshal(r.Body.Bytes(), &got)
		var primeiro struct{ ID string }
		_ = json.Unmarshal(r1.Body.Bytes(), &primeiro)
		if !got.Repetido || got.ID != primeiro.ID {
			t.Errorf("repetido = %+v, quero o id %s", got, primeiro.ID)
		}
	}
	if len(a.enviado.chamadas) != 1 {
		t.Errorf("repetido mandou outra mensagem: %d", len(a.enviado.chamadas))
	}
}

func TestEntradaSemTelefoneSemConsentimentoEFalhaNoEnvio(t *testing.T) {
	a := novoAmbiente(t)
	_, token := a.criarFonte(t, `{"nome":"Site","iaChama":true,"templateId":"0197d6f0-0000-7000-8000-000000000001"}`)
	motivo := func(esperado string) {
		t.Helper()
		var n int
		err := a.pool.QueryRow(t.Context(), `SELECT count(*) FROM conversas WHERE tenant_id = $1 AND motivo = $2
			AND atendimento = 'aguardando_humano'`, a.tenantA, esperado).Scan(&n)
		if err != nil || n != 1 {
			t.Errorf("conversas com motivo %q = %d, %v", esperado, n, err)
		}
	}
	a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", []byte(`{"nome":"Sem Fone","email":"s@x.com"}`))
	motivo(MotivoSemTelefone)
	a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/x-www-form-urlencoded", []byte(`nome=Ana&telefone=21999990000`))
	motivo(MotivoSemConsentimento)
	if len(a.enviado.chamadas) != 0 {
		t.Error("enviou sem consentimento")
	}
	a.enviado.falha = true
	a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", []byte(`{"telefone":"31988887777","consentimento":true}`))
	motivo(MotivoFalhaNoEnvio)
}

func TestEntradaFormularioRedireciona(t *testing.T) {
	a := novoAmbiente(t)
	_, token := a.criarFonte(t, `{"nome":"Site","redirecionarPara":"https://site.exemplo/obrigado"}`)
	r := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/x-www-form-urlencoded", []byte(`nome=Ana&telefone=21999990001`))
	if r.Code != http.StatusSeeOther || r.Header().Get("Location") != "https://site.exemplo/obrigado" {
		t.Errorf("form = %d %q", r.Code, r.Header().Get("Location"))
	}
}

func TestNormalizarTelefone(t *testing.T) {
	casos := map[string]string{
		"(11) 98765-4321": "5511987654321", "11 8765-4321": "5511987654321", "+55 11 8765-4321": "5511987654321",
		"5511987654321": "5511987654321", "(11) 3234-5678": "551132345678", "+1 415 555 0100": "14155550100", "123": "",
	}
	for in, quer := range casos {
		if got := normalizarTelefone(in); got != quer {
			t.Errorf("normalizarTelefone(%q) = %q, quero %q", in, got, quer)
		}
	}
}

func TestEntradaNotaOrigemRecusasEPaginacao(t *testing.T) {
	a := novoAmbiente(t)
	id, token := a.criarFonte(t, `{"nome":"Site do escritório","iaChama":true,"templateId":"0197d6f0-0000-7000-8000-000000000001"}`)
	a.enviado.motivo = "Cliente pediu para não receber mensagens"
	corpo := []byte(`{"nome":"Rui","telefone":"21988880000","consentimento":true,"cidade":"Niterói"}`)
	a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", corpo)
	var origem, texto, motivo string
	err := a.pool.QueryRow(t.Context(), `SELECT c.origem, n.texto, c.motivo FROM conversas c
		JOIN notas_conversa n ON n.conversa_id = c.id AND n.tenant_id = c.tenant_id
		WHERE c.tenant_id = $1 AND n.autor_id IS NULL AND n.origem = 'Captação: Site do escritório'`, a.tenantA).Scan(&origem, &texto, &motivo)
	if err != nil || origem != "Site do escritório" || motivo != "Cliente pediu para não receber mensagens" {
		t.Fatalf("origem %q motivo %q: %v", origem, motivo, err)
	}
	for _, trecho := range []string{"Nome: Rui", "Telefone: 5521988880000", "cidade: Niterói"} {
		if !strings.Contains(texto, trecho) {
			t.Errorf("nota sem %q: %s", trecho, texto)
		}
	}
	a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", bytes.Repeat([]byte("a"), corpoMaxEntrada+1))
	a.chamar(t, http.MethodPatch, "/v1/fontes-de-lead/"+id, "admin-a", "application/json", []byte(`{"ativa":false}`))
	a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", corpo)
	hist := a.chamar(t, http.MethodGet, "/v1/fontes-de-lead/"+id+"/chegadas", "admin-a", "", nil).Body.String()
	for _, m := range []string{"Corpo grande demais", "Fonte pausada"} {
		if !strings.Contains(hist, m) {
			t.Errorf("histórico sem %q: %s", m, hist)
		}
	}
	var pagina struct{ Itens []struct{ ID string } }
	_ = json.Unmarshal([]byte(hist), &pagina)
	depois := a.chamar(t, http.MethodGet, "/v1/fontes-de-lead/"+id+"/chegadas?cursor="+pagina.Itens[0].ID, "admin-a", "", nil).Body.String()
	if strings.Contains(depois, pagina.Itens[0].ID) || !strings.Contains(depois, pagina.Itens[1].ID) {
		t.Errorf("cursor não pulou o primeiro: %s", depois)
	}
}
