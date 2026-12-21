package servidor

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Canal do Claude (spec 095, decisão 034): sem embedding no gate. As rotas da máquina (x-auth chave-canal) cobram
// chave errada e revogada (401) e a rajada por chave (429); a chave de outro tenant no admin dá 404.
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		base, err := conhecimento.New(b.pool, nil, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return base.RotasCanal(b.usuarios.Validador())
	})
	fabricas["/v1/conhecimento/canal/chaves/{id}"] = chaveCanalDoB
}

func chaveCanalDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	id, _ := gravarChaveCanal(t, pool, "nmcc_do-b-"+rand.Text())
	return id
}

// gravarChaveCanal cria escritório, admin e a chave com o segredo dado; devolve o id e o segredo.
func gravarChaveCanal(t *testing.T, pool *pgxpool.Pool, segredo string) (string, string) {
	t.Helper()
	hash := sha256.Sum256([]byte(segredo))
	var id string
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate canal') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@canal.com', 'Admin', 'admin', 'h' FROM tn RETURNING tenant_id, id)
		INSERT INTO tokens_canal_conhecimento (tenant_id, nome, hash, criado_por)
		SELECT tenant_id, 'gate', $1, id FROM us RETURNING id::text`, hash[:]).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id, segredo
}

func pedirComChave(t *testing.T, h http.Handler, op operacao, segredo string, corpo []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), op.Metodo, parametroDeCaminho.ReplaceAllString(op.Caminho, "xyz"), bytes.NewReader(corpo))
	req.Header.Set("Authorization", "Bearer "+segredo)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	return resp
}

// conferirChaveCanalMorta prova que a chave errada e a revogada dão 401 (a ausente está no TestSecurityGate).
func conferirChaveCanalMorta(t *testing.T, pool *pgxpool.Pool, h http.Handler, op operacao) {
	t.Helper()
	if resp := pedirComChave(t, h, op, "nmcc_errada", nil); resp.Code != http.StatusUnauthorized {
		t.Errorf("chave errada = %d, quero 401", resp.Code)
	}
	id, segredo := gravarChaveCanal(t, pool, "nmcc_revogada-"+rand.Text())
	if _, err := pool.Exec(t.Context(), "UPDATE tokens_canal_conhecimento SET revogado_em = now() WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if resp := pedirComChave(t, h, op, segredo, nil); resp.Code != http.StatusUnauthorized {
		t.Errorf("chave revogada = %d, quero 401", resp.Code)
	}
}

// conferirRajadaCanal manda 31 pedidos com a mesma chave válida: o último dá 429 com Retry-After.
func conferirRajadaCanal(t *testing.T, pool *pgxpool.Pool, h http.Handler, op operacao, maximo int) {
	t.Helper()
	_, segredo := gravarChaveCanal(t, pool, "nmcc_rajada-"+rand.Text())
	var resp *httptest.ResponseRecorder
	for range maximo + 1 {
		resp = pedirComChave(t, h, op, segredo, op.exemplo(t))
	}
	if resp.Code != http.StatusTooManyRequests || resp.Header().Get("Retry-After") == "" {
		t.Errorf("pedido %d da rajada da chave = %d, quero 429 com Retry-After", maximo+1, resp.Code)
	}
}
