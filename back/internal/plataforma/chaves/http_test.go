package chaves

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// validadorFalso devolve sempre a mesma identidade: o 401 sem sessão é do Security Gate.
type validadorFalso struct{ id sessao.Identidade }

func (v validadorFalso) Validar(context.Context, []byte) (sessao.Identidade, error) { return v.id, nil }

type ambiente struct {
	banco    *bancoFalso
	m        *Modulo
	mux      *http.ServeMux
	status   int // o que o provedor falso responde ao teste da chave
	chamadas int
}

func novoAmbiente(t *testing.T, id sessao.Identidade) *ambiente {
	t.Helper()
	a := &ambiente{banco: novoBanco(), status: http.StatusOK}
	prov := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.chamadas++
		if r.URL.Path != "/v1/models" || r.Header.Get("x-api-key") != chaveTela || r.Header.Get("anthropic-version") == "" {
			t.Errorf("teste da chave chegou como %s %s, sem x-api-key ou anthropic-version", r.Method, r.URL.Path)
		}
		w.WriteHeader(a.status)
	}))
	t.Cleanup(prov.Close)
	a.m = &Modulo{fonte: novaFonte(a.banco, novaCifra(t), map[Provedor]string{Anthropic: chaveEnv}),
		testador: provedorHTTP{cliente: prov.Client(), base: map[Provedor]string{Anthropic: prov.URL, OpenAI: prov.URL, MinutoNM: prov.URL}}}
	a.mux = http.NewServeMux()
	for _, r := range a.m.Rotas(validadorFalso{id: id}) {
		a.mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return a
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
			{http.MethodPut, "/v1/plataforma/chaves/anthropic", `{"chave":"` + chaveTela + `"}`},
			{http.MethodDelete, "/v1/plataforma/chaves/anthropic", ""},
		} {
			if resp := a.pedir(t, p.metodo, p.caminho, p.corpo); resp.Code != http.StatusNotFound {
				t.Errorf("%s %s como %s = %d, quero 404", p.metodo, p.caminho, papel, resp.Code)
			}
		}
		if a.chamadas != 0 || a.banco.gravadas != 0 {
			t.Errorf("não-dono chegou ao provedor (%d) ou ao banco (%d)", a.chamadas, a.banco.gravadas)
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
		a.status = c.provedor
		if resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/anthropic", `{"chave":"`+chaveTela+`"}`); resp.Code != c.quero {
			t.Errorf("provedor %d: PUT = %d, quero %d", c.provedor, resp.Code, c.quero)
		}
		if a.banco.gravadas != 0 {
			t.Errorf("provedor %d: gravou a chave", c.provedor)
		}
		if got := a.m.fonte.De(Anthropic).Chave(t.Context()); got != chaveEnv {
			t.Errorf("provedor %d: chave em uso = %q, quero a anterior", c.provedor, got)
		}
	}
}

func TestTrocar_ValeNaHoraEnuncaVaza(t *testing.T) {
	var log bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	a := novoAmbiente(t, dono)
	if got := a.m.fonte.De(Anthropic).Chave(t.Context()); got != chaveEnv { // enche o cache com a do .env
		t.Fatalf("antes do PUT, chave = %q, quero a do .env", got)
	}
	resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/anthropic", `{"chave":"  `+chaveTela+` "}`)
	if resp.Code != http.StatusOK {
		t.Fatalf("PUT = %d (%s), quero 200", resp.Code, resp.Body)
	}
	if got := a.m.fonte.De(Anthropic).Chave(t.Context()); got != chaveTela {
		t.Errorf("depois do PUT, chave = %q, quero a nova sem esperar o cache", got)
	}
	corpo := resp.Body.String()
	for _, quero := range []string{`"origem":"tela"`, `"final":"ABCD"`, `"trocadaPor":"dono@x.com"`, `"estado":"configurada"`} {
		if !strings.Contains(corpo, quero) {
			t.Errorf("resposta %s sem %s", corpo, quero)
		}
	}
	if strings.Contains(string(a.banco.linhas["anthropic"].Cifrada), chaveTela) {
		t.Error("a chave foi gravada em claro")
	}
	lista := a.pedir(t, http.MethodGet, "/v1/plataforma/chaves", "").Body.String()
	removida := a.pedir(t, http.MethodDelete, "/v1/plataforma/chaves/anthropic", "")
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
		if resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/anthropic", corpo); resp.Code != http.StatusBadRequest {
			t.Errorf("corpo %s = %d, quero 400", corpo, resp.Code)
		}
	}
	if resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/meta", `{"chave":"`+chaveTela+`"}`); resp.Code != http.StatusBadRequest {
		t.Errorf("provedor fora da lista = %d, quero 400", resp.Code)
	}
	if a.chamadas != 0 {
		t.Error("corpo inválido chegou ao provedor")
	}
}

func TestTrocar_CorpoChunkedGrandeDa413(t *testing.T) {
	a := novoAmbiente(t, dono)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/v1/plataforma/chaves/anthropic",
		strings.NewReader(`{"chave":"`+strings.Repeat("a", corpoMaxTrocar)+`"}`))
	req.ContentLength = -1 // sem Content-Length, como no chunked: só o MaxBytesReader barra
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "token", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	resp := httptest.NewRecorder()
	a.mux.ServeHTTP(resp, req)
	if resp.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("chunked acima do teto = %d, quero 413", resp.Code)
	}
}

// A chave do MinutoNM é da Anthropic, testada como ela, e não mexe na do agente (spec 019, item 19).
func TestTrocar_ChaveDoMinutoNMSeparada(t *testing.T) {
	a := novoAmbiente(t, dono)
	resp := a.pedir(t, http.MethodPut, "/v1/plataforma/chaves/minutonm", `{"chave":"`+chaveTela+`"}`)
	if resp.Code != http.StatusOK || a.chamadas != 1 {
		t.Fatalf("PUT minutonm = %d com %d testes no provedor, quero 200 e 1", resp.Code, a.chamadas)
	}
	if got := a.m.fonte.De(MinutoNM).Chave(t.Context()); got != chaveTela {
		t.Errorf("chave do MinutoNM = %q, quero a nova", got)
	}
	if got := a.m.fonte.De(Anthropic).Chave(t.Context()); got != chaveEnv {
		t.Errorf("chave do agente = %q, quero a do .env intacta", got)
	}
}
