package agente

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type validadorFixo struct{ id sessao.Identidade }

func (v validadorFixo) Validar(context.Context, []byte) (sessao.Identidade, error) { return v.id, nil }

// Spec 092: admin suspende (a rodada pula o tenant), retomar sem motivo é 400, com motivo grava quem e por quê;
// atendente recebe 403, sem sessão 401, e a suspensão de um tenant não pega o outro.
func TestCacoEmergencia_SuspenderERetomar(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	var tenant, outro, admin pgtype.UUID
	for _, p := range []*pgtype.UUID{&tenant, &outro} {
		if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('t') RETURNING id`).Scan(p); err != nil {
			t.Fatal(err)
		}
	}
	admin.Valid, admin.Bytes[0] = true, 9
	pedir := func(papel sessao.Papel, caminho, corpo string, cookie bool) int {
		mux := http.NewServeMux()
		for _, r := range RotasCacoEmergencia(validadorFixo{sessao.Identidade{TenantID: tenant, UsuarioID: admin, Papel: papel}}, pool) {
			mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
		}
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, caminho, strings.NewReader(corpo))
		req.Header.Set("Content-Type", "application/json")
		if cookie {
			req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "token", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w.Code
	}
	ligados := func() map[pgtype.UUID]bool { return tenantsLigados(t, pool) }

	for _, p := range []struct {
		papel          sessao.Papel
		caminho, corpo string
		cookie         bool
		quer           int
	}{
		{sessao.Admin, "/v1/caco/suspender", "", false, http.StatusUnauthorized},
		{sessao.Atendente, "/v1/caco/suspender", "", true, http.StatusForbidden},
		{sessao.Admin, "/v1/caco/suspender", "", true, http.StatusNoContent},
	} {
		if c := pedir(p.papel, p.caminho, p.corpo, p.cookie); c != p.quer {
			t.Fatalf("%v %s = %d, quer %d", p.papel, p.caminho, c, p.quer)
		}
	}
	if s, _ := CacoSuspenso(ctx, pool, tenant); !s || ligados()[tenant] || !ligados()[outro] {
		t.Fatal("suspensão não pegou o tenant ou vazou para o outro")
	}
	if c := pedir(sessao.Admin, "/v1/caco/retomar", `{"motivo":"  "}`, true); c != http.StatusBadRequest {
		t.Fatalf("retomar sem motivo = %d", c)
	}
	if c := pedir(sessao.Admin, "/v1/caco/retomar", `{"motivo":"falso alarme"}`, true); c != http.StatusNoContent {
		t.Fatalf("retomar = %d", c)
	}
	conferirRetomada(t, pool, tenant, admin)
	if !ligados()[tenant] {
		t.Fatal("rodada não voltou")
	}
	if n, _ := CacoTetoNivel(ctx, pool, tenant); n != 2 {
		t.Fatalf("teto padrão = %d", n)
	}
}

func conferirRetomada(t *testing.T, pool *pgxpool.Pool, tenant, admin pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	var motivo string
	var por pgtype.UUID
	if err := pool.QueryRow(ctx, `SELECT motivo_retomada, retomado_por FROM caco_config WHERE tenant_id = $1`, tenant).Scan(&motivo, &por); err != nil ||
		motivo != "falso alarme" || por != admin {
		t.Fatalf("registro da retomada: %q %v %v", motivo, por, err)
	}
	if s, _ := CacoSuspenso(ctx, pool, tenant); s || false {
		t.Fatal("não retomou")
	}
}

func tenantsLigados(t *testing.T, pool *pgxpool.Pool) map[pgtype.UUID]bool {
	t.Helper()
	ts, err := db.New(pool).ListarTenantsCacoLigado(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	m := map[pgtype.UUID]bool{}
	for _, x := range ts {
		m[x.TenantID] = true
	}
	return m
}
