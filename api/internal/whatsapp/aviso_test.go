package whatsapp

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
)

// Spec 013, itens 11, 15, 17 e 18: queda e template recusado abrem o aviso; a causa sumir o fecha.

func avisosAbertos(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, tipo string, ref pgtype.UUID) int {
	t.Helper()
	var n int
	err := pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = $2
		AND ref_id IS NOT DISTINCT FROM $3 AND status = 'aberto'`, tenant, tipo, ref).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCentral_QuedaAbreETokenNovoFecha(t *testing.T) {
	e, _, pool := novoEnvio(t)
	a, b := novoEscritorio(t, pool, e, true), novoEscritorio(t, pool, e, true)
	var canal pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT id FROM canais_whatsapp WHERE tenant_id = $1`, a.tenant).Scan(&canal); err != nil {
		t.Fatal(err)
	}
	vencido := &meta.ErroEnvio{Codigo: meta.CodigoAcessoVencido, Status: 401}
	e.anotarQueda(t.Context(), a.tenant, vencido)
	e.anotarQueda(t.Context(), a.tenant, vencido)
	if n := avisosAbertos(t, pool, a.tenant, "conexao_caiu", canal); n != 1 {
		t.Fatalf("queda repetida dá 1 aviso aberto, ficaram %d", n)
	}
	if n := avisosAbertos(t, pool, b.tenant, "conexao_caiu", canal); n != 0 {
		t.Errorf("aviso vazou para outro escritório: %d", n)
	}
	if err := e.GravarToken(t.Context(), b.tenant, a.numero, "roubado"); err == nil {
		t.Error("outro escritório gravou token no número")
	}
	if err := e.GravarToken(t.Context(), a.tenant, a.numero, "EAAGnovo"); err != nil {
		t.Fatal(err)
	}
	if n := avisosAbertos(t, pool, a.tenant, "conexao_caiu", canal); n != 0 {
		t.Errorf("token novo fecha o aviso, ficaram %d", n)
	}
}

func TestCentral_TemplateRecusadoAbreEAprovadoFecha(t *testing.T) {
	e, _, pool := novoEnvio(t)
	a := novoEscritorio(t, pool, e, true)
	gravar := func(status string) pgtype.UUID {
		var id pgtype.UUID
		err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			l, err := gravarModelo(t.Context(), tx, a.tenant, "waba", modeloMeta{
				ID: "1", Name: "boas_vindas", Language: "pt_BR", Status: status, Category: "UTILITY",
			}, pgtype.Timestamptz{Time: time.Now(), Valid: true})
			id = l.ID
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	id := gravar("REJECTED")
	gravar("REJECTED")
	if n := avisosAbertos(t, pool, a.tenant, "template_reprovado", id); n != 1 {
		t.Fatalf("recusa repetida dá 1 aviso aberto, ficaram %d", n)
	}
	gravar("APPROVED")
	if n := avisosAbertos(t, pool, a.tenant, "template_reprovado", id); n != 0 {
		t.Errorf("aprovado fecha o aviso, ficaram %d", n)
	}
}
