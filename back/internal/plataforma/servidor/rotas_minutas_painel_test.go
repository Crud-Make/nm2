package servidor

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Painel do MinutoNM (spec 056-G): sem {id}, o tenant vem só da sessão; pedir o advogado do B não traz o uso dele, e o
// caminho literal não cai no /v1/minutas/{id}.
func TestPainelMinutasNaoMostraOutroTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	var usuarioB string
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@b.com', 'B', 'admin', 'h' FROM tn RETURNING tenant_id, id),
		ct AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5500000000000', 'B' FROM tn
			RETURNING tenant_id, id),
		mi AS (INSERT INTO minutas (tenant_id, contato_id, titulo, estado, chave_idempotencia, custo_centavos, criada_por)
			SELECT ct.tenant_id, ct.id, 'Peça do B', 'falhou', uuidv7(), 999, us.id FROM ct, us)
		SELECT id::text FROM us`).Scan(&usuarioB)
	if err != nil {
		t.Fatal(err)
	}
	h := New(pool, "dev", rotasDosModulos(t, pool)...)
	doA := criarLogado(t, pool, h, sessao.Admin)
	for _, caminho := range []string{"/v1/minutas/painel", "/v1/minutas/painel?advogadoId=" + usuarioB} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, caminho, nil)
		req.AddCookie(doA.cookie)
		resp := httptest.NewRecorder()
		h.ServeHTTP(resp, req)
		var painel struct {
			PlanoReferencia int `json:"planoReferencia"`
			Total           struct {
				CustoCentavos float64 `json:"custoCentavos"`
			} `json:"total"`
			Advogados []json.RawMessage `json:"advogados"`
		}
		if err := json.Unmarshal(resp.Body.Bytes(), &painel); resp.Code != http.StatusOK || err != nil {
			t.Fatalf("%s = %d %s", caminho, resp.Code, resp.Body)
		}
		if painel.PlanoReferencia != 100 || len(painel.Advogados) != 0 || painel.Total.CustoCentavos != 0 {
			t.Errorf("%s: o uso do B apareceu no painel do A: %s", caminho, resp.Body)
		}
	}
}
