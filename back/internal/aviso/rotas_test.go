package aviso

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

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

type cenario struct {
	t       *testing.T
	pool    *pgxpool.Pool
	h       http.Handler
	tenantA pgtype.UUID
}

func novoCenario(t *testing.T) cenario {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	var a, b, admin, atendente pgtype.UUID
	for _, tenant := range []*pgtype.UUID{&a, &b} {
		if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(tenant); err != nil {
			t.Fatal(err)
		}
	}
	for papel, id := range map[string]*pgtype.UUID{"admin": &admin, "atendente": &atendente} {
		err := pool.QueryRow(ctx, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7() || '@teste.local', 'U', $2, 'x') RETURNING id`, a, papel).Scan(id)
		if err != nil {
			t.Fatal(err)
		}
	}
	s := sessoesFalsas{
		"admin":     {TenantID: a, UsuarioID: admin, Papel: sessao.Admin},
		"atendente": {TenantID: a, UsuarioID: atendente, Papel: sessao.Atendente},
		"de-fora":   {TenantID: b, UsuarioID: admin, Papel: sessao.Admin},
	}
	return cenario{t: t, pool: pool, h: servidor.New(pool, "teste", Rotas(s, pool)...), tenantA: a}
}

func (c cenario) abrir(tipo Tipo, g Gravidade, ref pgtype.UUID) {
	err := Abrir(c.t.Context(), c.pool, Novo{TenantID: c.tenantA, Tipo: tipo, Gravidade: g, Titulo: "Aviso", RefTipo: "x", RefID: ref})
	if err != nil {
		c.t.Fatal(err)
	}
}

func (c cenario) pedir(metodo, caminho, token, corpo string, saida any) int {
	r := httptest.NewRequestWithContext(c.t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	if saida != nil && w.Code == http.StatusOK {
		if err := json.NewDecoder(w.Body).Decode(saida); err != nil {
			c.t.Fatal(err)
		}
	}
	return w.Code
}

type lista struct {
	Itens []Aviso `json:"itens"`
}

func TestAvisos_CriticoAntigoAntesDosInformativosEDestinoPorPapel(t *testing.T) {
	c := novoCenario(t)
	c.abrir(ConexaoCaiu, Critico, pgtype.UUID{})
	for range 60 {
		c.abrir(ConversaAguardando, Informacao, uuidAleatorio(t, c.pool))
	}
	c.abrir(ConexaoCaiu, Critico, pgtype.UUID{}) // repetido: dedup
	var adm, atd lista
	if c.pedir(http.MethodGet, "/v1/avisos", "admin", "", &adm) != http.StatusOK || len(adm.Itens) != 50 {
		t.Fatalf("lista do admin: %d itens", len(adm.Itens))
	}
	if adm.Itens[0].Tipo != ConexaoCaiu || adm.Itens[1].Tipo != ConversaAguardando {
		t.Fatalf("ordem errada: %s, %s", adm.Itens[0].Tipo, adm.Itens[1].Tipo)
	}
	if adm.Itens[0].Destino.Rota != "/conexoes" || !strings.HasPrefix(adm.Itens[1].Destino.Rota, "/caixa?conversa=") {
		t.Fatalf("destino do admin: %+v %+v", adm.Itens[0].Destino, adm.Itens[1].Destino)
	}
	c.pedir(http.MethodGet, "/v1/avisos?limite=200", "atendente", "", &atd)
	if len(atd.Itens) != 61 || !atd.Itens[0].Destino.SemPermissao || atd.Itens[0].Destino.Rota != "" || atd.Itens[1].Destino.SemPermissao {
		t.Fatalf("atendente: %d itens, %+v", len(atd.Itens), atd.Itens[0].Destino)
	}
	var cont struct{ Abertos int }
	if c.pedir(http.MethodGet, "/v1/avisos/contagem", "atendente", "", &cont); cont.Abertos != 61 {
		t.Fatalf("contagem %d", cont.Abertos)
	}
	var fora lista
	if c.pedir(http.MethodGet, "/v1/avisos", "de-fora", "", &fora); len(fora.Itens) != 0 {
		t.Fatal("outro tenant viu avisos")
	}
}

func TestAvisos_ResolverTodosPassaDosCinquenta(t *testing.T) {
	c := novoCenario(t)
	for range 70 {
		c.abrir(ConversaAguardando, Atencao, uuidAleatorio(t, c.pool))
	}
	var fora, res struct{ Resolvidos int }
	if c.pedir(http.MethodPost, "/v1/avisos/resolver-todos", "de-fora", "", &fora); fora.Resolvidos != 0 {
		t.Fatal("outro tenant resolveu avisos")
	}
	if c.pedir(http.MethodPost, "/v1/avisos/resolver-todos", "atendente", "", &res) != http.StatusOK || res.Resolvidos != 70 {
		t.Fatalf("resolvidos %d", res.Resolvidos)
	}
	var l lista
	if c.pedir(http.MethodGet, "/v1/avisos?status=resolvido&limite=200", "admin", "", &l); len(l.Itens) != 70 {
		t.Fatalf("resolvidos listados %d", len(l.Itens))
	}
	if n := testebanco.Eventos(t, c.pool, c.tenantA, string(EventoResolvido)); n != 70 {
		t.Errorf("%s no barramento = %d, quero um por aviso (70)", EventoResolvido, n)
	}
}

func TestAvisos_MudarStatusIsolamentoReaberturaELimites(t *testing.T) {
	c := novoCenario(t)
	ref := uuidAleatorio(t, c.pool)
	c.abrir(ConversaAguardando, Atencao, ref)
	var l lista
	c.pedir(http.MethodGet, "/v1/avisos", "admin", "", &l)
	caminho := "/v1/avisos/" + l.Itens[0].ID
	casos := []struct {
		nome, token, corpo string
		quer               int
	}{
		{"sem sessão", "", `{"status":"resolvido"}`, http.StatusUnauthorized},
		{"outro tenant", "de-fora", `{"status":"resolvido"}`, http.StatusNotFound},
		{"corpo grande", "admin", `{"status":"` + strings.Repeat("a", 2000) + `"}`, http.StatusRequestEntityTooLarge},
		{"status inválido", "admin", `{"status":"apagado"}`, http.StatusBadRequest},
		{"resolve", "atendente", `{"status":"resolvido"}`, http.StatusOK},
	}
	for _, cs := range casos {
		if got := c.pedir(http.MethodPatch, caminho, cs.token, cs.corpo, nil); got != cs.quer {
			t.Fatalf("%s: %d, quer %d", cs.nome, got, cs.quer)
		}
	}
	c.abrir(ConversaAguardando, Atencao, ref)
	if got := c.pedir(http.MethodPatch, caminho, "admin", `{"status":"aberto"}`, nil); got != http.StatusConflict {
		t.Fatalf("reabrir com igual aberto: %d", got)
	}
	if err := Resolver(t.Context(), c.pool, c.tenantA, ConversaAguardando, ref); err != nil {
		t.Fatal(err)
	}
	var a Aviso
	if c.pedir(http.MethodPatch, caminho, "admin", `{"status":"aberto"}`, &a) != http.StatusOK || a.Status != "aberto" || a.ResolvidoEm != nil {
		t.Fatalf("reabrir: %+v", a)
	}
	if n := testebanco.Eventos(t, c.pool, c.tenantA, string(EventoResolvido)); n != 2 { // à mão e sozinho; reabrir não publica
		t.Errorf("%s no barramento = %d, quero 2", EventoResolvido, n)
	}
	if c.pedir(http.MethodGet, "/v1/avisos/contagem", "", "", nil) != http.StatusUnauthorized {
		t.Fatal("contagem sem sessão")
	}
}

func TestAbrir_RecusaTipoForaDaLista(t *testing.T) {
	err := Abrir(t.Context(), nil, Novo{Tipo: "orcamento_ia", Gravidade: Critico})
	if !errors.Is(err, ErrTipoInvalido) {
		t.Fatalf("erro %v", err)
	}
}

func uuidAleatorio(t *testing.T, pool *pgxpool.Pool) (id pgtype.UUID) {
	if err := pool.QueryRow(t.Context(), `SELECT uuidv7()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
