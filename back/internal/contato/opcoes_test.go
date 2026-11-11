package contato

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 038, critério 9: até 500 contatos do tenant, por nome, sem os sem nome; sem sessão é 401.
func TestOpcoes_LimiteOrdemETenant(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a, b := tenantDeTeste(t, pool), tenantDeTeste(t, pool)
	_, err := pool.Exec(ctx, `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		SELECT $1, 'whatsapp', uuidv7()::text, 'Cliente ' || lpad(n::text, 3, '0') FROM generate_series(1, 501) n`, a)
	if err != nil {
		t.Fatal(err)
	}
	contatoDeTeste(t, pool, a, "")
	contatoDeTeste(t, pool, a, "Aaa Primeiro")
	contatoDeTeste(t, pool, b, "Aa De Fora")

	s := sessoesFalsas{"a": {TenantID: a, UsuarioID: pgtype.UUID{Valid: true}, Papel: sessao.Atendente}}
	h := servidor.New(pool, "teste", Rotas(s, pool)...)
	get := func(token string) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/contatos/opcoes", nil)
		if token != "" {
			r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := get(""); w.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d, quero 401", w.Code)
	}
	w := get("a")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var corpo struct {
		Itens []opcaoJSON `json:"itens"`
	}
	if err := json.NewDecoder(w.Body).Decode(&corpo); err != nil {
		t.Fatal(err)
	}
	if len(corpo.Itens) != 500 {
		t.Fatalf("itens = %d, quero 500", len(corpo.Itens))
	}
	if corpo.Itens[0].Nome != "Aaa Primeiro" || corpo.Itens[499].Nome != fmt.Sprintf("Cliente %03d", 499) {
		t.Fatalf("ordem errada: %q ... %q", corpo.Itens[0].Nome, corpo.Itens[499].Nome)
	}
	for _, o := range corpo.Itens {
		if o.Nome == "" || o.Nome == "Aa De Fora" {
			t.Fatalf("item que não devia vir: %q", o.Nome)
		}
	}
}
