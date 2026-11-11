package contato

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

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

func TestDesbloquear_SoAdminRegistraEIsolaTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	var tenantA, tenantB, contatoID, admin, atendente pgtype.UUID
	ctx := t.Context()
	for _, tenant := range []*pgtype.UUID{&tenantA, &tenantB} {
		if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(tenant); err != nil {
			t.Fatal(err)
		}
	}
	usuario := func(papel string) (id pgtype.UUID) {
		err := pool.QueryRow(ctx, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7() || '@teste.local', 'U', $2, 'x') RETURNING id`, tenantA, papel).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	admin, atendente = usuario("admin"), usuario("atendente")
	err := pool.QueryRow(ctx, `INSERT INTO contatos (tenant_id, canal, id_externo, bloqueado_em, bloqueio_motivo)
		VALUES ($1, 'whatsapp', '5511900009', now(), 'pediu_para_parar') RETURNING id`, tenantA).Scan(&contatoID)
	if err != nil {
		t.Fatal(err)
	}
	s := sessoesFalsas{
		"admin":     {TenantID: tenantA, UsuarioID: admin, Papel: sessao.Admin},
		"atendente": {TenantID: tenantA, UsuarioID: atendente, Papel: sessao.Atendente},
		"de-fora":   {TenantID: tenantB, UsuarioID: admin, Papel: sessao.Admin},
	}
	h := servidor.New(pool, "teste", Rotas(s, pool)...)
	post := func(token string) int {
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/contatos/"+contatoID.String()+"/desbloquear", nil)
		if token != "" {
			r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for token, quero := range map[string]int{"": 401, "atendente": 403, "de-fora": 404} {
		if st := post(token); st != quero {
			t.Errorf("desbloquear como %q = %d, quero %d", token, st, quero)
		}
	}
	var bloqueado bool
	_ = pool.QueryRow(ctx, `SELECT bloqueado_em IS NOT NULL FROM contatos WHERE id = $1`, contatoID).Scan(&bloqueado)
	if !bloqueado {
		t.Fatal("recusas não podem desbloquear")
	}
	if st := post("admin"); st != http.StatusOK {
		t.Fatalf("admin = %d, quero 200", st)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM bloqueios_contato WHERE contato_id = $1 AND motivo = 'desbloqueio' AND usuario_id = $2`,
		contatoID, admin).Scan(&n)
	_ = pool.QueryRow(ctx, `SELECT bloqueado_em IS NOT NULL FROM contatos WHERE id = $1`, contatoID).Scan(&bloqueado)
	if bloqueado || n != 1 {
		t.Errorf("depois de desbloquear: bloqueado=%v, registros=%d, quero livre e 1 registro", bloqueado, n)
	}
}
