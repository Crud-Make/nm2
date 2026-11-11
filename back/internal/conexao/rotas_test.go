package conexao

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/agenda"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/instagram"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo"
	"github.com/Crud-Make/nm2/back/internal/whatsapp"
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

// metaFalsa é a Graph API: o prefixo do token decide a resposta. "ok" é da conta, "outra" é de outra conta,
// "fora" derruba a Meta, "ruim" é recusado e "venceu" recusa o envio com o erro 190.
func metaFalsa(t *testing.T, phone, ig string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(token, "fora"):
			w.WriteHeader(http.StatusInternalServerError)
		case strings.HasPrefix(token, "ruim"):
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":190}}`))
		case strings.HasPrefix(token, "venceu") && strings.HasSuffix(r.URL.Path, "/messages"):
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":190}}`))
		case strings.HasSuffix(r.URL.Path, "/messages"):
			_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.1"}]}`))
		case strings.HasSuffix(r.URL.Path, "/me"):
			conta := ig
			if strings.HasPrefix(token, "outra") {
				conta = "999"
			}
			_, _ = w.Write([]byte(`{"user_id":"` + conta + `"}`))
		default:
			conta := phone
			if strings.HasPrefix(token, "outra") {
				conta = "999"
			}
			_, _ = w.Write([]byte(`{"id":"` + conta + `"}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

type agendaFalsa struct{ estado agenda.Estado }

func (a agendaFalsa) VerAgenda(context.Context, pgtype.UUID) (agenda.Estado, error) {
	return a.estado, nil
}

// loginFalso entrega o código e só termina o login quando o teste manda em terminar.
type loginFalso struct{ terminar chan struct{} }

func (l loginFalso) IniciarLogin(context.Context) (microsoft.Codigo, error) {
	return microsoft.Codigo{CodigoUsuario: "ABC123", Link: "https://microsoft.invalid/devicelogin"}, nil
}

func (l loginFalso) EsperarLogin(ctx context.Context, _ microsoft.Codigo) (microsoft.Token, string, error) {
	select {
	case <-l.terminar:
		return microsoft.Token{Acesso: "a", Renovacao: "r", ExpiraEm: time.Now().Add(time.Hour)}, "caixa@escritorio.test", nil
	case <-ctx.Done():
		return microsoft.Token{}, "", ctx.Err()
	}
}

type escritorio struct{ tenant, admin pgtype.UUID }

func novoEscritorio(t *testing.T, pool *pgxpool.Pool, phone, ig string) escritorio {
	t.Helper()
	var e escritorio
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, 'admin-' || uuidv7() || '@teste.local', 'Ana', 'admin', 'x' FROM t RETURNING id),
		w AS (INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
			SELECT id, 'waba-' || uuidv7(), $1, sha256(uuidv7()::text::bytea), sha256(uuidv7()::text::bytea) FROM t WHERE $1 <> ''),
		i AS (INSERT INTO canais_instagram (tenant_id, ig_conta_id) SELECT id, $2 FROM t WHERE $2 <> '')
		SELECT t.id, u.id FROM t, u`, phone, ig).Scan(&e.tenant, &e.admin)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

type conexoesDeTeste struct {
	h        http.Handler
	pool     *pgxpool.Pool
	m        *Modulo
	wa       *whatsapp.Envio
	a, outro escritorio
	phone    string
	ig       string
	terminar chan struct{}
}

func novas(t *testing.T) conexoesDeTeste {
	t.Helper()
	pool := testebanco.Pool(t)
	c, err := cifra.New(base64.StdEncoding.EncodeToString([]byte("chave-de-teste-com-32-bytes-ok!!")))
	if err != nil {
		t.Fatal(err)
	}
	x := conexoesDeTeste{pool: pool, terminar: make(chan struct{}), phone: "55" + sufixo(t, pool), ig: "17" + sufixo(t, pool)}
	graph := metaFalsa(t, x.phone, x.ig)
	x.wa = whatsapp.NovoEnvio(pool, c, graph.Client(), graph.URL)
	x.m = New(Dependencias{
		WhatsApp:  x.wa,
		Instagram: instagram.NovoEnvio(pool, c, graph.Client(), graph.URL),
		Conversas: conversa.New(pool, nil), Email: processo.New(pool, c, nil),
		Agenda: agendaFalsa{agenda.Estado{Status: "conectada", CalendarioNome: "Principal"}},
		Login:  loginFalso{terminar: x.terminar},
	})
	x.a, x.outro = novoEscritorio(t, pool, x.phone, x.ig), novoEscritorio(t, pool, "", "")
	s := sessoesFalsas{
		"admin":     {SessaoID: novaChave(t, pool), TenantID: x.a.tenant, UsuarioID: x.a.admin, Papel: sessao.Admin},
		"atendente": {SessaoID: novaChave(t, pool), TenantID: x.a.tenant, UsuarioID: x.a.admin, Papel: sessao.Atendente},
		"outro":     {SessaoID: novaChave(t, pool), TenantID: x.outro.tenant, UsuarioID: x.outro.admin, Papel: sessao.Admin},
	}
	x.h = servidor.New(pool, "teste", x.m.Rotas(s)...)
	return x
}

func sufixo(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var s string
	if err := pool.QueryRow(t.Context(), "SELECT substr(md5(uuidv7()::text), 1, 8)").Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func novaChave(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var u pgtype.UUID
	if err := pool.QueryRow(t.Context(), "SELECT uuidv7()").Scan(&u); err != nil {
		t.Fatal(err)
	}
	return u
}

func (x conexoesDeTeste) pedir(t *testing.T, token, metodo, caminho, corpo string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	x.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func (x conexoesDeTeste) cartao(t *testing.T, token, tipo string) map[string]any {
	t.Helper()
	codigo, saida := x.pedir(t, token, http.MethodGet, "/v1/conexoes", "")
	if codigo != http.StatusOK {
		t.Fatalf("GET /v1/conexoes = %d", codigo)
	}
	for _, it := range saida["itens"].([]any) {
		if c := it.(map[string]any); c["tipo"] == tipo {
			return c
		}
	}
	t.Fatalf("sem cartão %s", tipo)
	return nil
}

func corpoToken(prefixo string) string {
	return `{"token":"` + prefixo + `-token-da-meta-com-mais-de-vinte"}`
}

func TestConexoes_SemSessaoOuSemPapel(t *testing.T) {
	x := novas(t)
	for _, rota := range []struct{ metodo, caminho string }{
		{"GET", "/v1/conexoes"}, {"PUT", "/v1/conexoes/whatsapp/token"}, {"PUT", "/v1/conexoes/instagram/token"},
		{"POST", "/v1/conexoes/outlook"}, {"GET", "/v1/conexoes/outlook"},
	} {
		if codigo, _ := x.pedir(t, "", rota.metodo, rota.caminho, corpoToken("ok")); codigo != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", rota.metodo, rota.caminho, codigo)
		}
	}
	if codigo, _ := x.pedir(t, "atendente", "GET", "/v1/conexoes", ""); codigo != http.StatusOK {
		t.Errorf("atendente listando = %d, quero 200", codigo)
	}
	for _, rota := range []struct{ metodo, caminho string }{
		{"PUT", "/v1/conexoes/whatsapp/token"}, {"PUT", "/v1/conexoes/instagram/token"},
		{"POST", "/v1/conexoes/outlook"}, {"GET", "/v1/conexoes/outlook"},
	} {
		if codigo, _ := x.pedir(t, "atendente", rota.metodo, rota.caminho, corpoToken("ok")); codigo != http.StatusForbidden {
			t.Errorf("atendente em %s %s = %d, quero 403", rota.metodo, rota.caminho, codigo)
		}
	}
}

func TestConexoes_TrocarTokenGravaCifradoSemVazarNoLog(t *testing.T) {
	x := novas(t)
	var log bytes.Buffer
	antigo := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(antigo) })

	if c := x.cartao(t, "admin", "whatsapp"); c["situacao"] != "nao_conectado" {
		t.Fatalf("antes do token = %v, quero nao_conectado", c["situacao"])
	}
	codigo, saida := x.pedir(t, "admin", "PUT", "/v1/conexoes/whatsapp/token", corpoToken("ok"))
	if codigo != http.StatusOK || saida["situacao"] != "conectado" || saida["conta"] != x.phone {
		t.Fatalf("PUT = %d %v, quero 200 conectado com o número", codigo, saida)
	}
	var cifrado []byte
	var gravadoEm *time.Time
	err := x.pool.QueryRow(t.Context(), `SELECT token_cifrado, token_gravado_em FROM canais_whatsapp WHERE tenant_id = $1`, x.a.tenant).Scan(&cifrado, &gravadoEm)
	if err != nil || len(cifrado) == 0 || gravadoEm == nil || bytes.Contains(cifrado, []byte("ok-token")) {
		t.Errorf("banco: cifrado=%d gravadoEm=%v err=%v, quero token cifrado e data", len(cifrado), gravadoEm, err)
	}
	if !strings.Contains(log.String(), "conexao.trocada.v1") {
		t.Errorf("faltou o evento conexao.trocada.v1 no log")
	}
	if strings.Contains(log.String(), "ok-token-da-meta") {
		t.Errorf("o token apareceu no log: %s", log.String())
	}
}

func TestConexoes_TokenRecusadoNaoGrava(t *testing.T) {
	x := novas(t)
	casos := map[string]int{"outra": 422, "ruim": 422, "fora": 503}
	for prefixo, quero := range casos {
		for _, canal := range []string{"whatsapp", "instagram"} {
			codigo, _ := x.pedir(t, "admin", "PUT", "/v1/conexoes/"+canal+"/token", corpoToken(prefixo))
			if codigo != quero {
				t.Errorf("%s com token %q = %d, quero %d", canal, prefixo, codigo, quero)
			}
		}
	}
	var n int
	err := x.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM canais_whatsapp WHERE tenant_id = $1 AND token_cifrado IS NOT NULL)
		+ (SELECT count(*) FROM canais_instagram WHERE tenant_id = $1 AND token_cifrado IS NOT NULL)`, x.a.tenant).Scan(&n)
	if err != nil || n != 0 {
		t.Errorf("tokens gravados após recusa = %d (%v), quero 0", n, err)
	}
}

func TestConexoes_EntradaInvalida(t *testing.T) {
	x := novas(t)
	if codigo, _ := x.pedir(t, "admin", "PUT", "/v1/conexoes/whatsapp/token", `{"token":"curto"}`); codigo != 400 {
		t.Errorf("token curto = %d, quero 400", codigo)
	}
	grande := `{"token":"` + strings.Repeat("a", 5000) + `"}`
	if codigo, _ := x.pedir(t, "admin", "PUT", "/v1/conexoes/whatsapp/token", grande); codigo != 413 {
		t.Errorf("corpo grande = %d, quero 413", codigo)
	}
}

func TestConexoes_OutroEscritorioNaoVeNemMuda(t *testing.T) {
	x := novas(t)
	if codigo, _ := x.pedir(t, "admin", "PUT", "/v1/conexoes/whatsapp/token", corpoToken("ok")); codigo != 200 {
		t.Fatalf("PUT do dono = %d", codigo)
	}
	for _, canal := range []string{"whatsapp", "instagram"} {
		if codigo, _ := x.pedir(t, "outro", "PUT", "/v1/conexoes/"+canal+"/token", corpoToken("ok")); codigo != http.StatusNotFound {
			t.Errorf("outro escritório trocando %s = %d, quero 404", canal, codigo)
		}
	}
	for _, tipo := range []string{"whatsapp", "instagram"} {
		if c := x.cartao(t, "outro", tipo); c["situacao"] != "nao_conectado" || c["conta"] != nil {
			t.Errorf("cartão %s do outro escritório = %v, quero nao_conectado sem conta", tipo, c)
		}
	}
}

func TestConexoes_CaiuComErro190EVoltaComTokenNovo(t *testing.T) {
	x := novas(t)
	if codigo, _ := x.pedir(t, "admin", "PUT", "/v1/conexoes/whatsapp/token", corpoToken("venceu")); codigo != 200 {
		t.Fatalf("PUT = %d", codigo)
	}
	_, err := x.wa.Enviar(t.Context(), x.a.tenant, conversa.Envio{Para: "5511999990000", Texto: "oi"})
	if !strings.Contains(err.Error(), "190") {
		t.Fatalf("envio = %v, quero a recusa 190", err)
	}
	if c := x.cartao(t, "atendente", "whatsapp"); c["situacao"] != "caiu" {
		t.Errorf("após 190 = %v, quero caiu", c["situacao"])
	}
	x.pedir(t, "admin", "PUT", "/v1/conexoes/whatsapp/token", corpoToken("ok"))
	if c := x.cartao(t, "atendente", "whatsapp"); c["situacao"] != "conectado" {
		t.Errorf("após token novo = %v, quero conectado", c["situacao"])
	}
}

func TestConexoes_InstagramVenceEm60DiasComAlertaEm7(t *testing.T) {
	x := novas(t)
	if codigo, _ := x.pedir(t, "admin", "PUT", "/v1/conexoes/instagram/token", corpoToken("ok")); codigo != 200 {
		t.Fatalf("PUT = %d", codigo)
	}
	c := x.cartao(t, "admin", "instagram")
	if c["situacao"] != "conectado" || c["venceEm"] == nil {
		t.Fatalf("recém-gravado = %v, quero conectado com venceEm", c)
	}
	_, err := x.pool.Exec(t.Context(), `UPDATE canais_instagram SET token_gravado_em = now() - interval '54 days' WHERE tenant_id = $1`, x.a.tenant)
	if err != nil {
		t.Fatal(err)
	}
	if c := x.cartao(t, "admin", "instagram"); c["situacao"] != "vence_logo" {
		t.Errorf("com 6 dias para vencer = %v, quero vence_logo", c["situacao"])
	}
}

func TestConexoes_OutlookPelaTela(t *testing.T) {
	x := novas(t)
	codigo, saida := x.pedir(t, "admin", "POST", "/v1/conexoes/outlook", "")
	if codigo != 200 || saida["situacao"] != "aguardando" || saida["codigo"] != "ABC123" || saida["link"] == "" {
		t.Fatalf("POST = %d %v, quero aguardando com código e link", codigo, saida)
	}
	if _, s := x.pedir(t, "outro", "GET", "/v1/conexoes/outlook", ""); s["situacao"] != "vencido" {
		t.Errorf("outro escritório vendo o login = %v, quero vencido (não é dele)", s["situacao"])
	}
	close(x.terminar)
	var s map[string]any
	for range 100 {
		if _, s = x.pedir(t, "admin", "GET", "/v1/conexoes/outlook", ""); s["situacao"] == "conectado" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if s["situacao"] != "conectado" || s["email"] != "caixa@escritorio.test" {
		t.Fatalf("GET depois do login = %v, quero conectado", s)
	}
	if c := x.cartao(t, "atendente", "outlook"); c["situacao"] != "conectado" || c["conta"] != "caixa@escritorio.test" {
		t.Errorf("cartão do Outlook = %v", c)
	}
}

func TestConexoes_OutlookSemMicrosoftDa503(t *testing.T) {
	x := novas(t)
	x.m.login = nil
	if codigo, _ := x.pedir(t, "admin", "POST", "/v1/conexoes/outlook", ""); codigo != http.StatusServiceUnavailable {
		t.Errorf("sem MICROSOFT_CLIENT_ID = %d, quero 503", codigo)
	}
}
