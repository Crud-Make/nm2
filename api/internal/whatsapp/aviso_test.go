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
	e.anotarQueda(t.Context(), a.tenant, canal, vencido)
	e.anotarQueda(t.Context(), a.tenant, canal, vencido)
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

// espelharTemplates roda a gravação da sincronização com a lista dada e devolve o id de cada nome.
func espelharTemplates(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, status map[string]string) map[string]pgtype.UUID {
	t.Helper()
	lidos := make([]modeloMeta, 0, len(status))
	for nome, st := range status {
		lidos = append(lidos, modeloMeta{ID: nome, Name: nome, Language: "pt_BR", Status: st, Category: "UTILITY"})
	}
	rodada := pgtype.Timestamptz{Time: time.Now(), Valid: true}
	if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		return espelhar(t.Context(), tx, tenant, "waba", lidos, rodada)
	}); err != nil {
		t.Fatal(err)
	}
	ids := map[string]pgtype.UUID{}
	linhas, err := pool.Query(t.Context(), `SELECT nome, id FROM templates_whatsapp WHERE tenant_id = $1`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	for linhas.Next() {
		var nome string
		var id pgtype.UUID
		if err := linhas.Scan(&nome, &id); err != nil {
			t.Fatal(err)
		}
		ids[nome] = id
	}
	return ids
}

func TestCentral_TemplateRecusadoAbreEAprovadoOuSumidoFecha(t *testing.T) {
	e, _, pool := novoEnvio(t)
	a, b := novoEscritorio(t, pool, e, true), novoEscritorio(t, pool, e, true)
	ids := espelharTemplates(t, pool, a.tenant, map[string]string{"um": "REJECTED", "dois": "REJECTED"})
	espelharTemplates(t, pool, a.tenant, map[string]string{"um": "REJECTED", "dois": "REJECTED"})
	if n := avisosAbertos(t, pool, a.tenant, "template_reprovado", ids["um"]); n != 1 {
		t.Fatalf("recusa repetida dá 1 aviso aberto, ficaram %d", n)
	}
	if n := avisosAbertos(t, pool, b.tenant, "template_reprovado", ids["um"]); n != 0 {
		t.Errorf("aviso vazou para outro escritório: %d", n)
	}
	espelharTemplates(t, pool, a.tenant, map[string]string{"um": "APPROVED"})
	if n := avisosAbertos(t, pool, a.tenant, "template_reprovado", ids["um"]); n != 0 {
		t.Errorf("aprovado fecha o aviso, ficaram %d", n)
	}
	if n := avisosAbertos(t, pool, a.tenant, "template_reprovado", ids["dois"]); n != 0 {
		t.Errorf("sumido da Meta fecha o aviso, ficaram %d", n)
	}
}
