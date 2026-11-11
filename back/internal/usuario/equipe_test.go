package usuario

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// GET /v1/usuarios: só a equipe ativa do escritório da sessão, por nome (spec 031), com o e-mail do avatar (spec 041).
func TestEquipe_SoDoTenantAtivosPorNome(t *testing.T) {
	pool := testebanco.Pool(t)
	m := New(pool)
	novo := func(sql string, args ...any) pgtype.UUID {
		var id pgtype.UUID
		if err := pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	a := novo(`INSERT INTO tenants (nome) VALUES ('A') RETURNING id`)
	b := novo(`INSERT INTO tenants (nome) VALUES ('B') RETURNING id`)
	usuario := func(tenant pgtype.UUID, nome string, ativo bool) pgtype.UUID {
		return novo(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash, ativo)
			VALUES ($1, uuidv7()::text || '@teste.local', $2, 'atendente', 'x', $3) RETURNING id`, tenant, nome, ativo)
	}
	eu := usuario(a, "Zeca", true)
	// Spec 040-A, critério 5a: o papel gestor existe no banco e sai na lista.
	novo(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Beatriz', 'gestor', 'x') RETURNING id`, a)
	usuario(a, "Saiu", false)
	usuario(b, "Do B", true)

	r := httptest.NewRequestWithContext(sessao.ComIdentidade(t.Context(), sessao.Identidade{TenantID: a, UsuarioID: eu}),
		http.MethodGet, "/v1/usuarios", nil)
	w := httptest.NewRecorder()
	m.equipe(w, r)
	var saida struct {
		Itens []map[string]any `json:"itens"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &saida); err != nil || w.Code != http.StatusOK || len(saida.Itens) != 2 {
		t.Fatalf("equipe = %d %s", w.Code, w.Body)
	}
	if saida.Itens[0]["nome"] != "Beatriz" || saida.Itens[0]["papel"] != "gestor" || saida.Itens[1]["nome"] != "Zeca" ||
		!strings.HasSuffix(fmt.Sprint(saida.Itens[0]["email"]), "@teste.local") {
		t.Errorf("equipe = %v", saida.Itens)
	}
}
