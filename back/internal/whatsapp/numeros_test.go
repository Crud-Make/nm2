package whatsapp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// numerosDeTeste cria um escritório com números: exibido vazio ou sem token não está conectado.
func numerosDeTeste(t *testing.T, pool *pgxpool.Pool, numeros ...struct{ exibido, token string }) pgtype.UUID {
	t.Helper()
	var tenant pgtype.UUID
	if err := pool.QueryRow(t.Context(), "INSERT INTO tenants (nome) VALUES ('Números') RETURNING id").Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	for i, n := range numeros {
		p := aleatorio(t)
		_, err := pool.Exec(t.Context(), `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash,
			verify_token_hash, numero_exibido, token_cifrado, criado_em)
			VALUES ($1, 'waba', $2::text, sha256($2::text::bytea), sha256($2::text::bytea), nullif($3, ''),
			        nullif($4, '')::bytea, now() - make_interval(mins => $5))`, tenant, p, n.exibido, n.token, len(numeros)-i)
		if err != nil {
			t.Fatal(err)
		}
	}
	return tenant
}

func pedirNumeros(t *testing.T, e *Envio, sessoes sessoesFalsas, token string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	for _, r := range e.Rotas(sessoes) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/whatsapp/numeros", nil)
	if token != "" {
		req.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	resp := httptest.NewRecorder()
	mux.ServeHTTP(resp, req)
	return resp
}

// Spec 012, item 14: a lista traz só os números conectados do escritório da sessão, do mais antigo ao mais novo.
func TestNumeros_SoOsConectadosDoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	type n = struct{ exibido, token string }
	a := numerosDeTeste(t, pool, n{"+55 11 1111-1111", "x"}, n{"+55 11 2222-2222", ""}, n{"", "x"}, n{"+55 11 3333-3333", "x"})
	b := numerosDeTeste(t, pool, n{"+55 21 9999-9999", "x"})
	e := NovoEnvio(pool, nil, http.DefaultClient, "https://meta.invalid")
	sessoes := sessoesFalsas{"de-a": {TenantID: a, Papel: sessao.Atendente}, "de-b": {TenantID: b, Papel: sessao.Atendente}}
	resp := pedirNumeros(t, e, sessoes, "de-a")
	if resp.Code != http.StatusOK {
		t.Fatalf("GET números = %d, quero 200: %s", resp.Code, resp.Body)
	}
	var corpo struct {
		Itens []Numero `json:"itens"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&corpo); err != nil {
		t.Fatal(err)
	}
	var exibidos []string
	for _, item := range corpo.Itens {
		if item.ID == "" {
			t.Errorf("número sem id: %+v", item)
		}
		exibidos = append(exibidos, item.NumeroExibido)
	}
	if quero := []string{"+55 11 1111-1111", "+55 11 3333-3333"}; !slices.Equal(exibidos, quero) {
		t.Errorf("números de A = %v, quero %v (sem os desconectados e sem os de B)", exibidos, quero)
	}
}

func TestNumeros_VazioViraListaVazia(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := numerosDeTeste(t, pool)
	e := NovoEnvio(pool, nil, http.DefaultClient, "https://meta.invalid")
	resp := pedirNumeros(t, e, sessoesFalsas{"s": {TenantID: tenant, Papel: sessao.Atendente}}, "s")
	if resp.Code != http.StatusOK || resp.Body.String() != "{\"itens\":[]}\n" {
		t.Errorf("sem número = %d %q, quero 200 com itens []", resp.Code, resp.Body)
	}
}

func TestNumeros_SemSessao401(t *testing.T) {
	e := NovoEnvio(nil, nil, http.DefaultClient, "https://meta.invalid")
	if resp := pedirNumeros(t, e, sessoesFalsas{}, ""); resp.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", resp.Code)
	}
	if resp := pedirNumeros(t, e, sessoesFalsas{}, "inventado"); resp.Code != http.StatusUnauthorized {
		t.Errorf("sessão inválida = %d, quero 401", resp.Code)
	}
}
