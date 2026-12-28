package chaves

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// validadorFalso devolve sempre a mesma identidade: o 401 sem sessão é do Security Gate.
type validadorFalso struct{ id sessao.Identidade }

func (v validadorFalso) Validar(context.Context, []byte) (sessao.Identidade, error) { return v.id, nil }

type resposta struct {
	status int
	corpo  string
}

const (
	rotaEmbeddings = "/v1/embeddings"
	rotaResponses  = "/v1/responses"
	recusaDeModels = `{"error":{"code":"missing_scope","message":"Missing scopes: api.model.read"}}`
)

type ambiente struct {
	banco     *bancoFalso
	m         *Modulo
	mux       *http.ServeMux
	respostas map[string]resposta // por caminho do provedor falso; o que falta responde 200
	chamadas  []string            // caminhos chamados no provedor, na ordem
}

func novoAmbiente(t *testing.T, id sessao.Identidade) *ambiente {
	t.Helper()
	// A chave dos testes é restrita: sem a permissão "List models", que o sistema não usa.
	a := &ambiente{banco: novoBanco(), respostas: map[string]resposta{"/v1/models": {http.StatusForbidden, recusaDeModels}}}
	prov := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.chamadas = append(a.chamadas, r.URL.Path)
		if r.Header.Get("Authorization") != "Bearer "+chaveTela {
			t.Errorf("%s %s sem Authorization: Bearer", r.Method, r.URL.Path)
		}
		conferirCorpo(t, r)
		resp, ok := a.respostas[r.URL.Path]
		if !ok {
			resp.status = http.StatusOK
		}
		w.WriteHeader(resp.status)
		_, _ = io.WriteString(w, resp.corpo)
	}))
	t.Cleanup(prov.Close)
	a.m = &Modulo{fonte: novaFonte(a.banco, novaCifra(t), map[Provedor]string{OpenAI: chaveEnv}),
		testador: provedorHTTP{cliente: prov.Client(), base: prov.URL}}
	a.mux = http.NewServeMux()
	for _, r := range a.m.Rotas(validadorFalso{id: id}) {
		a.mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return a
}

// conferirCorpo barra pedido que a OpenAI não aceitaria ou que guardaria a conversa do teste.
func conferirCorpo(t *testing.T, r *http.Request) {
	t.Helper()
	lido, _ := io.ReadAll(r.Body)
	quero := map[string]string{
		"POST " + rotaEmbeddings: `{"model":"` + embedding.Modelo + `","input":"ok"}`,
		"POST " + rotaResponses:  `{"model":"` + ia.ModeloConversa + `","input":"ok","max_output_tokens":16,"store":false}`,
	}[r.Method+" "+r.URL.Path]
	if string(lido) != quero || quero == "" {
		t.Errorf("teste da chave chegou como %s %s %s, quero %s", r.Method, r.URL.Path, lido, quero)
	}
}

// trocar faz o PUT com a chave da tela e devolve a resposta com o title do problema, vazio no 200.
func (a *ambiente) trocar(t *testing.T, p Provedor) (*httptest.ResponseRecorder, string) {
	t.Helper()
	resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/"+string(p), `{"chave":"`+chaveTela+`"}`)
	var problema struct{ Title string }
	if err := json.Unmarshal(resp.Body.Bytes(), &problema); err != nil {
		t.Errorf("resposta fora do formato: %v", err)
	}
	return resp, problema.Title
}

func (a *ambiente) pedir(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "token", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	resp := httptest.NewRecorder()
	a.mux.ServeHTTP(resp, req)
	return resp
}

var dono = sessao.Identidade{UsuarioID: pgtype.UUID{Valid: true, Bytes: [16]byte{1}}, Papel: sessao.Atendente,
	Email: "dono@x.com", DonoPlataforma: true}

func TestRotas_NaoDonoRecebe404(t *testing.T) {
	for _, papel := range []sessao.Papel{sessao.Atendente, sessao.Admin} {
		a := novoAmbiente(t, sessao.Identidade{Papel: papel, Email: "admin@escritorio.com"})
		for _, p := range []struct{ metodo, caminho, corpo string }{
			{http.MethodGet, "/v1/plataforma/chaves", ""},
			{http.MethodPut, "/v1/plataforma/chaves/openai", `{"chave":"` + chaveTela + `"}`},
			{http.MethodDelete, "/v1/plataforma/chaves/openai", ""},
		} {
			if resp := a.pedir(t, p.metodo, p.caminho, p.corpo); resp.Code != http.StatusNotFound {
				t.Errorf("%s %s como %s = %d, quero 404", p.metodo, p.caminho, papel, resp.Code)
			}
		}
		if len(a.chamadas) != 0 || a.banco.gravadas != 0 {
			t.Errorf("não-dono chegou ao provedor (%v) ou ao banco (%d)", a.chamadas, a.banco.gravadas)
		}
	}
}

func TestTrocar_RecusadaOuForaDoArNaoGrava(t *testing.T) {
	casos := []struct{ provedor, quero int }{
		{http.StatusUnauthorized, http.StatusUnprocessableEntity},
		{http.StatusForbidden, http.StatusUnprocessableEntity},
		{http.StatusInternalServerError, http.StatusServiceUnavailable},
		{http.StatusTooManyRequests, http.StatusServiceUnavailable},
	}
	for _, c := range casos {
		a := novoAmbiente(t, dono)
		a.respostas[rotaEmbeddings] = resposta{status: c.provedor}
		if resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/openai", `{"chave":"`+chaveTela+`"}`); resp.Code != c.quero {
			t.Errorf("provedor %d: PUT = %d, quero %d", c.provedor, resp.Code, c.quero)
		}
		if a.banco.gravadas != 0 {
			t.Errorf("provedor %d: gravou a chave", c.provedor)
		}
		if got := a.m.fonte.De(OpenAI).Chave(t.Context()); got != chaveEnv {
			t.Errorf("provedor %d: chave em uso = %q, quero a anterior", c.provedor, got)
		}
	}
}

func capturarLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var log bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return &log
}

// Cenário 2: a chave restrita ao que o sistema usa serve; pedir "List models" a recusava.
func TestTrocar_ChaveSemListModelsServe(t *testing.T) {
	a := novoAmbiente(t, dono)
	a.respostas[rotaResponses] = resposta{http.StatusOK, `{"status":"incomplete","error":null}`}
	if resp, title := a.trocar(t, OpenAI); resp.Code != http.StatusOK {
		t.Fatalf("PUT = %d %q, quero 200", resp.Code, title)
	}
	if quero := []string{rotaEmbeddings, rotaResponses}; !slices.Equal(a.chamadas, quero) {
		t.Errorf("chamadas = %v, quero %v", a.chamadas, quero)
	}
	if got := a.m.fonte.De(OpenAI).Chave(t.Context()); a.banco.gravadas != 1 || got != chaveTela {
		t.Errorf("%d gravações e chave %q, quero 1 e a nova", a.banco.gravadas, got)
	}
}

const (
	semSaldo     = "a conta do provedor está sem crédito"
	recusou      = "o provedor recusou a chave"
	bloqueou     = "o provedor bloqueou o acesso deste servidor ou projeto"
	semTeste     = "não deu para testar agora"
	semResponses = "a chave não tem permissão para conversar (Responses)"
	semEmbedding = "a chave não tem permissão para a base de conhecimento (Embeddings)"
	semModelo    = "o projeto da chave não tem acesso ao modelo "
)

// Cenários 12 e 14: cada recusa diz o motivo, nada é gravado, e nem a chave nem a mensagem do provedor saem.
func TestTrocar_RecusaDizOMotivoSemGravarNemVazar(t *testing.T) {
	const msg = `"message":"mensagem-do-provedor ` + chaveTela + `"`
	const escopo = `You have INSUFFICIENT permissions for this operation. Missing Scopes: x. mensagem-do-provedor ` + chaveTela
	casos := []struct {
		nome, rota   string
		status       int
		corpo, title string
		codigo       string // o que o log da recusa leva
		rotulo       string // o fim do title (cenário 15)
	}{
		{"cota", rotaEmbeddings, 429, `{"error":{"type":"insufficient_quota","code":null,` + msg + `}}`, semSaldo, "", "sem código, tipo insufficient_quota"},
		{"teto de gasto", rotaResponses, 429, `{"error":{"code":"project_spend_limit_exceeded",` + msg + `}}`, semSaldo, "project_spend_limit_exceeded", "código project_spend_limit_exceeded"},
		{"200 failed sem crédito", rotaResponses, 200, `{"status":"failed","error":{"code":"insufficient_quota",` + msg + `}}`, semSaldo, "insufficient_quota", "código insufficient_quota"},
		{"200 failed", rotaResponses, 200, `{"status":"failed","error":{"code":"server_error",` + msg + `}}`, semTeste, "", "código server_error"},
		{"chave inválida", rotaEmbeddings, 401, `{"error":{"code":"invalid_api_key",` + msg + `}}`, recusou, "invalid_api_key", "código invalid_api_key"},
		{"401 sem corpo", rotaResponses, 401, ``, recusou, "", "sem código"},
		{"escopo no code", rotaEmbeddings, 403, `{"error":{"code":"missing_scope",` + msg + `}}`, semEmbedding, "missing_scope", "código missing_scope"},
		{"escopo no texto, code null", rotaResponses, 401, `{"error":{"code":null,"message":"` + escopo + `"}}`, semResponses, "", "sem código"},
		{"error como texto", rotaResponses, 403, `{"error":"` + escopo + `"}`, semResponses, "", "sem código"},
		{"modelo 403", rotaEmbeddings, 403, `{"error":{"code":"model_not_found",` + msg + `}}`, semModelo + embedding.Modelo, "model_not_found", "código model_not_found"},
		{"modelo 404", rotaResponses, 404, `{"error":{"code":"model_not_found",` + msg + `}}`, semModelo + ia.ModeloConversa, "model_not_found", "código model_not_found"},
		{"ip 401", rotaEmbeddings, 401, `{"error":{"code":"ip_not_authorized",` + msg + `}}`, bloqueou, "ip_not_authorized", "código ip_not_authorized"},
		{"região", rotaResponses, 403, `{"error":{"code":"unsupported_country_region_territory",` + msg + `}}`, bloqueou, "unsupported_country_region_territory", "código unsupported_country_region_territory"},
		{"code com a chave", rotaResponses, 403, `{"error":{"code":"` + chaveTela + `",` + msg + `}}`, bloqueou, "", "sem código"},
		{"404 sem code", rotaResponses, 404, `{"error":{"code":null,` + msg + `}}`, semTeste, "", "sem código"},
		{"ritmo", rotaEmbeddings, 429, `{"error":{"code":"rate_limit_exceeded",` + msg + `}}`, semTeste, "", "código rate_limit_exceeded"},
		{"fora do ar", rotaResponses, 502, ``, semTeste, "", "sem código"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			log := capturarLog(t)
			a := novoAmbiente(t, dono)
			a.respostas[c.rota] = resposta{c.status, c.corpo}
			quero := http.StatusUnprocessableEntity
			if c.title == semTeste {
				quero = http.StatusServiceUnavailable
			}
			etapa := "Embeddings, modelo " + embedding.Modelo
			if c.rota == rotaResponses {
				etapa = "Responses, modelo " + ia.ModeloConversa
			}
			queroTitle := fmt.Sprintf("%s [etapa %s, HTTP %d, %s]", c.title, etapa, c.status, c.rotulo)
			resp, title := a.trocar(t, OpenAI)
			if resp.Code != quero || title != queroTitle {
				t.Errorf("PUT = %d %q, quero %d %q", resp.Code, title, quero, queroTitle)
			}
			if a.banco.gravadas != 0 || a.m.fonte.De(OpenAI).Chave(t.Context()) != chaveEnv {
				t.Errorf("%d gravações; quero 0 e a chave anterior", a.banco.gravadas)
			}
			registro := fmt.Sprintf(`"provedor":"openai","caminho":%q,"status":%d,"codigo":%q}`, c.rota, c.status, c.codigo)
			if recusa := quero == http.StatusUnprocessableEntity; strings.Contains(log.String(), registro) != recusa {
				t.Errorf("log = %s, quero %s só na recusa (%v)", log, registro, recusa)
			}
			if saiu := resp.Body.String() + log.String(); strings.Contains(saiu, chaveTela) || strings.Contains(saiu, "mensagem-do-provedor") {
				t.Errorf("vazou a chave ou a mensagem do provedor: %s", saiu)
			}
		})
	}
}

func TestTrocar_LimpaSemCredito(t *testing.T) {
	a := novoAmbiente(t, dono)
	a.m.fonte.De(OpenAI).Resultado(http.StatusPaymentRequired)
	if e := listar(t, a.m)[0]; e.Estado != "sem_credito" {
		t.Fatalf("antes da troca, estado = %q, quero sem_credito", e.Estado)
	}
	resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/openai", `{"chave":"`+chaveTela+`"}`)
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"estado":"configurada"`) {
		t.Errorf("PUT = %d %s, quero 200 configurada", resp.Code, resp.Body)
	}
}

func TestTrocar_ValeNaHoraEnuncaVaza(t *testing.T) {
	log := capturarLog(t)
	a := novoAmbiente(t, dono)
	if got := a.m.fonte.De(OpenAI).Chave(t.Context()); got != chaveEnv { // enche o cache com a do .env
		t.Fatalf("antes do PUT, chave = %q, quero a do .env", got)
	}
	resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/openai", `{"chave":"  `+chaveTela+` "}`)
	if resp.Code != http.StatusOK {
		t.Fatalf("PUT = %d (%s), quero 200", resp.Code, resp.Body)
	}
	if got := a.m.fonte.De(OpenAI).Chave(t.Context()); got != chaveTela {
		t.Errorf("depois do PUT, chave = %q, quero a nova sem esperar o cache", got)
	}
	corpo := resp.Body.String()
	for _, quero := range []string{`"origem":"tela"`, `"final":"ABCD"`, `"trocadaPor":"dono@x.com"`, `"estado":"configurada"`} {
		if !strings.Contains(corpo, quero) {
			t.Errorf("resposta %s sem %s", corpo, quero)
		}
	}
	if strings.Contains(string(a.banco.linhas["openai"].Cifrada), chaveTela) {
		t.Error("a chave foi gravada em claro")
	}
	lista := a.pedir(t, http.MethodGet, "/v1/plataforma/chaves", "").Body.String()
	removida := a.pedir(t, http.MethodDelete, "/v1/plataforma/chaves/openai", "")
	if !strings.Contains(removida.Body.String(), `"origem":"env"`) {
		t.Errorf("DELETE = %s, quero voltar à do .env", removida.Body)
	}
	if !strings.Contains(log.String(), `"msg":"chave.trocada.v1"`) {
		t.Errorf("log sem chave.trocada.v1: %s", log.String())
	}
	for nome, texto := range map[string]string{"PUT": corpo, "GET": lista, "DELETE": removida.Body.String(), "log": log.String()} {
		if strings.Contains(texto, chaveTela) || strings.Contains(texto, chaveEnv) {
			t.Errorf("%s vazou a chave: %s", nome, texto)
		}
	}
}

func TestTrocar_CorpoInvalido(t *testing.T) {
	a := novoAmbiente(t, dono)
	for _, corpo := range []string{`{"chave":"curta"}`, `{"chave":"` + chaveTela + `","x":1}`, `nada`} {
		if resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/openai", corpo); resp.Code != http.StatusBadRequest {
			t.Errorf("corpo %s = %d, quero 400", corpo, resp.Code)
		}
	}
	if len(a.chamadas) != 0 {
		t.Error("corpo inválido chegou ao provedor")
	}
}

func TestTrocar_CorpoChunkedGrandeDa413(t *testing.T) {
	a := novoAmbiente(t, dono)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/v1/plataforma/chaves/openai",
		strings.NewReader(`{"chave":"`+strings.Repeat("a", corpoMaxTrocar)+`"}`))
	req.ContentLength = -1 // sem Content-Length, como no chunked: só o MaxBytesReader barra
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "token", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	resp := httptest.NewRecorder()
	a.mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("chunked acima do teto = %d, quero 413", resp.Code)
	}
}

// A chave do MinutoNM é testada na OpenAI como a do agente, e não mexe nela (spec 019, item 19).
func TestTrocar_ChaveDoMinutoNMSeparada(t *testing.T) {
	a := novoAmbiente(t, dono)
	resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/minutonm", `{"chave":"`+chaveTela+`"}`)
	if resp.Code != http.StatusOK || !slices.Equal(a.chamadas, []string{rotaResponses}) {
		t.Fatalf("PUT minutonm = %d com %v, quero 200 e só %s", resp.Code, a.chamadas, rotaResponses)
	}
	if got := a.m.fonte.De(MinutoNM).Chave(t.Context()); got != chaveTela {
		t.Errorf("chave do MinutoNM = %q, quero a nova", got)
	}
	if got := a.m.fonte.De(OpenAI).Chave(t.Context()); got != chaveEnv {
		t.Errorf("chave do agente = %q, quero a do .env intacta", got)
	}
}

// Spec 101, cenário 11: a tela traz as duas da OpenAI, testadas nela; a linha antiga da Anthropic não aparece nem muda.
func TestChaves_SoAsDaOpenAI(t *testing.T) {
	if base := novoProvedorHTTP(nil).base; base != "https://api.openai.com" {
		t.Errorf("a chave é testada em %s, quero a OpenAI", base)
	}
	a := novoAmbiente(t, dono)
	a.banco.linhas["anthropic"] = gravada(t, a.m.fonte.cifra, "anthropic", chaveTela)
	for _, metodo := range []string{http.MethodPut, http.MethodDelete} {
		for _, p := range []string{"anthropic", "meta"} {
			if resp := a.pedir(t, metodo, "/v1/plataforma/chaves/"+p, `{"chave":"`+chaveTela+`"}`); resp.Code != http.StatusNotFound {
				t.Errorf("%s %s = %d, quero 404", metodo, p, resp.Code)
			}
		}
	}
	if _, ficou := a.banco.linhas["anthropic"]; !ficou || len(a.chamadas) != 0 || a.banco.gravadas != 0 {
		t.Errorf("a linha antiga mudou (ficou=%v) ou o pedido passou da rota (%d testes, %d gravações)", ficou, len(a.chamadas), a.banco.gravadas)
	}
	for _, p := range []string{"openai", "minutonm"} {
		if resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/"+p, `{"chave":"`+chaveTela+`"}`); resp.Code != http.StatusOK {
			t.Errorf("PUT %s = %d (%s), quero 200", p, resp.Code, resp.Body)
		}
	}
	if quero := []string{rotaEmbeddings, rotaResponses, rotaResponses}; !slices.Equal(a.chamadas, quero) {
		t.Errorf("chamadas ao provedor = %v, quero %v: as 2 chaves testadas", a.chamadas, quero)
	}
	var vistos []Provedor
	for _, e := range listar(t, a.m) {
		vistos = append(vistos, e.Provedor)
	}
	if quero := []Provedor{OpenAI, MinutoNM, GoogleClientID, GoogleClientSecret}; !slices.Equal(vistos, quero) {
		t.Errorf("listagem = %v, quero %v", vistos, quero)
	}
}

// Cenário 15: sem resposta do provedor, a tela diz a etapa e que não houve HTTP.
func TestTrocar_SemRedeDizAEtapa(t *testing.T) {
	a := novoAmbiente(t, dono)
	fechado := httptest.NewServer(http.NotFoundHandler())
	fechado.Close()
	a.m.testador = provedorHTTP{cliente: fechado.Client(), base: fechado.URL}
	quero := semTeste + " [etapa Embeddings, modelo " + embedding.Modelo + ", sem resposta HTTP]"
	if resp, title := a.trocar(t, OpenAI); resp.Code != http.StatusServiceUnavailable || title != quero {
		t.Errorf("PUT = %d %q, quero 503 %q", resp.Code, title, quero)
	}
}
