package usuario_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// postar manda JSON com o cookie (nil = sem sessão).
func postar(t *testing.T, h http.Handler, caminho string, c *http.Cookie, corpo any) *httptest.ResponseRecorder {
	t.Helper()
	bruto, err := json.Marshal(corpo)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, caminho, bytes.NewReader(bruto))
	if c != nil {
		req.AddCookie(c)
	}
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	return resp
}

type convite struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Papel string `json:"papel"`
	Link  string `json:"link"`
}

func convidar(t *testing.T, h http.Handler, c *http.Cookie, email, papel string) (int, convite) {
	t.Helper()
	resp := postar(t, h, "/v1/convites", c, map[string]string{"nome": "Bia", "email": email, "papel": papel})
	var cv convite
	if resp.Code < 300 {
		if err := json.Unmarshal(resp.Body.Bytes(), &cv); err != nil {
			t.Fatal(err)
		}
	}
	return resp.Code, cv
}

func aceitar(t *testing.T, h http.Handler, link, s string) *httptest.ResponseRecorder {
	t.Helper()
	return postar(t, h, "/v1/convites/aceitar", nil, map[string]string{"token": strings.TrimPrefix(link, "/convite#"), "senha": s})
}

// adminLogado cria um escritório e devolve a sessão do admin e o tenant.
func adminLogado(t *testing.T, pool *pgxpool.Pool, h http.Handler, nome string) (*http.Cookie, pgtype.UUID) {
	t.Helper()
	email, tenantID := novoAdmin(t, pool, nome)
	return cookieDe(t, entrar(t, h, email, senha)), tenantID
}

// Spec 040-B, itens 8 e 9: o link cria a conta no escritório e com o papel do convite, abre a sessão e só vale uma vez.
func TestConvite_AceiteCriaContaNoTenantEUsoUnico(t *testing.T) {
	pool, h := montar(t)
	cookieA, tenantA := adminLogado(t, pool, h, "A")
	adminLogado(t, pool, h, "B")
	email := "convidada-" + tenantA.String() + "@exemplo.invalid"

	codigo, cv := convidar(t, h, cookieA, email, "gestor")
	if codigo != http.StatusCreated || !strings.HasPrefix(cv.Link, "/convite#") || cv.Papel != "gestor" {
		t.Fatalf("convidar = %d %+v", codigo, cv)
	}
	var gravado []byte
	if err := pool.QueryRow(t.Context(), "SELECT token_hash FROM convites WHERE id = $1", cv.ID).Scan(&gravado); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gravado, sessao.HashToken(strings.TrimPrefix(cv.Link, "/convite#"))) {
		t.Error("o banco precisa guardar só o SHA-256 do token")
	}

	resp := aceitar(t, h, cv.Link, "senha-nova-123")
	var eu struct {
		Email      string `json:"email"`
		Papel      string `json:"papel"`
		Escritorio struct {
			ID string `json:"id"`
		} `json:"escritorio"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &eu); err != nil || resp.Code != http.StatusOK {
		t.Fatalf("aceitar = %d %s", resp.Code, resp.Body)
	}
	if eu.Escritorio.ID != tenantA.String() || eu.Papel != "gestor" || eu.Email != email {
		t.Errorf("conta nova = %+v, quero gestor no escritório A", eu)
	}
	if c := cookieDe(t, resp); pedir(t, h, http.MethodGet, "/v1/eu", c).Code != http.StatusOK {
		t.Error("a sessão aberta no aceite precisa valer")
	}
	if entrar(t, h, email, "senha-nova-123").Code != http.StatusOK {
		t.Error("a senha criada no aceite precisa servir no login")
	}
	if r := aceitar(t, h, cv.Link, "outra-senha-123"); r.Code != http.StatusGone {
		t.Errorf("link usado = %d, quero 410", r.Code)
	}
}

// Spec 040-B, item 9: vencido e desconhecido dão o mesmo 410; senha fraca não gasta o convite.
func TestConvite_VencidoDesconhecidoESenhaFraca(t *testing.T) {
	pool, h := montar(t)
	cookie, tenant := adminLogado(t, pool, h, "A")
	_, cv := convidar(t, h, cookie, "vence-"+tenant.String()+"@exemplo.invalid", "")
	if cv.Papel != "atendente" {
		t.Errorf("papel padrão = %q, quero atendente", cv.Papel)
	}
	if r := aceitar(t, h, cv.Link, "curta"); r.Code != http.StatusUnprocessableEntity {
		t.Errorf("senha fraca = %d, quero 422", r.Code)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE convites SET expira_em = now() - interval '1 second' WHERE id = $1", cv.ID); err != nil {
		t.Fatal(err)
	}
	vencido := aceitar(t, h, cv.Link, "senha-nova-123")
	desconhecido := aceitar(t, h, "/convite#nao-existe", "senha-nova-123")
	if vencido.Code != http.StatusGone || desconhecido.Code != http.StatusGone || vencido.Body.String() != desconhecido.Body.String() {
		t.Errorf("vencido = %d %s; desconhecido = %d %s; quero o mesmo 410", vencido.Code, vencido.Body, desconhecido.Code, desconhecido.Body)
	}
	// Vencido sem uso não prende o e-mail: o admin convida de novo e recebe link novo.
	if codigo, novo := convidar(t, h, cookie, cv.Email, ""); codigo != http.StatusCreated || novo.Link == "" {
		t.Errorf("convidar depois de vencer = %d %+v, quero 201 com link", codigo, novo)
	}
}

// Spec 040-B, itens 10, 14 e 16: repetição sem link, e-mail com conta 409, só admin convida.
func TestConvite_RepeticaoContaExistenteEPapel(t *testing.T) {
	pool, h := montar(t)
	cookie, tenant := adminLogado(t, pool, h, "A")
	email := "repete-" + tenant.String() + "@exemplo.invalid"
	_, primeiro := convidar(t, h, cookie, email, "")
	codigo, segundo := convidar(t, h, cookie, strings.ToUpper(email), "")
	if codigo != http.StatusOK || segundo.ID != primeiro.ID || segundo.Link != "" {
		t.Errorf("repetição = %d %+v, quero 200 com o mesmo id e sem link", codigo, segundo)
	}
	adminEmail, _ := novoAdmin(t, pool, "B")
	if codigo, _ := convidar(t, h, cookie, adminEmail, ""); codigo != http.StatusConflict {
		t.Errorf("e-mail com conta = %d, quero 409", codigo)
	}
	if codigo, _ := convidar(t, h, cookie, "sem-arroba", ""); codigo != http.StatusUnprocessableEntity {
		t.Errorf("e-mail sem @ = %d, quero 422", codigo)
	}
	for _, papel := range []sessao.Papel{sessao.Atendente, sessao.Gestor} {
		e := string(papel) + "-" + tenant.String() + "@exemplo.invalid"
		if err := usuario.Criar(t.Context(), pool, tenant, usuario.Novo{Email: e, Nome: "X", Papel: papel, Senha: senha}); err != nil {
			t.Fatal(err)
		}
		if codigo, _ := convidar(t, h, cookieDe(t, entrar(t, h, e, senha)), "x-"+e, ""); codigo != http.StatusForbidden {
			t.Errorf("%s convidando = %d, quero 403", papel, codigo)
		}
	}
	if codigo, _ := convidar(t, h, nil, "y-"+email, ""); codigo != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", codigo)
	}
}

// Spec 040-B, item 11 e tenant: o convite vivo de A não aparece na equipe de ninguém, e a de B não vê a conta nova de A.
func TestConvite_EquipeSoDepoisDoAceiteENoTenantCerto(t *testing.T) {
	pool, h := montar(t)
	cookieA, tenantA := adminLogado(t, pool, h, "A")
	cookieB, _ := adminLogado(t, pool, h, "B")
	_, cv := convidar(t, h, cookieA, "equipe-"+tenantA.String()+"@exemplo.invalid", "")
	conta := func(c *http.Cookie) int {
		var saida struct {
			Itens []any `json:"itens"`
		}
		_ = json.Unmarshal(pedir(t, h, http.MethodGet, "/v1/usuarios", c).Body.Bytes(), &saida)
		return len(saida.Itens)
	}
	if conta(cookieA) != 1 {
		t.Error("convite sem aceite não entra na equipe")
	}
	aceitar(t, h, cv.Link, "senha-nova-123")
	if conta(cookieA) != 2 || conta(cookieB) != 1 {
		t.Errorf("equipe A = %d (quero 2), B = %d (quero 1)", conta(cookieA), conta(cookieB))
	}
}
